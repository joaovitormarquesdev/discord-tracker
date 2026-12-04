//go:build linux

package main

import (
	"encoding/binary"
	"os"
	"strings"
	"testing"

	"github.com/jezek/xgb/xproto"
)

// Com um servidor X (no CI: xvfb) cria uma janela, marca-a como ativa e confere a leitura.
func TestJanelaAtivaNoX11(t *testing.T) {
	if os.Getenv("DISPLAY") == "" {
		t.Skip("sem servidor X (DISPLAY vazio)")
	}
	xmu.Lock()
	x := conectarX()
	xmu.Unlock()
	if x == nil {
		t.Fatal("não conectou ao X")
	}
	scr := xproto.Setup(x.c).DefaultScreen(x.c)
	w, _ := xproto.NewWindowId(x.c)
	if err := xproto.CreateWindowChecked(x.c, scr.RootDepth, w, scr.Root, 0, 0, 10, 10, 0, xproto.WindowClassInputOutput, scr.RootVisual, 0, nil).Check(); err != nil {
		t.Fatal(err)
	}
	set := func(win xproto.Window, nome, tipo string, formato byte, dados []byte, n uint32) {
		if err := xproto.ChangePropertyChecked(x.c, xproto.PropModeReplace, win, x.atomo(nome), x.atomo(tipo), formato, n, dados).Check(); err != nil {
			t.Fatal(err)
		}
	}
	u32 := func(v uint32) []byte { b := make([]byte, 4); binary.LittleEndian.PutUint32(b, v); return b }
	titulo := "main.go - meu-projeto - Visual Studio Code"
	set(w, "_NET_WM_NAME", "UTF8_STRING", 8, []byte(titulo), uint32(len(titulo)))
	set(w, "_NET_WM_PID", "CARDINAL", 32, u32(uint32(os.Getpid())), 1)
	set(scr.Root, "_NET_ACTIVE_WINDOW", "WINDOW", 32, u32(uint32(w)), 1)
	set(scr.Root, "_NET_CLIENT_LIST_STACKING", "WINDOW", 32, u32(uint32(w)), 1)

	exe, tit := janelaAtiva()
	if tit != titulo || exe == "" || exe != strings.ToLower(exe) {
		t.Errorf("janelaAtiva = %q | %q", exe, tit)
	}
	if l := janelas(); len(l) != 1 || l[0].titulo != titulo {
		t.Errorf("janelas = %+v", l)
	}
}
