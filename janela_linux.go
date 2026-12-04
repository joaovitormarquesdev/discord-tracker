//go:build linux

package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// x11 lê a janela em foco pelo servidor X (também funciona no Wayland para apps rodando via XWayland).
type x11 struct {
	c     *xgb.Conn
	root  xproto.Window
	atoms map[string]xproto.Atom
}

var (
	xmu   sync.Mutex
	xconn *x11
)

func conectarX() *x11 {
	if xconn != nil {
		return xconn
	}
	c, err := xgb.NewConn()
	if err != nil {
		return nil
	}
	xconn = &x11{c: c, root: xproto.Setup(c).DefaultScreen(c).Root, atoms: map[string]xproto.Atom{}}
	return xconn
}

func (x *x11) atomo(nome string) xproto.Atom {
	if a, ok := x.atoms[nome]; ok {
		return a
	}
	r, err := xproto.InternAtom(x.c, false, uint16(len(nome)), nome).Reply()
	if err != nil {
		return 0
	}
	x.atoms[nome] = r.Atom
	return r.Atom
}

func (x *x11) prop(w xproto.Window, nome string) []byte {
	r, err := xproto.GetProperty(x.c, false, w, x.atomo(nome), xproto.GetPropertyTypeAny, 0, 1024).Reply()
	if err != nil || r == nil {
		return nil
	}
	return r.Value
}

func (x *x11) info(w xproto.Window) janela {
	titulo := string(x.prop(w, "_NET_WM_NAME"))
	if titulo == "" {
		titulo = string(x.prop(w, "WM_NAME"))
	}
	return janela{nomeDoProcesso(x.pid(w), x.prop(w, "WM_CLASS")), titulo}
}

func (x *x11) pid(w xproto.Window) uint32 {
	if v := x.prop(w, "_NET_WM_PID"); len(v) >= 4 {
		return binary.LittleEndian.Uint32(v)
	}
	return 0
}

// nomeDoProcesso: o programa (minúsculas, ex.: "code"). Vem de /proc; se não der (Flatpak) ou for
// só o "java" (JetBrains), usa a classe da janela (WM_CLASS).
func nomeDoProcesso(pid uint32, wmClass []byte) string {
	if pid > 0 {
		if p, err := os.Readlink("/proc/" + strconv.Itoa(int(pid)) + "/exe"); err == nil {
			n := strings.ToLower(filepath.Base(strings.TrimSuffix(p, " (deleted)")))
			if n != "java" && n != "" {
				return n
			}
		}
	}
	return classeDaJanela(wmClass)
}

// classeDaJanela lê o WM_CLASS ("instancia\x00Classe\x00") e devolve a classe em minúsculas.
func classeDaJanela(v []byte) string {
	partes := strings.Split(strings.TrimRight(string(v), "\x00"), "\x00")
	if len(partes) == 0 {
		return ""
	}
	return strings.ToLower(partes[len(partes)-1])
}

func (x *x11) ativa() xproto.Window {
	if v := x.prop(x.root, "_NET_ACTIVE_WINDOW"); len(v) >= 4 {
		return xproto.Window(binary.LittleEndian.Uint32(v))
	}
	return 0
}

func janelaAtiva() (exe, titulo string) {
	xmu.Lock()
	defer xmu.Unlock()
	defer func() {
		if recover() != nil { // conexão com o X caiu: reconecta na próxima
			xconn, exe, titulo = nil, "", ""
		}
	}()
	x := conectarX()
	if x == nil {
		return "", ""
	}
	w := x.ativa()
	if w == 0 {
		return "", ""
	}
	j := x.info(w)
	return j.exe, j.titulo
}

// janelas lista as janelas com título, da frente para trás (a em foco vem primeiro).
func janelas() (lista []janela) {
	xmu.Lock()
	defer xmu.Unlock()
	defer func() {
		if recover() != nil {
			xconn, lista = nil, nil
		}
	}()
	x := conectarX()
	if x == nil {
		return nil
	}
	v := x.prop(x.root, "_NET_CLIENT_LIST_STACKING") // de trás para a frente
	for i := len(v)/4 - 1; i >= 0; i-- {
		w := xproto.Window(binary.LittleEndian.Uint32(v[i*4:]))
		if j := x.info(w); j.exe != "" && j.titulo != "" {
			lista = append(lista, j)
		}
	}
	return lista
}
