//go:build windows

package main

import (
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/energye/systray"
	"golang.org/x/sys/windows/registry"
)

const chaveRun = `Software\Microsoft\Windows\CurrentVersion\Run`

type ui struct {
	pausado atomic.Bool
	mu      sync.Mutex
	texto   string
	escolha string // app fixado no menu; "" = automático (janela em foco)
	item    *systray.MenuItem
	apps    map[string]*systray.MenuItem // item de cada app no submenu "Mostrar"
	abertos map[string]bool
}

func novaUI() *ui {
	return &ui{texto: "Iniciando...", apps: map[string]*systray.MenuItem{}, abertos: map[string]bool{}}
}

func (u *ui) fixo() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.escolha
}

func (u *ui) status(s string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.texto = s
	if u.item != nil {
		u.item.SetTitle(s)
		systray.SetTooltip("Discord Tracker: " + s)
	}
}

// marcarAbertos põe "●" na frente dos apps que estão abertos no submenu.
func (u *ui) marcarAbertos(ab map[string]bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for nome, it := range u.apps {
		if ab[nome] != u.abertos[nome] {
			if ab[nome] {
				it.SetTitle("● " + nome)
			} else {
				it.SetTitle(nome)
			}
		}
	}
	u.abertos = ab
}

func (u *ui) executar(apps []string) {
	systray.Run(func() {
		systray.SetIcon(icone())
		systray.SetTooltip("Discord Tracker")
		u.mu.Lock()
		u.item = systray.AddMenuItem(u.texto, "")
		u.mu.Unlock()
		u.item.Disable()
		systray.AddSeparator()

		sub := systray.AddMenuItem("Mostrar", "Qual app aparece no Discord")
		auto := sub.AddSubMenuItemCheckbox("Automático (janela em foco)", "", true)
		escolher := func(nome string) {
			u.mu.Lock()
			u.escolha = nome
			u.mu.Unlock()
			if nome == "" {
				auto.Check()
			} else {
				auto.Uncheck()
			}
			for n, it := range u.apps {
				if n == nome {
					it.Check()
				} else {
					it.Uncheck()
				}
			}
		}
		auto.Click(func() { escolher("") })
		for _, nome := range apps {
			it := sub.AddSubMenuItemCheckbox(nome, "", false)
			u.mu.Lock()
			u.apps[nome] = it
			u.mu.Unlock()
			it.Click(func() { escolher(nome) })
		}

		pausa := systray.AddMenuItem("Pausar", "")
		pausa.Click(func() {
			if u.pausado.Load() {
				u.pausado.Store(false)
				pausa.SetTitle("Pausar")
			} else {
				u.pausado.Store(true)
				pausa.SetTitle("Retomar")
			}
		})
		inicia := systray.AddMenuItemCheckbox("Iniciar com o Windows", "", autostartAtivo())
		inicia.Click(func() {
			if inicia.Checked() {
				autostart(false)
				inicia.Uncheck()
			} else {
				autostart(true)
				inicia.Check()
			}
		})
		systray.AddMenuItem("Abrir configuração", "").Click(func() {
			exec.Command("cmd", "/c", "start", "", caminhoConfig()).Start()
		})
		systray.AddSeparator()
		systray.AddMenuItem("Sair", "").Click(systray.Quit)
	}, func() {})
}

func autostartAtivo() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, chaveRun, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue("DiscordTracker")
	return err == nil
}

func autostart(ligar bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, chaveRun, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if !ligar {
		k.DeleteValue("DiscordTracker")
		return
	}
	if exe, err := os.Executable(); err == nil {
		k.SetStringValue("DiscordTracker", `"`+exe+`"`)
	}
}

// anexarConsole liga a saída ao terminal que abriu o programa (o exe é gráfico e não tem console próprio).
func anexarConsole() {
	if _, err := os.Stdout.Stat(); err == nil {
		return // já há saída (terminal redirecionado ou pipe)
	}
	syscall.NewLazyDLL("kernel32.dll").NewProc("AttachConsole").Call(^uintptr(0))
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout = f
	}
}
