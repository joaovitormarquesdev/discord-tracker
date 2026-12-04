package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func pastaTemp(t *testing.T) string {
	d := t.TempDir()
	t.Setenv("DISCORD_TRACKER_DIR", d)
	t.Setenv("DISCORD_TRACKER_CLIENT_ID", "")
	return d
}

func TestPrimeiraExecucaoCriaConfig(t *testing.T) {
	d := pastaTemp(t)
	cfg, regras, err := carregar()
	if err != nil || cfg.ClientID != "" {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
	if len(regras) != len(padrao) {
		t.Errorf("devia ter as %d regras padrão, tem %d", len(padrao), len(regras))
	}
	// só ler (--versao, --teste) não cria arquivo nenhum
	if _, err := os.Stat(filepath.Join(d, "config.json")); !os.IsNotExist(err) {
		t.Error("carregar não deve criar o config.json")
	}
	criarConfig()
	if _, err := os.Stat(filepath.Join(d, "config.json")); err != nil {
		t.Error("config.json não foi criado")
	}
	if cfg, _, err := carregar(); err != nil || cfg.ClientID != "" {
		t.Errorf("modelo criado inválido: cfg=%+v err=%v", cfg, err)
	}
}

func TestCriarConfigNaoSobrescreve(t *testing.T) {
	d := pastaTemp(t)
	p := filepath.Join(d, "config.json")
	os.WriteFile(p, []byte(`{"client_id":"999"}`), 0o644)
	criarConfig()
	if b, _ := os.ReadFile(p); string(b) != `{"client_id":"999"}` {
		t.Errorf("config do usuário foi alterada: %s", b)
	}
}

func TestGravarAtomicoNaoDeixaTemporario(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "x.json")
	for _, s := range []string{"um", "dois"} { // a segunda gravação substitui um arquivo que já existe
		if err := gravarAtomico(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	if b, _ := os.ReadFile(p); string(b) != "dois" {
		t.Errorf("conteúdo %q, esperado dois", b)
	}
	if _, err := os.Stat(p + ".tmp"); !os.IsNotExist(err) {
		t.Error("ficou o arquivo temporário")
	}
}

func TestConfigDoUsuario(t *testing.T) {
	d := pastaTemp(t)
	os.WriteFile(filepath.Join(d, "config.json"), []byte(`{
	  "client_id": "999", "exibir_na_lista": "estado", "sem_botoes": true,
	  "pausa": {"das": "23:00", "ate": "07:00"},
	  "perfis": {"Trabalho": ["VS Code"]},
	  "regras": [
	    {"exe": "figma", "nome": "Meu Figma", "detalhes": "Desenhando"},
	    {"exe": "x", "nome": "Quebrada", "projeto": "(abre"},
	    {"exe": "y", "nome": "SemGrupo", "projeto": "abc"}
	  ]}`), 0o644)
	cfg, regras, err := carregar()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ClientID != "999" || cfg.ExibirNaLista != "estado" || !cfg.SemBotoes || cfg.Pausa.Das != "23:00" || len(cfg.Perfis["Trabalho"]) != 1 {
		t.Errorf("cfg lida errada: %+v", cfg)
	}
	if a, ok := montar(regras, "figma", "Design", ""); !ok || a.Name != "Meu Figma" {
		t.Errorf("regra do usuário devia vir antes da padrão: %+v", a)
	}
	for _, r := range regras {
		if r.Nome == "Quebrada" || r.Nome == "SemGrupo" {
			t.Errorf("regra inválida %q devia ser descartada", r.Nome)
		}
	}
}

func TestConfigInvalidaDaErroMasNaoQuebra(t *testing.T) {
	d := pastaTemp(t)
	os.WriteFile(filepath.Join(d, "config.json"), []byte(`{ isto não é json`), 0o644)
	_, regras, err := carregar()
	if err == nil {
		t.Error("devia reportar o JSON inválido")
	}
	if len(regras) == 0 {
		t.Error("mesmo assim as regras padrão devem funcionar")
	}
}

func TestClientIDPeloAmbiente(t *testing.T) {
	pastaTemp(t)
	t.Setenv("DISCORD_TRACKER_CLIENT_ID", "777")
	if cfg, _, _ := carregar(); cfg.ClientID != "777" {
		t.Errorf("client_id = %q", cfg.ClientID)
	}
}

func TestEstadoSalvaECarrega(t *testing.T) {
	pastaTemp(t)
	estadoSalvo{Bloqueados: []string{"Obsidian", "Docker"}, Fixo: "VS Code", Perfil: "Trabalho"}.salvar()
	e := carregarEstado()
	if e.Fixo != "VS Code" || e.Perfil != "Trabalho" || len(e.Bloqueados) != 2 || e.Bloqueados[0] != "Docker" {
		t.Errorf("estado = %+v", e)
	}
	os.WriteFile(caminhoEstado(), []byte("lixo"), 0o644)
	if e := carregarEstado(); e.Fixo != "" {
		t.Error("estado corrompido deve voltar vazio")
	}
}

func TestIconeEhIcoValido(t *testing.T) {
	b := icone()
	if len(b) < 100 || b[2] != 1 || b[4] != 1 { // ICONDIR: tipo 1, 1 imagem
		t.Errorf("ICO inválido (%d bytes)", len(b))
	}
}

func TestAppsDesativados(t *testing.T) {
	d := pastaTemp(t)
	os.WriteFile(filepath.Join(d, "config.json"), []byte(`{"client_id":"1","desativados":["youtube","Netflix"]}`), 0o644)
	cfg, _, _ := carregar()
	if !cfg.desativado("YouTube") || !cfg.desativado("netflix") || cfg.desativado("VS Code") {
		t.Errorf("desativados: %v", cfg.Desativados)
	}
}

func TestModeloDaPrimeiraExecucaoEhJSONValido(t *testing.T) {
	pastaTemp(t)
	criarConfig()
	b, _ := os.ReadFile(caminhoConfig())
	var cfg config
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatalf("modelo inválido: %v\n%s", err, b)
	}
}

func TestGravarAtomicoComArquivoPreso(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.json")
	os.WriteFile(p, []byte("velho"), 0o644)
	f, err := os.Open(p) // outro programa com o arquivo aberto: no Windows o rename falha
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := gravarAtomico(p, []byte("novo")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "novo" {
		t.Errorf("a escolha se perdeu: %q", b)
	}
}
