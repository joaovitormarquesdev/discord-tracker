<p align="center"><img src="docs/social-preview.png" alt="Discord Tracker: compartilhe suas atividades no Discord" width="100%"></p>
<p align="center"><img src="docs/logo.svg" width="72" alt="Discord Tracker"></p>
<h1 align="center">Discord Tracker</h1>
<p align="center"><b>Compartilhe suas atividades no Discord, automaticamente.</b><br>
Um programa pequeno, na bandeja do Windows, que atualiza seu status quando você troca de ferramenta.</p>
<p align="center"><a href="#início-rápido">Início rápido</a> · <a href="#o-que-aparece">O que aparece</a> · <a href="#configuração">Configuração</a> · <a href="#desempenho">Desempenho</a> · <a href="#privacidade">Privacidade</a></p>
<p align="center">
<a href="https://github.com/joaovitormarquesdev/discord-tracker/releases/latest"><img alt="Baixar" src="https://img.shields.io/github/v/release/joaovitormarquesdev/discord-tracker?label=baixar&color=5865F2"></a>
<img alt="Go" src="https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white">
<img alt="Windows" src="https://img.shields.io/badge/Windows-0078D6?logo=windows&logoColor=white">
<img alt="Licença MIT" src="https://img.shields.io/badge/licen%C3%A7a-MIT-5865F2">
</p>

<p align="center"><img src="docs/screenshots/perfil.png" width="420" alt="Cartão de atividade no perfil do Discord"><br><sub>Como aparece no perfil: VS Code com o ícone da linguagem no canto (aqui, TypeScript), projeto e tempo.</sub></p>

Em vez de configurar o status à mão, o Discord Tracker olha a janela em foco e compartilha, por exemplo, **"Escrevendo TypeScript · no projeto meu-projeto"** ou **"Revisando PR · dono/repositório"**, com ícone e tempo. Um executável de ~4 MB, ~28 MB de memória, sem telemetria, falando só com o Discord aberto no seu PC (e com o GitHub, para ver se há versão nova). **Você decide o que compartilhar**: esconda os apps que quiser, pause quando preferir ou use um status manual.

## Início rápido
Você precisa de: Windows 10/11 e o Discord desktop aberto.

