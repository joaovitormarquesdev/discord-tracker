package main

import "testing"

func TestCasar(t *testing.T) {
	casos := []struct{ exe, titulo, nome string }{
		{"WindowsTerminal", "claude - projeto", "Claude Code"},
		{"Code", "main.go - presenca", "VS Code"},
		{"Obsidian", "Início", "Obsidian"},
		{"chrome", "joao/presenca · GitHub", "GitHub"},
		{"OpenBot", "OpenBot", "OpenBot"},
		{"cmd", "Prompt", "CMD"},
		{"zen", "YouTube", ""},
	}
	for _, c := range casos {
		r, ok := casar(c.exe, c.titulo)
		if c.nome == "" && ok || c.nome != "" && (!ok || r.nome != c.nome) {
			t.Errorf("casar(%q,%q) = %q,%v; esperado %q", c.exe, c.titulo, r.nome, ok, c.nome)
		}
	}
}
