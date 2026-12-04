package main

import (
	"path"
	"regexp"
	"strings"
)

// regra liga uma janela em foco ao status exibido.
// Textos aceitam {nome}, {projeto}, {linguagem} e {num}; uma linha cujo valor não foi achado some.
type regra struct {
	Exe      string `json:"exe"`           // programas em minúsculas, sem .exe, separados por vírgula ("" = qualquer)
	Titulo   string `json:"titulo"`        // trecho do título da janela (minúsculas; "" = qualquer)
	Regex    string `json:"regex"`         // alternativa a titulo: o título da janela precisa casar (sem diferenciar maiúsculas)
	Nome     string `json:"nome"`          // ex.: "VS Code"; aparece em "Jogando <nome>"
	Tipo     string `json:"tipo"`          // "jogando" (padrão), "assistindo", "ouvindo" ou "competindo": muda o "Jogando" do cartão
	Icone    string `json:"icone"`         // URL de PNG; o Discord é quem baixa
	IconeP   string `json:"icone_pequeno"` // URL de PNG do ícone pequeno (canto do ícone grande)
	TextoP   string `json:"texto_pequeno"` // texto do ícone pequeno
	Detalhes string `json:"detalhes"`      // 1ª linha (padrão: "Usando {nome}")
	Estado   string `json:"estado"`        // 2ª linha
	Projeto  string `json:"projeto"`       // regex com 1 grupo, aplicada ao título, que acha o projeto
	Arquivo  string `json:"arquivo"`       // regex com 1 grupo que acha o nome do arquivo; só a linguagem ({linguagem}) é usada, o nome não é enviado
	Numero   string `json:"numero"`        // regex com 1 grupo que acha o número (PR, issue) para {num}
	Botao    string `json:"botao"`         // texto do botão clicável (aparece no perfil para os outros)
	Link     string `json:"link"`          // URL do botão; aceita {projeto} e {num}; sem botão se faltar algum
	// "Mostrar o que estou vendo" (menu, desligado por padrão): regex com 1 grupo que acha o que está
	// sendo visto (streamer, série) e a 1ª linha usada no lugar de Detalhes quando a opção está ligada.
	Visto         string `json:"visto"`
	DetalhesVisto string `json:"detalhes_visto"` // aceita {visto}
	re, reT       *regexp.Regexp
	reN, reA, reV *regexp.Regexp
}

const (
	icon8       = "https://img.icons8.com/"
	icoClaude   = icon8 + "fluency/512/claude-ai.png"
	icoCode     = icon8 + "color/512/visual-studio-code-2019.png"
	icoObsidian = icon8 + "color/512/obsidian.png"
	icoGitHub   = icon8 + "fluency/512/github.png"
	icoTerminal = icon8 + "fluency/512/command-line.png"

	terminais   = "windowsterminal,cmd,powershell,pwsh,conhost,alacritty,wezterm-gui,mintty,warp"
	navegadores = "zen,firefox,chrome,msedge,brave,opera,vivaldi,arc,librewolf,waterfox"
	// "· dono/repo · GitHub" (ou "· dono/repo@abc1234 · GitHub" em commits): o fim dos títulos do GitHub.
	// Navegando dentro do site o GitHub tira o "· GitHub" e o título termina em "· dono/repo".
	repoFim = `· ([\w.-]+/[\w.-]+)(?:@[0-9a-f]+)?(?: · GitHub|$)`
	// Título do VS Code e derivados: "arquivo - projeto - App" ou "projeto - App".
	arqEditor = `^(?:● )?(.+?\.\w+) - `
	prjEditor = `(?:.* - )?(.+?) - %s\s*$`
)

// linguagens: extensão do arquivo -> nome da linguagem.
var linguagens = map[string]string{
	"go": "Go", "ts": "TypeScript", "tsx": "TypeScript (React)", "js": "JavaScript", "jsx": "JavaScript (React)",
	"mjs": "JavaScript", "py": "Python", "rs": "Rust", "java": "Java", "kt": "Kotlin", "cs": "C#", "c": "C",
	"h": "C", "cpp": "C++", "cc": "C++", "hpp": "C++", "rb": "Ruby", "php": "PHP", "swift": "Swift",
	"html": "HTML", "css": "CSS", "scss": "SCSS", "json": "JSON", "md": "Markdown", "mdx": "MDX",
	"yml": "YAML", "yaml": "YAML", "toml": "TOML", "sql": "SQL", "sh": "Shell", "ps1": "PowerShell",
	"lua": "Lua", "dart": "Dart", "vue": "Vue", "svelte": "Svelte", "prisma": "Prisma", "gd": "GDScript",
}

