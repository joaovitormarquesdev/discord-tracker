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
	u.executar(nomes(regras))
}

func rodar(cfg config, regras []regra, u *ui) {
	var (
		conn        *ipc
		enviado     string
		inicio      time.Time
		ultimoEnvio time.Time
		foraDesde   time.Time
		modCfg      time.Time
	)
	apagar := func() {
		if conn != nil && enviado != "" {
			if conn.definir(nil) != nil {
				conn.close()
				conn = nil
			}
		}
		enviado, inicio, foraDesde = "", time.Time{}, time.Time{}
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
			} else {
				u.status("Config inválida: " + err.Error())
			}
		}
		lista := janelas()
		u.marcarAbertos(abertos(regras, lista))
		if cfg.ClientID == "" {
			u.status("Falta o client_id (menu > Abrir configuração)")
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
		if !ok { // nada da lista: nada é enviado; depois de um tempo o status some
			if enviado != "" {
				if foraDesde.IsZero() {
					foraDesde = time.Now()
				} else if time.Since(foraDesde) >= apagarDepois {
					apagar()
					u.status("Nada para mostrar")
				}
			}
			continue
		}
		foraDesde = time.Time{}
		chave := a.Name + "|" + a.Details + "|" + a.State + "|" + a.Link
		if chave == enviado || time.Since(ultimoEnvio) < minEntre {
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
		if inicio.IsZero() {
			inicio = time.Now()
		}
		a.Start = inicio.Unix()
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
			u.status(err.Error())
			continue
		}
		enviado, ultimoEnvio = chave, time.Now()
		u.status(a.Details + " " + a.State)
	}
}
