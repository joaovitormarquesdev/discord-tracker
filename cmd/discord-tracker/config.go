package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type config struct {
	ClientID      string   `json:"client_id"`
	ExibirNaLista string   `json:"exibir_na_lista"` // lista de membros mostra: "detalhes" (padrão), "estado" ou "nome"
	SemBotoes     bool     `json:"sem_botoes"`      // true = não envia o botão com link
	SemAtualizar  bool     `json:"sem_atualizar"`   // true = não procura versão nova no GitHub sozinho (o menu continua funcionando)
	Desativados   []string `json:"desativados"`     // nomes de apps que nunca aparecem, ex.: ["YouTube", "Netflix"]
	StatusManual  []string `json:"status_manual"`   // textos prontos do menu "Status manual", além dos padrão
	Pausa         struct {
		Das string `json:"das"` // "23:00"
		Ate string `json:"ate"` // "07:00"
	} `json:"pausa"` // horário em que o status fica desligado
	Perfis map[string][]string `json:"perfis"` // ex.: {"Trabalho": ["VS Code", "GitHub"]}: só esses apps aparecem
	Regras []regra             `json:"regras"` // suas regras vêm antes das padrão
}

func caminhoConfig() string {
	dir := os.Getenv("DISCORD_TRACKER_DIR") // permite apontar a pasta (usado nos testes)
	if dir == "" {
		dir, _ = os.UserConfigDir()
		dir = filepath.Join(dir, "discord-tracker")
	}
	return filepath.Join(dir, "config.json")
}

// criarConfig grava o modelo na primeira execução (não mexe numa config que já existe).
func criarConfig() {
	p := caminhoConfig()
	if _, err := os.Stat(p); os.IsNotExist(err) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		gravarAtomico(p, []byte(modeloConfig))
	}
}

// gravarAtomico escreve num arquivo temporário e renomeia: quem lê ao mesmo tempo nunca vê o arquivo pela metade.
// No Windows o rename falha enquanto outro programa (editor, antivírus) segura o arquivo: tenta de novo e,
// se continuar preso, grava direto para não perder a escolha.
func gravarAtomico(p string, b []byte) error {
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	for i := 0; i < 3; i++ {
		if os.Rename(tmp, p) == nil {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	os.Remove(tmp)
	return os.WriteFile(p, b, 0o644)
}

// carregar lê a config (sem criar nada) e junta suas regras com as padrão.
func carregar() (cfg config, regras []regra, err error) {
	b, e := os.ReadFile(caminhoConfig())
	if os.IsNotExist(e) {
		// sem config ainda: valores padrão
	} else if e != nil {
		err = e
	} else if e := json.Unmarshal(b, &cfg); e != nil {
		err = e
	}
	if v := os.Getenv("DISCORD_TRACKER_CLIENT_ID"); v != "" {
		cfg.ClientID = v
	}
	for _, r := range append(cfg.Regras, padrao...) {
		if r.preparar() {
			regras = append(regras, r)
		}
	}
	return
}

// modeloConfig é o arquivo criado na primeira execução.
const modeloConfig = `{
  "client_id": "",
  "desativados": [],
  "regras": []
}
`

// desativado diz se o app está na lista "desativados" da config.
func (c config) desativado(nome string) bool {
	for _, d := range c.Desativados {
		if strings.EqualFold(d, nome) {
			return true
		}
	}
	return false
}
