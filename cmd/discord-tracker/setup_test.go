package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIDValido(t *testing.T) {
	bons := []string{"1578200455572365482", " 1578200455572365482\r\n", "12345678901234567"}
	ruins := []string{"", "abc", "123", "1578200455572365482 1578200455572365482", "15782004555723654821578", "https://discord.com/developers/applications/1578200455572365482", "1578200455572365x82"}
	for _, s := range bons {
		if !idValido(s) {
			t.Errorf("%q devia valer", s)
		}
	}
	for _, s := range ruins {
		if idValido(s) {
			t.Errorf("%q não devia valer", s)
		}
	}
}

func TestGravarClientIDPreservaOResto(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "config.json")
	if err := gravarClientID(p, "1578200455572365482"); err != nil { // arquivo novo, pasta nova
		t.Fatal(err)
	}
	os.WriteFile(p, []byte(`{"client_id":"","exibir_na_lista":"estado","desativados":["Netflix"],"regras":[{"exe":"figma","nome":"F"}]}`), 0o644)
	if err := gravarClientID(p, " 1578200455572365482\n"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("saída inválida: %v", err)
	}
	if m["client_id"] != "1578200455572365482" || m["exibir_na_lista"] != "estado" || len(m["desativados"].([]any)) != 1 || len(m["regras"].([]any)) != 1 {
		t.Errorf("perdeu campos: %s", b)
	}
}

func TestGravarClientIDNaoMexeEmArquivoQuebrado(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(p, []byte(`{ quebrado`), 0o644)
	if err := gravarClientID(p, "1578200455572365482"); err == nil {
		t.Error("devia recusar")
	}
	if b, _ := os.ReadFile(p); string(b) != `{ quebrado` {
		t.Error("não podia sobrescrever o arquivo quebrado")
	}
	if err := gravarClientID(p, "abc"); err == nil {
		t.Error("ID inválido devia dar erro")
	}
}

func TestBoasVindasMencionaOsPassos(t *testing.T) {
	for _, s := range []string{"New Application", "APPLICATION ID", "Colar Application ID"} {
		if !strings.Contains(textoBoasVindas, s) {
			t.Errorf("texto de boas-vindas sem %q", s)
		}
	}
}

func TestNomeDoExe(t *testing.T) {
	casos := map[string]string{"figma": "Figma", "obs-studio.exe": "Obs Studio", "Code.exe": "Code", "my_app": "My App", "7zFM": "7zfm"}
	for in, want := range casos {
		if got := nomeDoExe(in); got != want {
			t.Errorf("nomeDoExe(%q) = %q, esperado %q", in, got, want)
		}
	}
}

func TestGravarRegra(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(p, []byte(`{"client_id":"123","desativados":["Netflix"],"regras":[{"exe":"figma","nome":"F"}]}`), 0o644)
	if novo, err := gravarRegra(p, "Obs64.exe", "Obs64"); !novo || err != nil {
		t.Fatalf("novo=%v err=%v", novo, err)
	}
	if novo, _ := gravarRegra(p, "figma", "Figma"); novo {
		t.Error("não devia duplicar regra do mesmo programa")
	}
	if novo, _ := gravarRegra(p, "OBS64", "Outro"); novo {
		t.Error("comparação de programa não pode diferenciar maiúsculas")
	}
	var m map[string]any
	b, _ := os.ReadFile(p)
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	regras := m["regras"].([]any)
	if len(regras) != 2 || m["client_id"] != "123" || len(m["desativados"].([]any)) != 1 {
		t.Errorf("config errada: %s", b)
	}
	if r := regras[1].(map[string]any); r["exe"] != "obs64" || r["detalhes"] != "Usando {nome}" {
		t.Errorf("regra nova errada: %v", r)
	}
	// a regra nova funciona de ponta a ponta
	t.Setenv("DISCORD_TRACKER_DIR", filepath.Dir(p))
	_, rs, err := carregar()
	if err != nil {
		t.Fatal(err)
	}
	if a, ok := montar(rs, "obs64", "OBS 30.0", ""); !ok || a.Details != "Usando Obs64" {
		t.Errorf("regra gravada não casou: %+v", a)
	}
	if _, err := gravarRegra(p, "", "x"); err == nil {
		t.Error("exe vazio devia dar erro")
	}
}

func TestStatusManual(t *testing.T) {
	if textoManual("  Estudando Go\r\nsegunda linha ") != "Estudando Go" {
		t.Error("só a 1ª linha")
	}
	if textoManual("x") != "" || textoManual("   ") != "" {
		t.Error("muito curto não vale")
	}
	if got := []rune(textoManual(strings.Repeat("ã", 100))); len(got) != 60 {
		t.Errorf("devia cortar em 60, ficou %d", len(got))
	}
	p := presetsManuais([]string{"Estudando", "Revisando PRs", "x", "  "})
	if len(p) != 5 || p[4] != "Revisando PRs" { // "Estudando" já existe; "x" e vazio não servem
		t.Errorf("presets = %v", p)
	}
}

func TestEstadoGuardaManual(t *testing.T) {
	t.Setenv("DISCORD_TRACKER_DIR", t.TempDir())
	estadoSalvo{Manual: "Em reunião"}.salvar()
	if carregarEstado().Manual != "Em reunião" {
		t.Error("manual não foi salvo")
	}
}

func TestAtividadeManual(t *testing.T) {
	for _, p := range presetsManuais(nil) { // todo texto pronto tem ícone próprio
		a := atividadeManual(p)
		if !strings.Contains(a.LargeImage, "/docs/icones/manual-") || a.Details != p {
			t.Errorf("%q: %+v", p, a)
		}
		if _, err := os.Stat("../../docs/icones/" + strings.TrimPrefix(a.LargeImage, raw+"icones/")); err != nil {
			t.Errorf("%q: arquivo do ícone não existe no repositório: %v", p, err)
		}
	}
	if a := atividadeManual("Revisando PRs"); a.LargeImage != logoURL { // texto seu: usa o logo
		t.Errorf("texto próprio devia usar o logo: %s", a.LargeImage)
	}
	a := atividadeManual("estudando")
	m := montarAtividade(&a)
	b, _ := m["buttons"].([]map[string]string)
	if len(b) != 1 || b[0]["url"] != repoURL {
		t.Errorf("botão para o projeto faltando: %v", m["buttons"])
	}
	a.Botao, a.Link = "", "" // como faz o "sem_botoes"
	if _, ok := montarAtividade(&a)["buttons"]; ok {
		t.Error("sem botão não pode enviar botão")
	}
}
