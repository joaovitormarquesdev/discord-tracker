// discord-tracker: mostra no Discord a ferramenta de desenvolvimento que você está usando.
package main

import (
	"fmt"
	"os"
	"time"
)

const (
	intervalo    = 5 * time.Second  // checa as janelas
	minEntre     = 15 * time.Second // o Discord limita as atualizações
	apagarDepois = 30 * time.Second // sem nada para mostrar por tanto tempo: apaga o status
	esperaTroca  = 10 * time.Second // o novo app precisa ficar em foco por tanto tempo para trocar o status
)

func main() {
	cfg, regras, err := carregar()
	if len(os.Args) > 1 && os.Args[1] == "--teste" { // mostra o que seria enviado, sem conectar
		anexarConsole()
		exe, titulo := janelaAtiva()
		a, ok := montar(regras, exe, titulo, "")
		fmt.Printf("janela: %s | %q\nconfig: %s\natividade: %+v (casou=%v) erro-config=%v\n", exe, titulo, caminhoConfig(), a, ok, err)
		return
	}
	u := novaUI()
	if err != nil {
		u.status("Config inválida: " + err.Error())
	}
	go rodar(cfg, regras, u)
	var perfis []string
	for p := range cfg.Perfis {
		perfis = append(perfis, p)
	}
	u.definirPerfis(cfg.Perfis)
	u.executar(nomes(regras), perfis)
}

func rodar(cfg config, regras []regra, u *ui) {
	var (
		conn           *ipc
		enviado        string // chave da última atividade enviada ("" = nada no Discord)
		cron           cronometro
		ultimoEnvio    time.Time
		foraDesde      time.Time // desde quando não há app da lista em foco
		candidato      string    // app novo esperando ficar estável
		candidatoDesde time.Time
		modCfg         time.Time
		hoje           = map[string]time.Duration{} // tempo mostrado hoje, por app
		diaHoje        string
		ultimoTick     time.Time
	)
	apagar := func() {
		if conn != nil && enviado != "" {
			if conn.definir(nil) != nil {
				conn.close()
				conn = nil
			}
		}
		fim := foraDesde // o app deixou de ser usado quando saiu da lista, não quando o status sumiu
		if fim.IsZero() {
			fim = time.Now()
		}
		cron.sair(fim)
		enviado, foraDesde, candidato = "", time.Time{}, ""
	}
	for ; ; time.Sleep(intervalo) {
		// recarrega a config quando o arquivo muda
		if fi, err := os.Stat(caminhoConfig()); err == nil && fi.ModTime() != modCfg {
			modCfg = fi.ModTime()
			if novo, rs, err := carregar(); err == nil {
				if novo.ClientID != cfg.ClientID && conn != nil {
					conn.close()
					conn, enviado = nil, ""
				}
				cfg, regras = novo, rs
				u.definirPerfis(novo.Perfis)
			} else {
				u.status("Config inválida: " + err.Error())
			}
		}
		agora := time.Now()
		if dia := agora.Format("2006-01-02"); dia != diaHoje { // novo dia: zera o contador
			diaHoje, hoje = dia, map[string]time.Duration{}
		}
		if enviado != "" && cron.atual != "" && !ultimoTick.IsZero() { // conta o tempo em que o app ficou no status
			hoje[cron.atual] += agora.Sub(ultimoTick)
		}
		ultimoTick = agora
		u.atualizarHoje(hoje)
		lista := janelas()
		u.marcarAbertos(abertos(regras, lista))
		if cfg.ClientID == "" {
			u.status("Falta o client_id (menu > Abrir configuração)")
			continue
		}
		if dentroDaPausa(agora, cfg.Pausa.Das, cfg.Pausa.Ate) {
			apagar()
			u.status("Pausa programada (" + cfg.Pausa.Das + " às " + cfg.Pausa.Ate + ")")
			continue
		}
		if u.pausado.Load() {
			apagar()
			u.status("Pausado")
			continue
		}
		var a activity
		var ok bool
		if fixo := u.fixo(); fixo != "" { // app escolhido no menu: mostra ele, esteja ou não em foco
			a, ok = doApp(regras, fixo, lista)
		} else {
			exe, titulo := janelaAtiva()
			a, ok = montar(regras, exe, titulo, "")
		}
		if ok && !u.permitido(a.Name) { // app escondido ou fora do perfil: nada é enviado
			ok = false
		}
		if !ok { // nada da lista: nada é enviado; depois de um tempo o status some
			candidato = ""
			if enviado != "" {
				if foraDesde.IsZero() {
					foraDesde = agora
				} else if agora.Sub(foraDesde) >= apagarDepois {
					apagar()
					u.status("Nada para mostrar")
				}
			}
			continue
		}
		foraDesde = time.Time{}
		// Troca de app: espera o novo ficar em foco por esperaTroca (uma olhada rápida não derruba o status).
		if cron.atual != "" && enviado != "" && a.Name != cron.atual {
			if candidato != a.Name {
				candidato, candidatoDesde = a.Name, agora
			}
			if agora.Sub(candidatoDesde) < esperaTroca {
				continue
			}
		} else {
			candidato = ""
		}
		chave := a.Name + "|" + a.Details + "|" + a.State + "|" + a.Link
		if chave == enviado || agora.Sub(ultimoEnvio) < minEntre {
			continue
		}
		if conn == nil {
			var err error
			if conn, err = conectar(cfg.ClientID); err != nil {
				conn = nil
				u.status(err.Error())
				continue
			}
		}
		a.Start = cron.entrar(a.Name, agora).Unix()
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
			conn.close()
			conn = nil
			enviado = ""
			u.status(err.Error())
			continue
		}
		enviado, ultimoEnvio, candidato = chave, agora, ""
		u.status(a.Details + " " + a.State)
	}
}