// iconeLinguagem: linguagem -> ícone pequeno que aparece no canto do ícone do editor.
var iconeLinguagem = map[string]string{
	"Go": "golang", "TypeScript": "typescript", "TypeScript (React)": "react-native", "JavaScript": "javascript",
	"JavaScript (React)": "react-native", "Python": "python", "Rust": "rust-programming-language", "Java": "java-coffee-cup-logo",
	"Kotlin": "kotlin", "C#": "c-sharp-logo", "C": "c-programming", "C++": "c-plus-plus-logo", "Ruby": "ruby-programming-language",
	"PHP": "php", "Swift": "swift", "HTML": "html-5", "CSS": "css3", "SCSS": "sass", "JSON": "json", "Markdown": "markdown",
	"SQL": "sql", "Shell": "bash", "Dart": "dart", "Vue": "vue-js", "Prisma": "prisma-orm",
}

func gh(regex, detalhes string, extra ...string) regra {
	caminho, botao := "", "Ver repositório"
	if len(extra) > 0 {
		caminho = extra[0]
	}
	if len(extra) > 1 {
		botao = extra[1]
	}
	return regra{Regex: regex, Nome: "GitHub", Icone: icoGitHub, Detalhes: detalhes, Estado: "{projeto}", Projeto: repoFim,
		Numero: `#(\d+) ·`, Botao: botao, Link: "https://github.com/{projeto}" + caminho}
}

func ghLink(r regra) regra {
	r.Botao, r.Link = "Ver repositório", "https://github.com/{projeto}"
	return r
}

// editor: VS Code e derivados.
func editor(exe, nome, sufixo, icone string) regra {
	return regra{Exe: exe, Nome: nome, Icone: icone, Detalhes: "Escrevendo {linguagem}", Estado: "no projeto {projeto}",
		Arquivo: arqEditor, Projeto: strings.Replace(prjEditor, "%s", sufixo, 1)}
}

// ide: IDEs da JetBrains. Título: "projeto – arquivo".
func ide(exe, nome, icone string) regra {
	return regra{Exe: exe, Nome: nome, Icone: icone, Detalhes: "Programando no {nome}", Estado: "no projeto {projeto}",
		Projeto: `^(.+?) [–-] `}
}

// cmdTerm: comando rodando num terminal (o comando aparece no título da janela).
func cmdTerm(regex, detalhes, icone string) regra {
	r := regra{Exe: terminais, Regex: `(?:^|[\s>:-])(?:` + regex + `)(?:\s|$)`, Nome: "Terminal", Icone: icoTerminal, Detalhes: detalhes}
	if icone != "" {
		r.IconeP, r.TextoP = icon8+"color/512/"+icone+".png", detalhes
	}
	return r
}

func web(titulo, nome, icone, detalhes string) regra {
	return regra{Exe: navegadores, Titulo: titulo, Nome: nome, Icone: icone, Detalhes: detalhes}
}

