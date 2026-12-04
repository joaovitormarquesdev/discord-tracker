package main

import "testing"

func TestMontar(t *testing.T) {
	_, regras, _ := carregarPadrao()
	casos := []struct{ exe, titulo, det, estado string }{
		{"WindowsTerminal", "✳ Claude Code", "Usando Claude Code", ""},
		{"Code", "main.go - discord-tracker - Visual Studio Code", "Usando VS Code", "Editando discord-tracker"},
		{"Code", "discord-tracker - Visual Studio Code", "Usando VS Code", "Editando discord-tracker"},
		{"Code", "● main.go - meu - app - Visual Studio Code", "Usando VS Code", "Editando app"},
		{"Code", "Visual Studio Code", "Usando VS Code", ""},
		{"Obsidian", "Início - Projetos - Obsidian v1.8", "Usando Obsidian", ""},
		{"zen", "Fix timeout by joao · Pull Request #11 · matheusmongarde/garimpo · GitHub", "Revisando PR", "matheusmongarde/garimpo"},
		{"zen", "Rastro volta vazio · Issue #10 · matheusmongarde/garimpo · GitHub", "Vendo issue", "matheusmongarde/garimpo"},
		{"zen", "joaovitormarquesdev/faro: fork · GitHub", "No GitHub", "joaovitormarquesdev/faro"},
		{"zen", "GitHub - joao/faro: fork", "Vendo repositório", "joao/faro"},
		{"zen", "fix: timeout · joao/faro@a1b2c3d · GitHub", "Vendo commit", "joao/faro"},
		{"zen", "Commits · joao/faro · GitHub", "Vendo commits", "joao/faro"},
		{"zen", "Actions · joao/faro · GitHub", "Vendo Actions", "joao/faro"},
		{"zen", "Comparing main...feat/x · joao/faro · GitHub", "Comparando branches", "joao/faro"},
		{"zen", "Open a pull request · joao/faro · GitHub", "Abrindo PR", "joao/faro"},
		{"zen", "faro/src/main.go at main · joao/faro · GitHub", "Lendo código", "joao/faro"},
		{"zen", "fix/timeout x by joao · Pull Request #3 · joao/faro · GitHub", "Revisando PR", "joao/faro"},
		{"zen", "Releases · joao/faro · GitHub", "Vendo releases", "joao/faro"},
		{"chrome", "Claude", "", ""}, // aba do Claude no navegador não é Claude Code
		{"OpenBot", "OpenBot", "Usando OpenBot", ""},
		{"cmd", "Prompt", "No terminal", ""},
	}
	for _, c := range casos {
		a, ok := montar(regras, c.exe, c.titulo, "")
		if c.det == "" {
			if ok {
				t.Errorf("%q/%q não devia casar, deu %+v", c.exe, c.titulo, a)
			}
			continue
		}
		if !ok || a.Details != c.det || a.State != c.estado {
			t.Errorf("%q/%q = %q|%q (ok=%v); esperado %q|%q", c.exe, c.titulo, a.Details, a.State, ok, c.det, c.estado)
		}
	}
}

// carregarPadrao: só as regras padrão, sem tocar no disco.
func carregarPadrao() (config, []regra, error) {
	var rs []regra
	for _, r := range padrao {
		if r.preparar() {
			rs = append(rs, r)
		}
	}
	return config{}, rs, nil
}

func TestFixarApp(t *testing.T) {
	_, regras, _ := carregarPadrao()
	lista := []janela{{"zen", "YouTube"}, {"Obsidian", "Início - Projetos - Obsidian v1.8"}, {"Code", "a.go - app - Visual Studio Code"}}
	if a, ok := doApp(regras, "VS Code", lista); !ok || a.State != "Editando app" {
		t.Errorf("VS Code fixado: %+v %v", a, ok)
	}
	if _, ok := doApp(regras, "GitHub", lista); ok {
		t.Error("GitHub não está aberto")
	}
	ab := abertos(regras, lista)
	if !ab["VS Code"] || !ab["Obsidian"] || ab["GitHub"] {
		t.Errorf("abertos: %v", ab)
	}
}

func TestBotao(t *testing.T) {
	_, regras, _ := carregarPadrao()
	casos := []struct{ exe, titulo, botao, link string }{
		{"zen", "Fix by joao · Pull Request #11 · joao/faro · GitHub", "Ver PR", "https://github.com/joao/faro/pull/11"},
		{"zen", "Bug · Issue #10 · joao/faro · GitHub", "Ver issue", "https://github.com/joao/faro/issues/10"},
		{"zen", "Commits · joao/faro · GitHub", "Ver repositório", "https://github.com/joao/faro"},
		{"zen", "GitHub - joao/faro: fork", "Ver repositório", "https://github.com/joao/faro"},
		{"zen", "joaovitormarquesdev (João Vitor) · GitHub", "Ver perfil", "https://github.com/joaovitormarquesdev"},
		{"zen", "GitHub", "", ""}, // sem repositório no título: sem botão
		{"Code", "a.go - app - Visual Studio Code", "", ""},
	}
	for _, c := range casos {
		a, ok := montar(regras, c.exe, c.titulo, "")
		if !ok || a.Botao != c.botao || a.Link != c.link {
			t.Errorf("%q: botão %q %q (ok=%v); esperado %q %q", c.titulo, a.Botao, a.Link, ok, c.botao, c.link)
		}
	}
	if a, _ := montar(regras, "zen", "joaovitormarquesdev (João Vitor) · GitHub", ""); a.Details != "Vendo perfil" || a.State != "joaovitormarquesdev" {
		t.Errorf("perfil: %+v", a)
	}
}
