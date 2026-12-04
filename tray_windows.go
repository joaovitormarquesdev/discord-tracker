//go:build windows

package main

import (
	"os"
	"os/exec"
	"sort"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/energye/systray"
	"golang.org/x/sys/windows/registry"
)

const chaveRun = `Software\Microsoft\Windows\CurrentVersion\Run`

type ui struct {
	pausado atomic.Bool
	mu      sync.Mutex
	texto   string
	item    *systray.MenuItem
	salvo   estadoSalvo                  // escolhas do menu (persistidas)
	perfis  map[string][]string          // perfis da config
	apps    map[string]*systray.MenuItem // "Mostrar": item de cada app
	abertos map[string]bool
	visivel map[string]bool              // "Mostrar": item está à mostra
	hoje    map[string]*systray.MenuItem // "Hoje": item de cada app
}

func novaUI() *ui {
	return &ui{texto: "Iniciando...", salvo: carregarEstado(), apps: map[string]*systray.MenuItem{},
		abertos: map[string]bool{}, visivel: map[string]bool{}, hoje: map[string]*systray.MenuItem{}}
}

func (u *ui) fixo() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.salvo.Fixo
}

// definirPerfis recebe os perfis da config (chamado a cada recarga).
func (u *ui) definirPerfis(p map[string][]string) {
	u.mu.Lock()
	u.perfis = p
	u.mu.Unlock()
}

// permitido: o app não está escondido e faz parte do perfil ativo (se houver).
func (u *ui) permitido(nome string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	for _, b := range u.salvo.Bloqueados {
		if b == nome {
			return false
		}
	}
	if lista, ok := u.perfis[u.salvo.Perfil]; ok && u.salvo.Perfil != "" {
		for _, n := range lista {
			if n == nome {
				return true
			}
		}
		return false
	}
	return true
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

// marcarAbertos deixa no submenu "Mostrar" só os apps que estão abertos (e o fixado, para poder desafixar).
func (u *ui) marcarAbertos(ab map[string]bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for nome, it := range u.apps {
		vis := ab[nome] || u.salvo.Fixo == nome
		if vis != u.visivel[nome] {
			if vis {
				it.Show()
			} else {
				it.Hide()
			}
			u.visivel[nome] = vis
		}
	}
	u.abertos = ab
}

// atualizarHoje mostra o tempo de hoje por app no submenu "Hoje".
func (u *ui) atualizarHoje(h map[string]time.Duration) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for nome, it := range u.hoje {
		if d := h[nome]; d >= time.Minute {
			it.SetTitle(nome + ": " + formatarTempo(d))
			it.Show()
		} else {
			it.Hide()
		}
	}
}

func (u *ui) executar(apps, perfis []string) {
	sort.Strings(perfis)
	systray.Run(func() {
		systray.SetIcon(icone())
		systray.SetTooltip("Discord Tracker " + versao)
		u.mu.Lock()
		u.item = systray.AddMenuItem(u.texto, "")
		u.mu.Unlock()
		u.item.Disable()
		systray.AddSeparator()

		// Mostrar: Automático ou um app fixado
		sub := systray.AddMenuItem("Mostrar", "Qual app aparece no Discord")
		auto := sub.AddSubMenuItemCheckbox("Automático (janela em foco)", "", u.fixo() == "")
		escolher := func(nome string) {
			u.mu.Lock()
			u.salvo.Fixo = nome
			u.salvo.salvar()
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
			it := sub.AddSubMenuItemCheckbox(nome, "", u.fixo() == nome)
			if u.fixo() != nome { // só aparece quando o app estiver aberto
				it.Hide()
			} else {
				u.visivel[nome] = true
			}
			u.mu.Lock()
			u.apps[nome] = it
			u.mu.Unlock()
			it.Click(func() { escolher(nome) })
		}

		// Esconder apps: nada deles é enviado
		esc := systray.AddMenuItem("Esconder apps", "Estes apps nunca aparecem no Discord")
		for _, nome := range apps {
			bloq := false
			for _, b := range u.salvo.Bloqueados {
				bloq = bloq || b == nome
			}
			it := esc.AddSubMenuItemCheckbox(nome, "", bloq)
			it.Click(func() {
				u.mu.Lock()
				defer u.mu.Unlock()
				var novos []string
				achou := false
				for _, b := range u.salvo.Bloqueados {
					if b == nome {
						achou = true
					} else {
						novos = append(novos, b)
					}
				}
				if !achou {
					novos = append(novos, nome)
					it.Check()
				} else {
					it.Uncheck()
				}
				u.salvo.Bloqueados = novos
				u.salvo.salvar()
			})
		}

		// Perfil: só os apps do perfil aparecem
		if len(perfis) > 0 {
			per := systray.AddMenuItem("Perfil", "Mostrar só os apps de um perfil (definidos na config)")
			todos := per.AddSubMenuItemCheckbox("Todos os apps", "", u.salvo.Perfil == "")
			itens := map[string]*systray.MenuItem{}
			marcar := func(nome string) {
				u.mu.Lock()
				u.salvo.Perfil = nome
				u.salvo.salvar()
				u.mu.Unlock()
				if nome == "" {
					todos.Check()
				} else {
					todos.Uncheck()
				}
				for n, it := range itens {
					if n == nome {
						it.Check()
					} else {
						it.Uncheck()
					}
				}
			}
			todos.Click(func() { marcar("") })
			for _, nome := range perfis {
				it := per.AddSubMenuItemCheckbox(nome, "", u.salvo.Perfil == nome)
				itens[nome] = it
				it.Click(func() { marcar(nome) })
			}
		}

		// Hoje: tempo por app
		hj := systray.AddMenuItem("Hoje", "Tempo de hoje em cada app")
		for _, nome := range apps {
			it := hj.AddSubMenuItem(nome, "")
			it.Disable()
			it.Hide()
			u.mu.Lock()
			u.hoje[nome] = it
			u.mu.Unlock()
		}
		systray.AddSeparator()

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
		systray.AddMenuItem("Abrir o Discord Developer Portal", "Para criar o aplicativo e copiar o Application ID").Click(abrirPortal)
		systray.AddMenuItem("Colar Application ID", "Usa o ID que está na área de transferência").Click(func() { u.colarID() })
		systray.AddMenuItem("Abrir configuração", "").Click(abrirConfig)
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

// abrirConfig abre o config.json no programa padrão do Windows.
func abrirConfig() { exec.Command("cmd", "/c", "start", "", caminhoConfig()).Start() }

// colarID salva na config o Application ID que está na área de transferência.
func (u *ui) colarID() {
	id := areaDeTransferencia()
	if !idValido(id) {
		caixa("Discord Tracker", "A área de transferência não tem um Application ID (são de 17 a 20 números).\n\nNo Developer Portal, abra seu aplicativo, vá em \"General Information\", copie o APPLICATION ID e tente de novo.")
		return
	}
	if err := gravarClientID(caminhoConfig(), id); err != nil {
		caixa("Discord Tracker", "Não consegui salvar: "+err.Error())
		return
	}
	u.status("Application ID salvo, conectando...")
}