// Ordem importa: a primeira que casar vence.
var padrao = []regra{
	{Exe: terminais + ",code,cursor", Titulo: "claude", Nome: "Claude Code", Icone: icoClaude, Detalhes: "Programando com o Claude Code"},
	{Exe: "claude", Nome: "Claude", Icone: icoClaude, Detalhes: "Conversando com o Claude"}, // app desktop
	{Exe: navegadores, Regex: `(?:^|[-–—] )Claude(?: [-–—]|$)`, Nome: "Claude", Icone: icoClaude, Detalhes: "Conversando com o Claude"},
	{Exe: "chatgpt", Nome: "ChatGPT", Icone: icon8 + "color/512/chatgpt.png", Detalhes: "Conversando com o ChatGPT"},
	{Exe: navegadores, Regex: `(?:^|[-–—|] )ChatGPT(?:$| [-–—|])|^ChatGPT: Chat,`, Nome: "ChatGPT", Icone: icon8 + "color/512/chatgpt.png", Detalhes: "Conversando com o ChatGPT"},
	{Exe: navegadores, Regex: `(?:^|[-–—] )(?:Google )?Gemini(?: [-–—]|$)|^Conversa com o Gemini`, Nome: "Gemini", Icone: icon8 + "fluency/512/gemini-ai.png", Detalhes: "Conversando com o Gemini"},
	{Exe: navegadores, Regex: `(?:^|[-–—] )Perplexity(?: [-–—]|$)`, Nome: "Perplexity", Icone: "https://github.com/perplexityai.png", Detalhes: "Pesquisando no Perplexity"},
	{Exe: navegadores, Regex: `(?:^|[-–—] )DeepSeek(?: [-–—]|$)`, Nome: "DeepSeek", Icone: icon8 + "color/512/deepseek.png", Detalhes: "Conversando com o DeepSeek"},
	editor("code", "VS Code", "Visual Studio Code", icoCode),
	editor("cursor", "Cursor", "Cursor", icon8+"color/512/cursor.png"),
	editor("windsurf", "Windsurf", "Windsurf", "https://github.com/codeium.png"),
	ide("zed", "Zed", "https://github.com/zed-industries.png"),
	ide("devenv", "Visual Studio", icon8+"color/512/visual-studio.png"),
	ide("idea64", "IntelliJ IDEA", icon8+"color/512/intellij-idea.png"),
	ide("pycharm64", "PyCharm", icon8+"color/512/pycharm.png"),
	ide("webstorm64", "WebStorm", icon8+"color/512/webstorm.png"),
	ide("studio64", "Android Studio", icon8+"color/512/android-studio.png"),
	ide("phpstorm64", "PhpStorm", icon8+"color/512/jetbrains.png"),
	{Exe: "eclipse", Nome: "Eclipse", Icone: icon8 + "color/512/eclipse.png", Detalhes: "Programando no {nome}"},
	{Exe: navegadores, Regex: `[-–—] Colab$|Google Colab`, Nome: "Google Colab", Icone: icon8 + "color/512/google-colab.png", Detalhes: "Rodando notebooks no Colab"},
	{Exe: navegadores, Regex: `(?:^|[-–—|] )Replit(?: [-–—|]|$)`, Nome: "Replit", Icone: icon8 + "color/512/replit.png", Detalhes: "Programando no Replit"},
	web("codepen", "CodePen", icon8+"color/512/codepen.png", "Testando código no CodePen"),
	{Exe: "photoshop", Nome: "Photoshop", Icone: icon8 + "color/512/adobe-photoshop.png", Detalhes: "Editando imagens no {nome}"},
	{Exe: "adobe premiere pro", Nome: "Premiere Pro", Icone: icon8 + "color/512/adobe-premiere-pro.png", Detalhes: "Editando vídeo no {nome}"},
	{Exe: "afterfx", Nome: "After Effects", Icone: icon8 + "color/512/adobe-after-effects.png", Detalhes: "Criando animações no {nome}"},
	{Exe: "resolve", Nome: "DaVinci Resolve", Icone: icon8 + "color/512/davinci-resolve.png", Detalhes: "Editando vídeo no {nome}"},
	{Exe: "blender", Nome: "Blender", Icone: icon8 + "color/512/blender.png", Detalhes: "Criando em 3D no {nome}"},
	{Exe: "obs64,obs32,obs", Nome: "OBS Studio", Icone: icon8 + "color/512/obs-studio.png", Detalhes: "Gravando ou transmitindo no {nome}"},
	{Exe: "slack", Nome: "Slack", Icone: icon8 + "color/512/slack-new.png", Detalhes: "Conversando no {nome}"},
	{Exe: "ms-teams,teams,msteams", Nome: "Teams", Icone: icon8 + "color/512/microsoft-teams.png", Detalhes: "Trabalhando no {nome}"},
	{Exe: "zoom", Nome: "Zoom", Tipo: "ouvindo", Icone: icon8 + "color/512/zoom.png", Detalhes: "Em reunião no {nome}"},
	{Exe: navegadores, Regex: `^Meet [-–—] |Google Meet`, Nome: "Google Meet", Tipo: "ouvindo", Icone: icon8 + "color/512/google-meet.png", Detalhes: "Em reunião no Google Meet"},
	{Exe: "sublime_text", Nome: "Sublime Text", Icone: icon8 + "color/512/sublime-text.png", Detalhes: "Editando código no {nome}"},
	{Exe: "notepad++", Nome: "Notepad++", Icone: icon8 + "color/512/notepad-plus-plus.png", Detalhes: "Editando texto no {nome}"},
	{Exe: "obsidian", Nome: "Obsidian", Icone: icoObsidian, Detalhes: "Organizando notas"},
	// GitHub, pelo título da aba. Mais específicas primeiro.
	gh(`· Pull Request #\d+ ·`, "Revisando PR", "/pull/{num}", "Ver PR"),
	gh(`^Open a pull request`, "Abrindo PR"),
	gh(`^Comparing `, "Comparando branches"),
	gh(`· Issue #\d+ ·`, "Vendo issue", "/issues/{num}", "Ver issue"),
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
	ghLink(regra{Regex: `^GitHub - `, Nome: "GitHub", Icone: icoGitHub, Detalhes: "Vendo repositório", Estado: "{projeto}", Projeto: `GitHub - ([\w.-]+/[\w.-]+)`}),
	// Home de um repositório: o título da aba é "dono/repo: descrição" (sem "GitHub" nele). Só em navegadores.
	ghLink(regra{Exe: navegadores, Regex: `^[\w.-]+/[\w.-]+(?::| —|$)`, Nome: "GitHub", Icone: icoGitHub, Detalhes: "Vendo repositório", Estado: "{projeto}", Projeto: `^([\w.-]+/[\w.-]+)`}),
	// Perfil: "usuario (Nome) · GitHub". Ao navegar dentro do GitHub o navegador mostra só "usuario (Nome)", sem "· GitHub":
	// em navegadores aceita-se também isso, desde que o Nome comece com maiúscula (evita "Mercury (planet)").
	{Regex: `^[\w-]+ \(.+\) · GitHub`, Nome: "GitHub", Icone: icoGitHub, Detalhes: "Vendo perfil", Estado: "{projeto}", Projeto: `^([\w-]+) \(`, Botao: "Ver perfil", Link: "https://github.com/{projeto}"},
	{Exe: navegadores, Regex: `^[\w-]+ \((?-i:[A-Z])[^()]*\)(?: [—–-] [^—–-]+)?$`, Nome: "GitHub", Icone: icoGitHub, Detalhes: "Vendo perfil", Estado: "{projeto}", Projeto: `^([\w-]+) \(`, Botao: "Ver perfil", Link: "https://github.com/{projeto}"},
	{Exe: "githubdesktop", Nome: "GitHub", Icone: icoGitHub, Detalhes: "Gerenciando commits no GitHub Desktop"},
	ghLink(regra{Titulo: "github", Nome: "GitHub", Icone: icoGitHub, Detalhes: "No GitHub", Estado: "{projeto}", Projeto: `([\w.-]+/[\w.-]+)`}),
	{Exe: "docker desktop", Nome: "Docker", Icone: icon8 + "color/512/docker.png", Detalhes: "Cuidando de containers"},
	{Exe: "postman", Nome: "Postman", Icone: "https://github.com/postmanlabs.png", Detalhes: "Testando APIs"},
	{Exe: "dbeaver", Nome: "DBeaver", Icone: "https://github.com/dbeaver.png", Detalhes: "Mexendo no banco de dados"},
	{Exe: "unity", Nome: "Unity", Icone: icon8 + "color/512/unity.png", Detalhes: "Fazendo um jogo no {nome}"},
	{Exe: "godot", Nome: "Godot", Icone: icon8 + "color/512/godot.png", Detalhes: "Fazendo um jogo no {nome}"},
	{Exe: "figma," + navegadores, Titulo: "figma", Nome: "Figma", Icone: icon8 + "color/512/figma.png", Detalhes: "Desenhando interfaces no {nome}"},
	{Exe: "notion", Nome: "Notion", Icone: icon8 + "color/512/notion.png", Detalhes: "Organizando no {nome}"},
	web("vercel", "Vercel", icon8+"color/512/vercel.png", "Cuidando de deploys na Vercel"),
	web("supabase", "Supabase", icon8+"color/512/supabase.png", "Mexendo no Supabase"),
	web("gitlab", "GitLab", icon8+"color/512/gitlab.png", "No GitLab"),
	web("jira", "Jira", icon8+"color/512/jira.png", "Cuidando de tarefas no Jira"),
	{Exe: "spotify", Nome: "Spotify", Tipo: "ouvindo", Icone: icon8 + "color/512/spotify.png", Detalhes: "Ouvindo música"},
	{Exe: navegadores, Regex: `(?:^|^\(\d+\) |[-–—] )YouTube(?: [-–—]|$)`, Nome: "YouTube", Tipo: "assistindo", Icone: icon8 + "color/512/youtube-play.png", Detalhes: "Vendo vídeos"},
	// Canal: "Gaules - Twitch". Só nome sem espaço (nome de usuário). Categorias de uma palavra têm o mesmo
	// formato ("Minecraft - Twitch", "Esports - Twitch"), por isso o texto é neutro: serve para os dois casos.
	{Exe: navegadores, Titulo: "twitch", Nome: "Twitch", Tipo: "assistindo", Icone: icon8 + "color/512/twitch.png", Detalhes: "Vendo lives",
		Visto: `^(?:\(\d+\) )?(\w{3,25}) - Twitch$`, DetalhesVisto: "Na Twitch: {visto}"},
	{Exe: navegadores, Regex: `(?:^|[-–—|] )Netflix(?: Brasil)?(?:$| [-–—|])`, Nome: "Netflix", Tipo: "assistindo", Icone: icon8 + "color/512/netflix.png", Detalhes: "Vendo algo na Netflix"},
	{Exe: navegadores, Regex: `Prime Video`, Nome: "Prime Video", Tipo: "assistindo", Icone: icon8 + "color/512/amazon-prime-video.png", Detalhes: "Vendo algo no Prime Video"},
	{Exe: navegadores, Regex: `^Disney\+|[|-] Disney\+`, Nome: "Disney+", Tipo: "assistindo", Icone: icon8 + "fluency/512/disney-plus.png", Detalhes: "Vendo algo no Disney+"},
	// Série: "JUJUTSU KAISEN em português brasileiro - Crunchyroll". O idioma é obrigatório: as páginas de lista
	// ("Lista de Animes e Filmes - Crunchyroll") não o têm.
	{Exe: navegadores, Regex: `[-–—] Crunchyroll|^Crunchyroll`, Nome: "Crunchyroll", Tipo: "assistindo", Icone: icon8 + "color/512/crunchyroll.png", Detalhes: "Vendo animes na Crunchyroll",
		Visto: `^(.+?) (?:em português brasileiro|in English) - Crunchyroll$`, DetalhesVisto: "Vendo {visto}"},
	{Exe: navegadores, Regex: `/ X$|^(?:\(\d+\) )?X$`, Nome: "X", Tipo: "assistindo", Icone: icon8 + "color/512/twitterx.png", Detalhes: "Vendo o X"},
	{Exe: navegadores, Regex: `[|] LinkedIn$|^(?:\(\d+\) )?LinkedIn$`, Nome: "LinkedIn", Icone: icon8 + "color/512/linkedin.png", Detalhes: "No LinkedIn"},
	{Exe: navegadores, Regex: `- Stack Overflow|^Stack Overflow`, Nome: "Stack Overflow", Icone: icon8 + "color/512/stackoverflow.png", Detalhes: "Procurando respostas no Stack Overflow"},
	{Exe: navegadores, Regex: `[|] MDN|MDN Web Docs`, Nome: "MDN", Icone: "https://github.com/mdn.png", Detalhes: "Lendo a documentação do MDN"},
	{Exe: "warp", Nome: "Warp", Icone: "https://github.com/warpdotdev.png", Detalhes: "Rodando comandos no {nome}"},
	{Exe: "openbot", Nome: "OpenBot", Icone: "https://raw.githubusercontent.com/joaovitormarquesdev/discord-tracker/main/docs/icones/openbot.png", Detalhes: "Trabalhando com agentes de IA"}, // hospedado no próprio repositório
	// Comandos no terminal: só aparecem se o título da janela trouxer o comando (CMD traz; PowerShell/Windows Terminal dependem do shell).
	cmdTerm(`go test`, "Rodando testes em Go", "golang"),
	cmdTerm(`npm (run )?test|yarn test|pnpm (run )?test|vitest|jest`, "Rodando testes (npm)", "nodejs"),
	cmdTerm(`pytest|python -m (unittest|pytest)`, "Rodando testes em Python", "python"),
	cmdTerm(`cargo test`, "Rodando testes em Rust", "rust-programming-language"),
	cmdTerm(`go build|npm run build|yarn build|pnpm (run )?build|cargo build`, "Compilando o projeto", ""),
	cmdTerm(`npm (run dev|start)|yarn dev|pnpm (run )?dev|vite|next dev`, "Rodando o servidor de desenvolvimento", "nodejs"),
	{Exe: "cmd", Nome: "CMD", Icone: icoTerminal, Detalhes: "Rodando comandos no {nome}"},
	{Exe: "powershell,pwsh", Nome: "PowerShell", Icone: icon8 + "color/512/powershell.png", Detalhes: "Rodando comandos no {nome}"},
	{Exe: "mintty", Nome: "Git Bash", Icone: icoTerminal, Detalhes: "Rodando comandos no {nome}"},
	{Exe: "windowsterminal,conhost,alacritty,wezterm-gui", Nome: "Terminal", Icone: icoTerminal, Detalhes: "Rodando comandos no terminal"},
}

