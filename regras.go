package main

import "strings"

// regra liga uma janela (nome do programa e/ou trecho do título) ao status exibido.
type regra struct {
	exe    string // nome do programa em minúsculas, sem .exe ("" = qualquer)
	titulo string // trecho do título em minúsculas ("" = qualquer)
	nome   string // texto mostrado: "Usando <nome>"
	icone  string // URL de PNG (o Discord busca a imagem; o presenca não acessa a rede)
}

// Ordem importa: a primeira que casar vence (Claude Code roda dentro do terminal).
var regras = []regra{
	{titulo: "claude", nome: "Claude Code", icone: "https://img.icons8.com/fluency/512/claude-ai.png"},
	{exe: "code", nome: "VS Code", icone: "https://img.icons8.com/color/512/visual-studio-code-2019.png"},
	{exe: "obsidian", nome: "Obsidian", icone: "https://img.icons8.com/color/512/obsidian.png"},
	{exe: "githubdesktop", nome: "GitHub", icone: "https://img.icons8.com/fluency/512/github.png"},
	{titulo: "github", nome: "GitHub", icone: "https://img.icons8.com/fluency/512/github.png"},
	{exe: "openbot", nome: "OpenBot"}, // sem ícone público conhecido
	{exe: "cmd", nome: "CMD", icone: "https://img.icons8.com/fluency/512/command-line.png"},
	{exe: "windowsterminal", nome: "Terminal", icone: "https://img.icons8.com/fluency/512/command-line.png"},
}

// casar devolve a regra da janela em foco, ou false se não for algo da lista.
func casar(exe, titulo string) (regra, bool) {
	exe, titulo = strings.ToLower(exe), strings.ToLower(titulo)
	for _, r := range regras {
		if (r.exe == "" || r.exe == exe) && (r.titulo == "" || strings.Contains(titulo, r.titulo)) {
			return r, true
		}
	}
	return regra{}, false
}