1. **Baixe** o `discord-tracker.exe` na [página de releases](https://github.com/joaovitormarquesdev/discord-tracker/releases/latest) e coloque numa pasta sua (por exemplo `C:\Users\você\discord-tracker`).
2. **Rode** o `discord-tracker.exe`. Na primeira vez ele mostra um guia e abre o [Discord Developer Portal](https://discord.com/developers/applications) no navegador.
3. **Crie o seu aplicativo**: *New Application* → dê o nome que quiser (o programa troca o "Jogando ..." para a ferramenta em uso) → na página *General Information*, copie o **Application ID**.
4. **Cole o ID**: clique com o botão direito no ícone do Discord Tracker na bandeja do Windows (perto do relógio) → **Colar Application ID**. Ele confere o número, salva e conecta, sem editar arquivo nenhum. Se precisar abrir o portal de novo, o mesmo menu tem **Abrir o Discord Developer Portal**.
5. Pronto. Ainda no menu da bandeja, marque **Iniciar com o Windows** para ele abrir sozinho.
6. *(Opcional)* Desative apps que você não quer mostrar: bandeja → **Esconder apps**, ou `"desativados": ["YouTube", "Netflix"]` na configuração.

> **Aviso do Windows:** o `.exe` não é assinado digitalmente, então o SmartScreen pode mostrar "O Windows protegeu o computador". Clique em *Mais informações* → *Executar assim mesmo*. O código é aberto e o programa fala só com o Discord no seu PC e com o GitHub (atualizações); para ter certeza, compare o SHA-256 da release (`certutil -hashfile discord-tracker.exe SHA256`) ou compile você mesmo.

**Compilar do código** (requer [Go](https://go.dev/dl/) 1.27+):
```powershell
go build -ldflags "-s -w -H=windowsgui" -o discord-tracker.exe ./cmd/discord-tracker
```

### Menu da bandeja
Status atual · **Colar Application ID** · **Abrir o Discord Developer Portal** · **Mostrar** (fixar um dos apps abertos agora, ou Automático = janela em foco) · **Esconder apps** (nada deles é enviado) · **Perfil** (só os apps de um perfil da config) · **Status manual** (um texto fixo, como "Estudando" ou "Em reunião", no lugar do automático; também aceita o texto copiado) · **Mostrar o que estou vendo** (desligado por padrão: o streamer da Twitch ou o anime da Crunchyroll no lugar do texto genérico) · **Hoje** (tempo de hoje por app) · Pausar/Retomar · Iniciar com o Windows · **Adicionar app em foco...** · Abrir configuração · **Procurar atualização** · Sair.

**Adicionar app em foco...**: clique, troque para o programa que quer mostrar e espere 5 s; o Discord Tracker pega essa janela e cria a regra ("Usando *nome*") na configuração, sem editar JSON. O app novo aparece nos menus na próxima vez que o programa abrir. As escolhas ficam salvas em `%APPDATA%\discord-tracker\estado.json`.

Quando você volta a um app, o tempo dele continua de onde parou (zera após 30 min fora), e o status só troca depois de 10 s com o novo app em foco.


### Status manual
Em vez do app em foco, a bandeja pode mostrar um texto fixo. Cada um dos prontos tem o seu ícone, e quem abrir seu perfil vê um botão **Conhecer o Discord Tracker** que leva a este repositório (some com `"sem_botoes": true`):

<table align="center"><tr>
<td align="center"><img src="docs/icones/manual-estudando.png" width="120" alt="Estudando"><br><sub><b>Estudando</b></sub></td>
<td align="center"><img src="docs/icones/manual-reuniao.png" width="120" alt="Em reunião"><br><sub><b>Em reunião</b></sub></td>
<td align="center"><img src="docs/icones/manual-focado.png" width="120" alt="Focado"><br><sub><b>Focado</b></sub></td>
<td align="center"><img src="docs/icones/manual-pausa.png" width="120" alt="Fazendo uma pausa"><br><sub><b>Fazendo uma pausa</b></sub></td>
</tr></table>

O verbo do cartão acompanha o status: **Estudando** aparece como "Assistindo", **Em reunião** como "Ouvindo" e **Focado** como "Competindo" (o Discord só oferece Jogando, Ouvindo, Assistindo e Competindo). Escolher um status na bandeja atualiza o Discord na hora.

Textos seus (menu **Usar o texto copiado** ou `status_manual` na config) usam o logo do projeto.

## O que aparece
| Ferramenta | Status (exemplos) | Como é reconhecida |
|---|---|---|
| VS Code, Cursor, Windsurf | Escrevendo Go · no projeto *x*, com o ícone da linguagem no canto (vem da extensão; o nome do arquivo não é enviado) | programa; projeto e arquivo vêm do título |
| IntelliJ, PyCharm, WebStorm, Android Studio, Visual Studio, Zed | Programando no *IDE* · no projeto *x* | programa |
| Sublime Text, Notepad++ | Editando código | programa |
| Claude Code, Claude, ChatGPT | Programando com o Claude Code, Conversando com o Claude | título do terminal contém "claude"; app ou aba do navegador |
| GitHub | Revisando PR, Vendo commit, Vendo repositório, Lendo código, Vendo perfil... com `dono/repo` e botão com link | título da aba do navegador, ou GitHub Desktop |
| Terminal | Rodando testes em Go, Rodando testes (npm), Compilando | CMD traz o comando no título; PowerShell/Windows Terminal só se o shell mudar o título |
| Docker, Postman, DBeaver, Unity, Godot | Cuidando de containers, Testando APIs, Fazendo um jogo... | programa |
| Figma, Notion, Vercel, Supabase, GitLab, Jira, Stack Overflow, MDN | Desenhando interfaces, Cuidando de deploys, Procurando respostas... | programa ou título da aba |
| YouTube, Twitch, Netflix, Spotify | **Assistindo** YouTube · Vendo vídeos (o título do vídeo/música nunca é enviado) | título da aba ou programa |
| Obsidian, OpenBot | Organizando notas, Trabalhando com agentes de IA | programa |
| Photoshop, Premiere Pro, After Effects, DaVinci Resolve, Blender, OBS Studio | Editando imagens, Editando vídeo, Criando em 3D, Gravando ou transmitindo... | programa |
| Slack, Teams, Zoom, Google Meet | Conversando no Slack, Em reunião no Zoom... (o nome da reunião nunca é enviado) | programa; Meet pela aba do navegador |
| Prime Video, Disney+, Crunchyroll | **Assistindo**: Vendo algo no Prime Video... (o título do filme nunca é enviado) | título da aba |
| X, LinkedIn | Vendo o X, No LinkedIn | título da aba |
| Gemini, Perplexity, DeepSeek | Conversando com o Gemini, Pesquisando no Perplexity... | título da aba |
| Eclipse, PhpStorm, Google Colab, Replit, CodePen | Programando no Eclipse, Rodando notebooks no Colab... | programa ou título da aba |
| CMD, PowerShell, Git Bash, Warp, Windows Terminal | Rodando comandos no *terminal* | programa |

O cartão pode dizer **Jogando**, **Assistindo**, **Ouvindo** ou **Competindo** (campo `tipo` da regra). Nos apps: vídeo e redes (YouTube, Netflix, Prime Video, Disney+, Crunchyroll, Twitch, X) = Assistindo; Spotify, Zoom e Google Meet = Ouvindo; o resto = Jogando; o texto livre do Discord não dá para mudar. No GitHub também aparece um **botão clicável** no perfil (para outras pessoas; o Discord não mostra o botão no seu próprio perfil): Ver PR, Ver issue, Ver repositório ou Ver perfil.

Funciona com a **aba ativa** do navegador (o título da janela traz o título da aba). Só o nome do repositório vai para o Discord, nunca o título da página.

## Configuração
Arquivo `%APPDATA%\discord-tracker\config.json` (criado na primeira execução; recarregado ao salvar):
```json
{
  "client_id": "SEU_APPLICATION_ID",
  "desativados": ["Netflix"],
  "regras": [
    { "exe": "figma", "nome": "Figma", "detalhes": "Desenhando no {nome}", "icone": "https://exemplo.com/figma.png" }
  ]
}
```
Opções gerais:
- `"desativados"`: nomes de apps que nunca aparecem (os mesmos nomes da tabela acima).
- `"exibir_na_lista"`: `"detalhes"` (padrão), `"estado"` ou `"nome"`, o que aparece na lista de membros.
- `"sem_botoes": true` desliga o botão com link.
- `"sem_atualizar": true` desliga a busca automática por versão nova (o menu **Procurar atualização** continua funcionando).
- `"pausa": {"das": "23:00", "ate": "07:00"}` desliga o status nesse horário.
- `"status_manual": ["Revisando PRs"]` acrescenta textos à lista do menu **Status manual**.
- `"perfis": {"Trabalho": ["VS Code", "GitHub"]}` cria perfis para o menu.

Suas regras valem antes das padrão. Campos de uma regra: `exe` (programas, minúsculas, sem `.exe`, separados por vírgula), `titulo` (trecho do título), `regex` (o título precisa casar), `nome`, `tipo`, `icone` e `icone_pequeno` (URLs de PNG), `detalhes` e `estado` (aceitam `{nome}`, `{projeto}`, `{linguagem}` e `{num}`), `projeto`, `arquivo` e `numero` (regex com 1 grupo aplicadas ao título), `botao` e `link` (botão clicável). Para ver o que seria enviado agora: `.\discord-tracker.exe --teste`; a versão: `--versao`.

## Desempenho
Para quem tem curiosidade. Medido na v0.1.1, num Ryzen 5 PRO 5675U (12 núcleos lógicos) com Windows 11, conectado ao Discord, com o programa aberto por ~10 minutos de uso normal:

| O quê | Resultado |
|---|---|
| Tamanho do `.exe` | ~4 MB |
| RAM em uso | **~28 MB** (reserva ~52 MB do Windows; ficou estável, sem crescer, nas amostras) |
| CPU parado, no dia a dia | **~0,01% do PC** (cerca de 0,1% de um núcleo) |
| CPU no total, incluindo a abertura | 1,6 s de CPU em 10 min |
| Decidir o status de uma janela | ~23 µs (`go test -bench`), feito a cada 5 s |
| Decidir quando enviar ao Discord | ~0,3 µs |
| Disco e rede | dois JSONs pequenos; só fala com o Discord aberto no PC |

O programa acorda a cada 5 s, olha a janela em foco e só fala com o Discord quando o status muda (no máximo 1 vez a cada 15 s). Os números variam com o PC e com quantas regras suas você adicionar; para medir no seu: `.\scripts\medir.ps1` (RAM e CPU do programa aberto) e `go test -run xxx -bench . ./...` (custo das regras).

## Privacidade
- Só as ferramentas das regras são enviadas. Navegador (fora dos sites da tabela), jogos e o resto são ignorados; depois de 30 s fora da lista, o status some.
- Nunca vão para o Discord: nome de arquivo, título de vídeo ou música, título completo de aba. Exceção, só se você ligar **Mostrar o que estou vendo** no menu: o nome do streamer (Twitch) e do anime (Crunchyroll).
- **Nomes de projeto e repositório vão para o Discord:** no VS Code (e parecidos) aparece o nome da pasta do projeto, e no GitHub o `dono/repositório` aparece no texto do status e no link do botão. Em projeto ou repositório privado, isso expõe o nome dele. `"sem_botoes": true` tira só o botão; para não mostrar nada, coloque o app em **Esconder apps** (ou em `"desativados"`, ex.: `["GitHub"]`).
- Sem conta, sem token de usuário, sem telemetria. Os ícones são links que o próprio Discord carrega.
- **Atualização:** ao abrir e a cada 6 h, o programa pergunta ao GitHub qual é a última versão (só isso; nada seu é enviado). Se houver uma nova, ele pergunta antes de baixar, confere o SHA-256 publicado na release e abre de novo sozinho. O SHA-256 vem da mesma release (não é uma assinatura): ele protege contra download corrompido ou trocado no caminho, não contra alguém com acesso ao repositório. Desligue com `"sem_atualizar": true`.

## Desenvolvimento
```powershell
go vet ./...
go test -cover ./...
# opcional: confere na internet se todo ícone existe, e roda o fuzz por 30 s
DT_TEST_REDE=1 go test -run TestIconesExistem ./...
go test -run xxx -fuzz FuzzMontar -fuzztime 30s ./...
```
### Estrutura do repositório
```
cmd/discord-tracker/   o programa (pacote main): código e testes
  motor.go             decide quando enviar ao Discord (lógica pura)
  ipc.go               conversa com o Discord
  regras.go            apps, ícones e tipos do cartão
  config.go estado.go  config.json e escolhas do menu
  tray_windows.go      bandeja e menus (Windows)
docs/                  logo, capa, ícones e prints (os links dos ícones apontam para cá: não mover)
scripts/               medir.ps1 (RAM e CPU)
.github/               CI e formulários de issue
```
A lógica de decisão (`cmd/discord-tracker/motor.go`), o cliente do Discord (`ipc.go`, testado com um Discord de mentira), as regras e a config têm testes; o GitHub Actions roda tudo a cada push. Só roda uma cópia do programa por vez.

## Licença
[MIT](LICENSE)
