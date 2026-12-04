package main

import (
	"encoding/json"
	"strings"
	"testing"
)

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

func TestPadraoValido(t *testing.T) {
	for _, r := range padrao {
		c := r
		if !c.preparar() {
			t.Errorf("regra inválida: %+v", r)
		}
	}
}

func TestMontar(t *testing.T) {
	_, regras, _ := carregarPadrao()
	gh := func(titulo, det, estado string) struct{ exe, titulo, det, estado string } {
		return struct{ exe, titulo, det, estado string }{"zen", titulo, det, estado}
	}
	casos := []struct{ exe, titulo, det, estado string }{
		{"WindowsTerminal", "✳ Claude Code", "Programando com o Claude Code", ""},
		{"Code", "main.go - discord-tracker - Visual Studio Code", "Escrevendo Go", "no projeto discord-tracker"},
		{"Code", "discord-tracker - Visual Studio Code", "Usando VS Code", "no projeto discord-tracker"},
		{"Code", "● app.tsx - meu - app - Visual Studio Code", "Escrevendo TypeScript (React)", "no projeto app"},
		{"Code", "Visual Studio Code", "Usando VS Code", ""},
		{"Cursor", "util.py - api - Cursor", "Escrevendo Python", "no projeto api"},
		{"idea64", "meu-app – Main.java", "Programando no IntelliJ IDEA", "no projeto meu-app"},
		{"Obsidian", "Início - Projetos - Obsidian v1.8", "Organizando notas", ""},
		{"Docker Desktop", "Docker Desktop", "Cuidando de containers", ""},
		{"figma", "Design – Figma", "Desenhando interfaces no Figma", ""},
		{"zen", "Vercel Dashboard – Vercel", "Cuidando de deploys na Vercel", ""},
		gh("Fix timeout by joao · Pull Request #11 · matheusmongarde/garimpo · GitHub", "Revisando PR", "matheusmongarde/garimpo"),
		gh("Rastro volta vazio · Issue #10 · matheusmongarde/garimpo · GitHub", "Vendo issue", "matheusmongarde/garimpo"),
		gh("joaovitormarquesdev/faro: fork · GitHub", "Vendo repositório", "joaovitormarquesdev/faro"),
		gh("GitHub - joao/faro: fork", "Vendo repositório", "joao/faro"),
		// home de repositório no navegador: sem "GitHub" no título
		gh("joao/discord-tracker: Show on Discord what you are doing. — Zen Browser", "Vendo repositório", "joao/discord-tracker"),
		gh("joao/discord-tracker — Zen Browser", "Vendo repositório", "joao/discord-tracker"),
		gh("fix: timeout · joao/faro@a1b2c3d · GitHub", "Vendo commit", "joao/faro"),
		gh("Commits · joao/faro · GitHub", "Vendo commits", "joao/faro"),
		gh("Actions · joao/faro · GitHub", "Vendo Actions", "joao/faro"),
		gh("Comparing main...feat/x · joao/faro · GitHub", "Comparando branches", "joao/faro"),
		gh("Open a pull request · joao/faro · GitHub", "Abrindo PR", "joao/faro"),
		gh("faro/src/main.go at main · joao/faro · GitHub", "Lendo código", "joao/faro"),
		gh("fix/timeout x by joao · Pull Request #3 · joao/faro · GitHub", "Revisando PR", "joao/faro"),
		gh("Releases · joao/faro · GitHub", "Vendo releases", "joao/faro"),
		{"OpenBot", "OpenBot", "Trabalhando com agentes de IA", ""},
		{"cmd", "Prompt", "Rodando comandos no CMD", ""},
		{"pwsh", "PowerShell", "Rodando comandos no PowerShell", ""},
		{"chrome", "Claude Code overview - Anthropic", "", ""}, // página sobre Claude Code não é o Claude
		{"zen", "Claude — Zen Browser", "Conversando com o Claude", ""},
		{"claude", "Claude", "Conversando com o Claude", ""},
		{"zen", "Nova conversa - ChatGPT — Zen Browser", "Conversando com o ChatGPT", ""},
		{"Code", "joao/app: x", "Usando VS Code", ""}, // fora de navegador, "dono/repo:" não vira GitHub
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

func TestFixarApp(t *testing.T) {
	_, regras, _ := carregarPadrao()
	lista := []janela{{"zen", "YouTube"}, {"Obsidian", "Início - Projetos - Obsidian v1.8"}, {"Code", "a.go - app - Visual Studio Code"}}
	if a, ok := doApp(regras, "VS Code", lista); !ok || a.State != "no projeto app" {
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
		{"zen", "joao/faro: fork — Zen Browser", "Ver repositório", "https://github.com/joao/faro"},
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

func TestNovos(t *testing.T) {
	_, regras, _ := carregarPadrao()
	casos := []struct{ exe, titulo, det, estado, pequeno string }{
		{"zen", "joaovitormarquesdev (Joao Vitor Marques) — Zen Browser", "Vendo perfil", "joaovitormarquesdev", ""},
		{"chrome", "torvalds (Linus Torvalds) - Google Chrome", "Vendo perfil", "torvalds", ""},
		{"zen", "Mercury (planet) — Zen Browser", "", "", ""},
		{"zen", "Python (programming language) - Wikipedia — Zen Browser", "", "", ""},
		{"zen", "localhost:5173 — Zen Browser", "", "", ""}, // regra Localhost removida: pelo título não dá para saber
		{"zen", "Meu App - localhost:3000 — Zen Browser", "", "", ""},
		{"cmd", "C:/WINDOWS/system32/cmd.exe - go test ./...", "Rodando testes em Go", "", "Rodando testes em Go"},
		{"cmd", "C:/WINDOWS/system32/cmd.exe - npm test", "Rodando testes (npm)", "", "Rodando testes (npm)"},
		{"cmd", "C:/WINDOWS/system32/cmd.exe - npm run dev", "Rodando o servidor de desenvolvimento", "", "Rodando o servidor de desenvolvimento"},
		{"cmd", "C:/WINDOWS/system32/cmd.exe - go build .", "Compilando o projeto", "", ""},
		{"cmd", "C:/WINDOWS/system32/cmd.exe", "Rodando comandos no CMD", "", ""},
		{"Code", "main.go - app - Visual Studio Code", "Escrevendo Go", "no projeto app", "Go"},
		{"Code", "app.tsx - app - Visual Studio Code", "Escrevendo TypeScript (React)", "no projeto app", "TypeScript (React)"},
		{"Code", "notas.txt - app - Visual Studio Code", "Usando VS Code", "no projeto app", ""},
	}
	for _, c := range casos {
		a, ok := montar(regras, c.exe, c.titulo, "")
		if c.det == "" {
			if ok && a.Name == "GitHub" || ok && a.Name == "Localhost" {
				t.Errorf("%q não devia casar: %+v", c.titulo, a)
			}
			continue
		}
		if !ok || a.Details != c.det || a.State != c.estado || a.SmallText != c.pequeno {
			t.Errorf("%q = %q|%q|%q (ok=%v); esperado %q|%q|%q", c.titulo, a.Details, a.State, a.SmallText, ok, c.det, c.estado, c.pequeno)
		}
		if c.pequeno != "" && a.SmallImage == "" {
			t.Errorf("%q: sem ícone pequeno", c.titulo)
		}
	}
}

// Títulos estranhos nunca devem derrubar o programa nem gerar textos que o Discord recusa.
func TestTitulosEstranhos(t *testing.T) {
	_, regras, _ := carregarPadrao()
	titulos := []string{"", " ", "—", "\x00\xff", "((((", "a/b:", "· · · GitHub", "(X)", "a (B)", "go test",
		string(make([]byte, 5000)), "日本語のタイトル — Zen Browser", "x/y@abcdef · GitHub", "🔥 app.go - p - Visual Studio Code"}
	for _, exe := range []string{"", "zen", "Code", "cmd", "OpenBot", "chrome"} {
		for _, ti := range titulos {
			a, ok := montar(regras, exe, ti, "")
			if !ok {
				continue
			}
			if a.Details == "" {
				t.Errorf("%q/%q: Details vazio", exe, ti)
			}
			if act := montarAtividade(&a); act["details"] == nil {
				t.Errorf("%q/%q: o Discord receberia atividade sem details", exe, ti)
			}
		}
	}
}

func TestAppsNovosETipos(t *testing.T) {
	_, regras, _ := carregarPadrao()
	casos := []struct {
		exe, titulo, nome, det string
		tipo                   int
	}{
		{"zen", "Aprendendo Go em 1 hora - YouTube — Zen Browser", "YouTube", "Vendo vídeos", 3},
		{"chrome", "(3) YouTube - Google Chrome", "YouTube", "Vendo vídeos", 3},
		{"Spotify", "Artista - Música", "Spotify", "Ouvindo música", 2},
		{"zen", "How to X - Stack Overflow — Zen Browser", "Stack Overflow", "Procurando respostas no Stack Overflow", 0},
		{"zen", "Array - JavaScript | MDN — Zen Browser", "MDN", "Lendo a documentação do MDN", 0},
		{"zen", "Netflix — Zen Browser", "Netflix", "Vendo algo na Netflix", 3},
		{"zen", "streamer - Twitch — Zen Browser", "Twitch", "Vendo lives", 3},
		{"windsurf", "main.go - app - Windsurf", "Windsurf", "Escrevendo Go", 0},
		{"zed", "app — main.go", "Zed", "Programando no Zed", 0},
	}
	for _, c := range casos {
		a, ok := montar(regras, c.exe, c.titulo, "")
		if !ok || a.Name != c.nome || a.Details != c.det || a.Tipo != c.tipo {
			t.Errorf("%q: %q|%q tipo %d (ok=%v); esperado %q|%q tipo %d", c.titulo, a.Name, a.Details, a.Tipo, ok, c.nome, c.det, c.tipo)
		}
		if a.Details != "" && (len(a.State) > 0 && c.nome == "YouTube") {
			t.Errorf("YouTube não deve enviar o título do vídeo: %q", a.State)
		}
	}
	// o título do vídeo/música nunca vai para o Discord
	for _, exe := range []string{"zen", "Spotify"} {
		a, _ := montar(regras, exe, "Segredo do vídeo - YouTube — Zen Browser", "")
		if act := montarAtividade(&a); act["details"] == "" || containsTexto(act, "Segredo") {
			t.Errorf("vazou o título: %v", act)
		}
	}
	if tipoDe("assistindo") != 3 || tipoDe("OUVINDO") != 2 || tipoDe("competindo") != 5 || tipoDe("") != 0 || tipoDe("x") != 0 {
		t.Error("tipoDe")
	}
	if act := montarAtividade(&activity{Details: "Vendo vídeos", Tipo: 3}); act["type"] != 3 {
		t.Errorf("type não foi enviado: %v", act)
	}
	if act := montarAtividade(&activity{Details: "Usando VS Code"}); act["type"] != nil {
		t.Error("jogando não precisa de type")
	}
}

func containsTexto(act map[string]any, s string) bool {
	b, _ := json.Marshal(act)
	return strings.Contains(string(b), s)
}

func TestAppsNovosDaV012(t *testing.T) {
	_, rs, _ := carregarPadrao()
	casos := []struct{ exe, titulo, nome string }{
		{"photoshop", "x.psd @ 50%", "Photoshop"}, {"adobe premiere pro", "Projeto", "Premiere Pro"},
		{"afterfx", "Comp 1", "After Effects"}, {"resolve", "DaVinci Resolve", "DaVinci Resolve"},
		{"blender", "Blender* [C:\a.blend]", "Blender"}, {"obs64", "OBS 30.0", "OBS Studio"},
		{"slack", "geral - Slack", "Slack"}, {"ms-teams", "Chat | Microsoft Teams", "Teams"}, {"zoom", "Zoom Meeting", "Zoom"},
		{"chrome", "Meet - abc-defg-hij", "Google Meet"},
		{"chrome", "Filme X | Prime Video", "Prime Video"}, {"firefox", "Disney+ | Filme", "Disney+"},
		{"msedge", "Assistir Anime - Crunchyroll", "Crunchyroll"},
		{"chrome", "Home / X", "X"}, {"chrome", "(3) Home / X", "X"}, {"chrome", "Ana on X: “oi” / X", "X"},
		{"chrome", "Feed | LinkedIn", "LinkedIn"}, {"chrome", "(2) Feed | LinkedIn", "LinkedIn"},
		{"chrome", "Google Gemini", "Gemini"}, {"chrome", "Receitas - Perplexity", "Perplexity"}, {"chrome", "DeepSeek", "DeepSeek"},
		{"eclipse", "workspace - Eclipse IDE", "Eclipse"}, {"phpstorm64", "site – index.php", "PhpStorm"},
		{"chrome", "aula.ipynb - Colab", "Google Colab"}, {"chrome", "meu app - Replit", "Replit"}, {"chrome", "Pen on CodePen", "CodePen"},
	}
	for _, c := range casos {
		if a, ok := montar(rs, c.exe, c.titulo, ""); !ok || a.Name != c.nome {
			t.Errorf("%s | %q: veio %q (ok=%v), esperado %q", c.exe, c.titulo, a.Name, ok, c.nome)
		}
	}
	// títulos reais (Zen com espaço "Little Zen", Chrome, Edge com perfil): o nome do navegador no fim não atrapalha
	reais := []struct{ exe, titulo, nome, det, estado string }{
		{"zen", "(2) Feed | LinkedIn — Little Zen", "LinkedIn", "No LinkedIn", ""},
		{"zen", "(2) João Vitor Marques | LinkedIn — Zen Browser", "LinkedIn", "No LinkedIn", ""},
		{"chrome", "(2) Feed | LinkedIn - Google Chrome", "LinkedIn", "No LinkedIn", ""},
		{"msedge", "Feed | LinkedIn - Pessoal - Microsoft​ Edge", "LinkedIn", "No LinkedIn", ""},
		{"zen", "(1) Página Inicial / X — Little Zen", "X", "Vendo o X", ""},
		{"chrome", "Home / X - Google Chrome", "X", "Vendo o X", ""},
		// achados do Revisor: o trecho antes do nome do Chrome é da página, não perfil
		{"chrome", "Planejamento - Claude - Google Chrome", "Claude", "Conversando com o Claude", ""},
		{"brave", "Rascunho - ChatGPT - Brave", "ChatGPT", "Conversando com o ChatGPT", ""},
		{"opera", "Vídeo - YouTube - Opera", "YouTube", "Vendo vídeos", ""},
		{"chrome", "Como fazer X - Stack Overflow - Google Chrome", "Stack Overflow", "Procurando respostas no Stack Overflow", ""},
		// Edge atual: "- Perfil — Microsoft Edge" (travessão), às vezes com "e mais N páginas"
		{"msedge", "Planejamento - Claude - Perfil 1 — Microsoft​ Edge", "Claude", "Conversando com o Claude", ""},
		{"msedge", "Feed / X - Perfil 1 — Microsoft​ Edge", "X", "Vendo o X", ""},
		{"msedge", "Feed | LinkedIn e mais 3 páginas - Pessoal — Microsoft Edge", "LinkedIn", "No LinkedIn", ""},
		{"msedge", "Feed | LinkedIn - Microsoft Edge", "LinkedIn", "No LinkedIn", ""},
		{"zen", "ChatGPT: Chat, Work, Create & Code with AI — Little Zen", "ChatGPT", "Conversando com o ChatGPT", ""},
		{"zen", "Netflix Brasil - assistir a séries online, assistir a filmes online — Little Zen", "Netflix", "Vendo algo na Netflix", ""},
		{"zen", "Transform your business and become a Self-Driving Company | Replit — Little Zen", "Replit", "Programando no Replit", ""},
		{"zen", "Corrige bugs by joao · Pull Request #3 · joao/faro — Little Zen", "GitHub", "Revisando PR", "joao/faro"},
		{"zen", "Nova sessão - Claude — Little Zen", "Claude", "Conversando com o Claude", ""},
		{"zen", "joaovitormarquesdev (Joao Vitor Marques) — Little Zen", "GitHub", "Vendo perfil", "joaovitormarquesdev"},
	}
	for _, c := range reais {
		if a, ok := montar(rs, c.exe, c.titulo, ""); !ok || a.Name != c.nome || a.Details != c.det || a.State != c.estado {
			t.Errorf("%s | %q: veio %q|%q|%q (ok=%v), esperado %q|%q|%q", c.exe, c.titulo, a.Name, a.Details, a.State, ok, c.nome, c.det, c.estado)
		}
	}
	if a, _ := montar(rs, "zen", "Corrige bugs by joao · Pull Request #3 · joao/faro — Little Zen", ""); a.Link != "https://github.com/joao/faro/pull/3" {
		t.Errorf("link do PR: %q", a.Link)
	}
	// notícias e blogs que só citam o nome não são o site
	for _, tt := range []string{"ChatGPT: 10 dicas para usar melhor — Blog — Zen Browser", "Netflix Brasil anuncia nova série — G1 — Zen Browser"} {
		if a, ok := montar(rs, "zen", tt, ""); ok && (a.Name == "ChatGPT" || a.Name == "Netflix") {
			t.Errorf("%q casou errado com %q", tt, a.Name)
		}
	}
	// não pode confundir: título comum com X ou LinkedIn no meio, e navegador sem relação
	for _, tt := range []string{"Como usar o X do Excel - Google", "Receita de bolo", "LinkedIn Learning notes.txt"} {
		if a, ok := montar(rs, "chrome", tt, ""); ok && (a.Name == "X" || a.Name == "LinkedIn") {
			t.Errorf("%q casou errado com %q", tt, a.Name)
		}
	}
	// o título da reunião ou do filme nunca vai para o Discord
	a, _ := montar(rs, "chrome", "Filme Secreto | Prime Video", "")
	if strings.Contains(a.Details+a.State, "Secreto") {
		t.Errorf("título vazou: %+v", a)
	}
}
