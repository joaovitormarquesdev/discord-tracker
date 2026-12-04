// discord-tracker: mostra no Discord a ferramenta de desenvolvimento que você está usando.
package main

import (
	"fmt"
	"os"
	"time"
)

// versao é preenchida na compilação (-ldflags "-X main.versao=v0.1.0").
var versao = "dev"

// logoURL é o ícone usado no status manual (hospedado neste repositório).
const (
	repoURL = "https://github.com/joaovitormarquesdev/discord-tracker"
	raw     = "https://raw.githubusercontent.com/joaovitormarquesdev/discord-tracker/main/docs/"
	logoURL = raw + "logo.png"
)

func main() {
	cfg, regras, err := carregar()
	if len(os.Args) > 1 && (os.Args[1] == "--versao" || os.Args[1] == "--version") {
		anexarConsole()
		fmt.Println("discord-tracker", versao)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--teste" { // mostra o que seria enviado, sem conectar
		anexarConsole()
		exe, titulo := janelaAtiva()
		a, ok := montar(regras, exe, titulo, "")
		fmt.Printf("janela: %s | %q\nconfig: %s\natividade: %+v (casou=%v) erro-config=%v\n", exe, titulo, caminhoConfig(), a, ok, err)
		return
	}
	unica := instanciaUnica
	if len(os.Args) > 1 && os.Args[1] == "--atualizado" { // aberto pela atualização: a versão antiga ainda está fechando
		unica = func() bool { return esperarInstancia(15 * time.Second) }
	}
	if !unica() { // duas cópias brigariam pelo mesmo status
		return
	}
	limparAntigo()
	criarConfig()
	u := novaUI()
	if !cfg.SemAtualizar {
		go u.verificarSempre()
	}
	if cfg.ClientID == "" && err == nil { // primeira execução: guia o usuário até o Developer Portal (config quebrada não é primeira execução)
		go func() {
			caixa("Discord Tracker", textoBoasVindas)
			abrirPortal()
		}()
	}
	if err != nil {
		u.status("Config inválida: " + err.Error())
	}
	go rodar(cfg, regras, u)
	var perfis []string
	for p := range cfg.Perfis {
		perfis = append(perfis, p)
	}
	u.definirPerfis(cfg.Perfis)
	u.executar(nomes(regras), perfis, presetsManuais(cfg.StatusManual))
}

func rodar(cfg config, regras []regra, u *ui) {
	var (
		conn   *ipc
		m      motor
		modCfg time.Time
		errCfg error // config com erro: segue com a última config boa e o aviso fica na bandeja até ser corrigida
	)
	st := func(s string) { // status da bandeja; com a config quebrada, o aviso tem prioridade
		if errCfg != nil {
			s = "Config inválida: " + errCfg.Error()
		}
		u.status(s)
	}
	soltar := func() { // fecha a conexão (o Discord apaga o status sozinho)
		if conn != nil {
			conn.close()
			conn = nil
		}
		m.falhou()
	}
	apagar := func() {
		if conn != nil && conn.definir(nil) != nil {
			soltar()
		}
	}
	for ; ; u.esperar(m.urgente) { // pedido do menu ainda pendente: volta em minUrgente, não em 5 s
		if u.urgente.Swap(false) {
			m.forcar()
		}
		// recarrega a config quando o arquivo muda
		if fi, err := os.Stat(caminhoConfig()); err == nil && fi.ModTime() != modCfg {
			modCfg = fi.ModTime()
			if novo, rs, err := carregar(); err == nil {
				if novo.ClientID != cfg.ClientID {
					soltar()
				}
				if errCfg != nil { // estava quebrada: tira o aviso já, sem esperar o próximo status
					errCfg = nil
					st("Config corrigida")
				}
				cfg, regras = novo, rs
				u.definirPerfis(novo.Perfis)
			} else {
				errCfg = err
				st("") // mostra o aviso na hora (st troca pelo erro)
			}
		}
		agora := time.Now()
		m.contar(agora)
		u.atualizarHoje(m.hoje)
		lista := janelas()
		u.marcarAbertos(abertos(regras, lista))
		if cfg.ClientID == "" {
			m.urgente = false // nada a enviar: não fica acordando a cada 2 s
			st("Falta o client_id (menu > Abrir configuração)")
			continue
		}
		if dentroDaPausa(agora, cfg.Pausa.Das, cfg.Pausa.Ate) {
			if m.parar(agora) {
				apagar()
			}
			st("Pausa programada (" + cfg.Pausa.Das + " às " + cfg.Pausa.Ate + ")")
			continue
		}
		if u.pausado.Load() {
			if m.parar(agora) {
				apagar()
			}
			st("Pausado")
			continue
		}
		var a activity
		var ok bool
		manual := u.manual()
		if manual != "" { // status manual: um texto fixo no lugar do app em foco
			a, ok = atividadeManual(manual), true
		} else if fixo := u.fixo(); fixo != "" { // app escolhido no menu: mostra ele, esteja ou não em foco
			a, ok = doApp(regras, fixo, lista)
		} else {
			exe, titulo := janelaAtiva()
			a, ok = montar(regras, exe, titulo, "")
		}
		if ok && manual == "" && (cfg.desativado(a.Name) || !u.permitido(a.Name)) { // app desativado, escondido ou fora do perfil: nada é enviado
			ok = false
		}
		if ok && a.DetalhesVisto != "" && u.visto() { // "Mostrar o que estou vendo": streamer, série
			a.Details = a.DetalhesVisto
		}
		acao, a := m.decidir(agora, a, ok)
		switch acao {
		case apagar_:
			apagar()
			st("Nada para mostrar")
		case nada:
			if !ok { // sem nada em foco que possa ser mostrado (app escondido, sem regra...)
				st("Nada para mostrar")
			}
		case enviar:
			if conn == nil {
				var err error
				if conn, err = conectar(cfg.ClientID); err != nil {
					conn = nil
					m.falhou()
					st(err.Error())
					continue
				}
			}
			switch cfg.ExibirNaLista {
			case "nome":
				a.Exibir = 0
			case "estado":
				a.Exibir = 1
			default:
				a.Exibir = 2
			}
			if cfg.SemBotoes {
				a.Botao, a.Link = "", ""
			}
			if err := conn.definir(&a); err != nil {
				soltar()
				st(err.Error())
				continue
			}
			st(a.Details + " " + a.State)
		}
	}
}