// preparar compila as regex; regra inválida é descartada.
func (r *regra) preparar() bool {
	var err error
	if r.Regex != "" {
		if r.reT, err = regexp.Compile("(?i)" + r.Regex); err != nil {
			return false
		}
	}
	for _, c := range []struct {
		src string
		dst **regexp.Regexp
	}{{r.Projeto, &r.re}, {r.Numero, &r.reN}, {r.Arquivo, &r.reA}, {r.Visto, &r.reV}} {
		if c.src == "" {
			continue
		}
		if *c.dst, err = regexp.Compile(c.src); err != nil || (*c.dst).NumSubexp() < 1 {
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

func achar(re *regexp.Regexp, titulo string) string {
	if re != nil {
		if m := re.FindStringSubmatch(titulo); m != nil {
			return strings.TrimSpace(m[1])
		}
	}
	return ""
}

// expandir troca {chave} pelos valores; se algum valor usado estiver vazio, devolve "".
func expandir(tpl, nome string, v map[string]string) string {
	if strings.Contains(tpl, "{nome}") {
		tpl = strings.ReplaceAll(tpl, "{nome}", nome)
	}
	for k, val := range v {
		if strings.Contains(tpl, "{"+k+"}") {
			if val == "" {
				return ""
			}
			tpl = strings.ReplaceAll(tpl, "{"+k+"}", val)
		}
	}
	return tpl
}

// montar escolhe a regra da janela e devolve a atividade; ok=false se nenhuma casar.
// Com apenas != "", só consideram-se regras com esse Nome.
// O nome que o navegador põe no fim do título ("... - Google Chrome", "... — Zen Browser").
//   - Família Firefox: " — " e o Zen pode mostrar o nome do espaço ("— Little Zen"): sai o último trecho com " — ".
//   - Chrome, Brave, Opera, Vivaldi, Arc: " - " e o nome fixo do navegador.
//   - Edge: "... - Perfil 1 — Microsoft Edge" (versões antigas: " - Microsoft Edge"), às vezes com
//     " e mais N páginas" antes. Não dá para saber se o trecho antes do nome é o perfil ou parte da página,
//     então o Edge gera duas versões do título: sem o nome do navegador e também sem o perfil.
var (
	sufixoFirefox  = regexp.MustCompile(` — [^—]+$`)
	sufixoChromium = regexp.MustCompile(`(?i) - (?:google chrome|brave|opera|vivaldi|arc)$`)
	sufixoEdge     = regexp.MustCompile(`(?i) [-—] microsoft\x{200b}? edge$`)
	maisPaginas    = regexp.MustCompile(`(?i) (?:e mais \d+ páginas?|and \d+ more pages?)$`)
	perfilEdge     = regexp.MustCompile(` - [^-—]+$`)
)

// semNavegador devolve o título sem o nome do navegador, para as regras poderem usar o fim do título ($).
// Pode devolver mais de uma versão (Edge); vale a primeira que casar com alguma regra.
func semNavegador(exeL, titulo string) []string {
	switch exeL {
	case "zen", "firefox", "librewolf", "waterfox":
		return []string{sufixoFirefox.ReplaceAllString(titulo, "")}
	case "chrome", "brave", "opera", "vivaldi", "arc":
		return []string{sufixoChromium.ReplaceAllString(titulo, "")}
	case "msedge":
		if !sufixoEdge.MatchString(titulo) {
			return []string{titulo}
		}
		t := sufixoEdge.ReplaceAllString(titulo, "")
		semPerfil := maisPaginas.ReplaceAllString(perfilEdge.ReplaceAllString(t, ""), "")
		return []string{maisPaginas.ReplaceAllString(t, ""), semPerfil}
	}
	return []string{titulo}
}

func montar(regras []regra, exe, titulo, apenas string) (activity, bool) {
	var achou activity
	ok := false
	for _, t := range semNavegador(strings.ToLower(exe), titulo) {
		a, casou := montarUm(regras, exe, t, apenas)
		switch {
		case !casou:
		case !ok:
			achou, ok = a, true
		case a.Name == achou.Name && achou.DetalhesVisto == "": // Edge: a versão sem o perfil pode trazer o que está sendo visto
			achou.DetalhesVisto = a.DetalhesVisto
		}
		if ok && achou.DetalhesVisto != "" {
			break
		}
	}
	return achou, ok
}

func montarUm(regras []regra, exe, titulo, apenas string) (a activity, ok bool) {
	exeL, tituloL := strings.ToLower(exe), strings.ToLower(titulo)
	for i := range regras {
		r := &regras[i]
		if (apenas != "" && r.Nome != apenas) || !r.casa(exeL, tituloL, titulo) {
			continue
		}
		v := map[string]string{
			"projeto": achar(r.re, titulo),
			"num":     achar(r.reN, titulo),
		}
		if arq := achar(r.reA, titulo); arq != "" {
			v["linguagem"] = linguagens[strings.ToLower(strings.TrimPrefix(path.Ext(arq), "."))]
		} else {
			v["linguagem"] = ""
		}
		det := r.Detalhes
		if det == "" {
			det = "Usando {nome}"
		}
		a = activity{
			Name:       r.Nome,
			Details:    expandir(det, r.Nome, v),
			State:      expandir(r.Estado, r.Nome, v),
			LargeImage: r.Icone,
			LargeText:  r.Nome,
			Tipo:       tipoDe(r.Tipo),
		}
		if a.Details == "" {
			a.Details = "Usando " + r.Nome
		}
		if visto := achar(r.reV, titulo); visto != "" && r.DetalhesVisto != "" {
			a.DetalhesVisto = expandir(r.DetalhesVisto, r.Nome, map[string]string{"visto": visto})
		}
		if r.IconeP != "" {
			a.SmallImage, a.SmallText = r.IconeP, r.TextoP
		} else if ic := iconeLinguagem[v["linguagem"]]; ic != "" { // ícone da linguagem no canto
			a.SmallImage, a.SmallText = icon8+"color/512/"+ic+".png", v["linguagem"]
		}
		if r.Link != "" && r.Botao != "" {
			if link := expandir(r.Link, r.Nome, v); link != "" {
				a.Botao, a.Link = r.Botao, link
			}
		}
		return a, true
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

// tipoDe converte o nome do tipo de atividade no número do Discord (0 = jogando).
func tipoDe(s string) int {
	switch strings.ToLower(s) {
	case "ouvindo":
		return 2
	case "assistindo":
		return 3
	case "competindo":
		return 5
	}
	return 0
}
