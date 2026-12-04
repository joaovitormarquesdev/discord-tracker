package main

import (
	"regexp"
	"strings"
)

// regra liga uma janela em foco ao status exibido.
// Textos aceitam {nome} e {projeto}; uma linha com {projeto} some se o projeto não for achado.
type regra struct {
	Exe      string `json:"exe"`      // programas em minúsculas, sem .exe, separados por vírgula ("" = qualquer)
	Titulo   string `json:"titulo"`   // trecho do título da janela (minúsculas; "" = qualquer)
	Regex    string `json:"regex"`    // alternativa a titulo: o título da janela precisa casar (sem diferenciar maiúsculas)
	Nome     string `json:"nome"`     // ex.: "VS Code"; aparece em "Jogando <nome>"
	Icone    string `json:"icone"`    // URL de PNG; o Discord é quem baixa
	Detalhes string `json:"detalhes"` // 1ª linha (padrão: "Usando {nome}")
	Estado   string `json:"estado"`   // 2ª linha
	Projeto  string `json:"projeto"`  // regex com 1 grupo, aplicada ao título, que acha o projeto
	re, reT  *regexp.Regexp
}

const (
	icoClaude   = "https://img.icons8.com/fluency/512/claude-ai.png"
	icoCode     = "https://img.icons8.com/color/512/visual-studio-code-2019.png"
	icoObsidian = "https://img.icons8.com/color/512/obsidian.png"
	icoGitHub   = "https://img.icons8.com/fluency/512/github.png"
	icoTerminal = "https://img.icons8.com/fluency/512/command-line.png"
	terminais   = "windowsterminal,cmd,powershell,pwsh,conhost,alacritty,wezterm-gui"
	// "· dono/repo · GitHub" (ou "· dono/repo@abc1234 · GitHub" em commits): o fim dos títulos do GitHub.
	repoFim = `· ([\w.-]+/[\w.-]+)(?:@[0-9a-f]+)? · GitHub`
)

func gh(regex, detalhes string) regra {
	return regra{Regex: regex, Nome: "GitHub", Icone: icoGitHub, Detalhes: detalhes, Estado: "{projeto}", Projeto: repoFim}
}

// Ordem importa: a primeira que casar vence.
var padrao = []regra{
	{Exe: terminais + ",code", Titulo: "claude", Nome: "Claude Code", Icone: icoClaude},
	// Título do VS Code: "arquivo - projeto - Visual Studio Code" (ou "projeto - Visual Studio Code").
	{Exe: "code", Nome: "VS Code", Icone: icoCode, Estado: "Editando {projeto}", Projeto: `(?:.* - )?(.+?) - Visual Studio Code\s*$`},
	{Exe: "obsidian", Nome: "Obsidian", Icone: icoObsidian},
	// GitHub, pelo título da aba. Mais específicas primeiro.
	gh(`· Pull Request #\d+ ·`, "Revisando PR"),
	gh(`^Open a pull request`, "Abrindo PR"),
	gh(`^Comparing `, "Comparando branches"),
	gh(`· Issue #\d+ ·`, "Vendo issue"),
	gh(`^New Issue ·`, "Criando issue"),
	gh(`· [\w.-]+/[\w.-]+@[0-9a-f]{7,} · GitHub`, "Vendo commit"),
	gh(`^Commits ·`, "Vendo commits"),
	gh(`^Pull requests ·`, "Vendo PRs"),
	gh(`^Issues ·`, "Vendo issues"),
	gh(`^Actions ·`, "Vendo Actions"),
	gh(`^Releases? ·|· Release `, "Vendo releases"),
	gh(`^Discussions ·|· Discussion #\d+ ·`, "Nas discussões"),
	gh(`^Security ·|^Dependabot `, "Vendo segurança"),
	gh(`^Insights ·|^Pulse `, "Vendo métricas"),
	gh(` at [\w./-]+ · [\w.-]+/[\w.-]+ · GitHub`, "Lendo código"),
	{Regex: `^GitHub - `, Nome: "GitHub", Icone: icoGitHub, Detalhes: "Vendo repositório", Estado: "{projeto}", Projeto: `GitHub - ([\w.-]+/[\w.-]+)`},
	{Exe: "githubdesktop", Nome: "GitHub", Icone: icoGitHub, Detalhes: "No GitHub Desktop"},
	{Titulo: "github", Nome: "GitHub", Icone: icoGitHub, Detalhes: "No GitHub", Estado: "{projeto}", Projeto: `([\w.-]+/[\w.-]+)`},
	{Exe: "openbot", Nome: "OpenBot", Icone: "openbot"}, // "openbot" = chave do asset enviado no Portal (Rich Presence > Recursos de arte)
	{Exe: terminais, Nome: "Terminal", Icone: icoTerminal, Detalhes: "No terminal"},
}

