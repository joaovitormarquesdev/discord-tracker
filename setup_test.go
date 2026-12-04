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
