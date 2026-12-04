//go:build windows

package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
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
	urgente atomic.Bool // o usuário mexeu no menu: o laço principal manda o status já
	acordar chan struct{}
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
	return &ui{acordar: make(chan struct{}, 1), texto: "Iniciando...", salvo: carregarEstado(), apps: map[string]*systray.MenuItem{},
		abertos: map[string]bool{}, visivel: map[string]bool{}, hoje: map[string]*systray.MenuItem{}}
}

func (u *ui) fixo() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.salvo.Fixo
}

// manual devolve o texto do status manual ("" = automático).
func (u *ui) manual() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.salvo.Manual
}

// visto: "Mostrar o que estou vendo" está ligado.
func (u *ui) visto() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.salvo.Visto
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
	if u.texto == s {
		return
	}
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

func (u *ui) executar(apps, perfis, presets []string) {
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
			u.atualizarJa()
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
				u.atualizarJa()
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
				u.atualizarJa()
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

		// Status manual: um texto fixo no lugar do app em foco
		man := systray.AddMenuItem("Status manual", "Mostra um texto fixo em vez do app em foco")
		autoM := man.AddSubMenuItemCheckbox("Automático (pelo app em foco)", "", u.manual() == "")
		itensM := map[string]*systray.MenuItem{}
		definirManual := func(txt string) {
			u.mu.Lock()
			u.salvo.Manual = txt
			u.salvo.salvar()
			u.atualizarJa()
			u.mu.Unlock()
			if txt == "" {
				autoM.Check()
			} else {
				autoM.Uncheck()
			}
			for n, it := range itensM {
				if n == txt {
					it.Check()
				} else {
					it.Uncheck()
				}
			}
		}
		autoM.Click(func() { definirManual("") })
		for _, p := range presets {
			it := man.AddSubMenuItemCheckbox(p, "", u.manual() == p)
			itensM[p] = it
			it.Click(func() { definirManual(p) })
		}
		man.AddSubMenuItem("Usar o texto copiado", "Usa o texto da área de transferência (2 a 60 caracteres)").Click(func() {
			if t := textoManual(areaDeTransferencia()); t != "" {
				definirManual(t)
			} else {
				caixa("Discord Tracker", "Copie primeiro um texto curto (de 2 a 60 caracteres) e tente de novo.")
			}
		})

		// Mostrar o que estou vendo: streamer da Twitch, série da Crunchyroll (desligado por padrão)
		vis := systray.AddMenuItemCheckbox("Mostrar o que estou vendo", "Streamer da Twitch, anime da Crunchyroll... no lugar do texto genérico", u.visto())
		vis.Click(func() {
			u.mu.Lock()
			u.salvo.Visto = !u.salvo.Visto
			ligado := u.salvo.Visto
			u.salvo.salvar()
			u.atualizarJa()
			u.mu.Unlock()
			if ligado {
				vis.Check()
			} else {
				vis.Uncheck()
			}
		})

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
			defer u.atualizarJa()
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
		systray.AddMenuItem("Adicionar app em foco...", "Cria uma regra para o app que estiver em foco").Click(func() { go u.adicionarApp() })
		systray.AddMenuItem("Abrir o Discord Developer Portal", "Para criar o aplicativo e copiar o Application ID").Click(abrirPortal)
		systray.AddMenuItem("Colar Application ID", "Usa o ID que está na área de transferência").Click(func() { u.colarID() })
		systray.AddMenuItem("Abrir configuração", "").Click(abrirConfig)
		systray.AddMenuItem("Procurar atualização", "Vê no GitHub se saiu versão nova").Click(func() { go u.procurarAtualizacao(true) })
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
func abrirConfig() { abrir(caminhoConfig()) }

// proprioExe é o nome do programa em execução (sem .exe), para não adicionar o próprio Discord Tracker como app.
func proprioExe() string {
	p, err := os.Executable()
	if err != nil {
		return "discord-tracker"
	}
	b := filepath.Base(p)
	return strings.TrimSuffix(b, filepath.Ext(b))
}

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

// adicionarApp captura o app em foco (depois de 5 s para o usuário trocar de janela) e cria uma regra para ele.
func (u *ui) adicionarApp() {
	caixa("Discord Tracker", "Troque para o app que você quer adicionar.\n\nDepois de clicar em OK, vou olhar a janela em foco por 5 segundos.")
	time.Sleep(5 * time.Second)
	exe, titulo := janelaAtiva()
	if exe == "" || strings.EqualFold(exe, "discord-tracker") || strings.EqualFold(exe, proprioExe()) {
		caixa("Discord Tracker", "Não consegui identificar o app. Deixe o app que quer adicionar em foco durante os 5 segundos e tente de novo.")
		return
	}
	_, regras, _ := carregar()
	if a, ok := montar(regras, exe, titulo, ""); ok {
		caixa("Discord Tracker", "Esse app já está na lista como \""+a.Name+"\". Se não aparece, veja se ele não está em \"Esconder apps\" nem em \"desativados\".")
		return
	}
	nome := nomeDoExe(exe)
	if !confirmar("Discord Tracker", "Adicionar \""+nome+"\" (programa "+exe+".exe)?\n\nO status ficará: Usando "+nome+".\nO título da janela não é enviado.") {
		return
	}
	novo, err := gravarRegra(caminhoConfig(), exe, nome)
	switch {
	case err != nil:
		caixa("Discord Tracker", "Não consegui salvar: "+err.Error())
	case !novo:
		caixa("Discord Tracker", "Esse programa já tem uma regra sua na configuração.")
	default:
		u.status("App adicionado: " + nome)
		caixa("Discord Tracker", "Pronto! \""+nome+"\" já funciona.\n\nPara escolher o nome, o ícone ou o texto, use \"Abrir configuração\". Ele só aparece nos menus Mostrar e Esconder depois que você reabrir o Discord Tracker.")
	}
}

// atualizarJa acorda o laço principal para aplicar já o que o usuário escolheu no menu, sem esperar a próxima checagem.
func (u *ui) atualizarJa() {
	u.urgente.Store(true)
	select {
	case u.acordar <- struct{}{}:
	default:
	}
}

// esperar dorme até a próxima checagem, ou menos se o usuário mexer no menu.
// pressa: um pedido do menu ainda não foi enviado (limite de minUrgente); volta logo para tentar de novo.
func (u *ui) esperar(pressa bool) {
	d := intervalo
	if pressa {
		d = minUrgente
	}
	select {
	case <-u.acordar:
	case <-time.After(d):
	}
}