// preparar compila as regex; regra inválida é descartada.
func (r *regra) preparar() bool {
	var err error
	if r.Regex != "" {
		if r.reT, err = regexp.Compile("(?i)" + r.Regex); err != nil {
			return false
		}
	}
	if r.Projeto != "" {
		if r.re, err = regexp.Compile(r.Projeto); err != nil || r.re.NumSubexp() < 1 {
			return false
		}
	}
	return true
}

func (r *regra) casa(exe, tituloMin, titulo string) bool {
	if r.Exe != "" && !strings.Contains(","+r.Exe+",", ","+exe+",") {
		return false
	}
	if r.Titulo != "" && !strings.Contains(tituloMin, r.Titulo) {
		return false
	}
	return r.reT == nil || r.reT.MatchString(titulo)
}

func expandir(tpl, nome, projeto string) string {
	if strings.Contains(tpl, "{projeto}") && projeto == "" {
		return ""
	}
	return strings.NewReplacer("{nome}", nome, "{projeto}", projeto).Replace(tpl)
}

// montar escolhe a regra da janela e devolve a atividade; ok=false se nenhuma casar.
// Com apenas != "", só consideram-se regras com esse Nome.
func montar(regras []regra, exe, titulo, apenas string) (a activity, ok bool) {
	exeL, tituloL := strings.ToLower(exe), strings.ToLower(titulo)
	for i := range regras {
		r := &regras[i]
		if (apenas != "" && r.Nome != apenas) || !r.casa(exeL, tituloL, titulo) {
			continue
		}
		projeto := ""
		if r.re != nil {
			if m := r.re.FindStringSubmatch(titulo); m != nil {
				projeto = strings.TrimSpace(m[1])
			}
		}
		det := r.Detalhes
		if det == "" {
			det = "Usando {nome}"
		}
		return activity{
			Name:       r.Nome,
			Details:    expandir(det, r.Nome, projeto),
			State:      expandir(r.Estado, r.Nome, projeto),
			LargeImage: r.Icone,
			LargeText:  r.Nome,
		}, true
	}
	return activity{}, false
}

// nomes lista os nomes das regras, sem repetir, na ordem.
func nomes(regras []regra) (out []string) {
	vistos := map[string]bool{}
	for _, r := range regras {
		if !vistos[r.Nome] {
			vistos[r.Nome] = true
			out = append(out, r.Nome)
		}
	}
	return
}

// abertos diz quais apps das regras têm janela aberta.
func abertos(regras []regra, lista []janela) map[string]bool {
	m := map[string]bool{}
	for _, j := range lista {
		if a, ok := montar(regras, j.exe, j.titulo, ""); ok {
			m[a.Name] = true
		}
	}
	return m
}

// doApp acha, entre as janelas abertas (da frente para trás), a primeira do app escolhido.
func doApp(regras []regra, nome string, lista []janela) (activity, bool) {
	for _, j := range lista {
		if a, ok := montar(regras, j.exe, j.titulo, nome); ok {
			return a, true
		}
	}
	return activity{}, false
}
