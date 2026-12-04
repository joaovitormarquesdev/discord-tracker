<p align="center"><img src="docs/logo.svg" width="72" alt="Discord Tracker"></p>
<h1 align="center">Discord Tracker</h1>
<p align="center"><b>Mostre no Discord o que você está fazendo, como o Rich Presence.</b><br>
Um programa pequeno, na bandeja do Windows (e do Linux), que atualiza seu status quando você troca de ferramenta.</p>
<p align="center"><a href="#início-rápido">Início rápido</a> · <a href="#o-que-aparece">O que aparece</a> · <a href="#configuração">Configuração</a> · <a href="#privacidade">Privacidade</a></p>
<p align="center">
<a href="https://github.com/joaovitormarquesdev/discord-tracker/releases/latest"><img alt="Baixar" src="https://img.shields.io/github/v/release/joaovitormarquesdev/discord-tracker?label=baixar&color=5865F2"></a>
<img alt="Go" src="https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white">
<img alt="Windows" src="https://img.shields.io/badge/Windows-0078D6?logo=windows&logoColor=white">
<img alt="Linux" src="https://img.shields.io/badge/Linux-FCC624?logo=linux&logoColor=black">
<img alt="Licença MIT" src="https://img.shields.io/badge/licen%C3%A7a-MIT-5865F2">
</p>

<p align="center"><img src="docs/screenshots/perfil.png" width="420" alt="Cartão de atividade no perfil do Discord"><br><sub>Como aparece no perfil: VS Code com o ícone da linguagem no canto (aqui, TypeScript), projeto e tempo.</sub></p>

Em vez de configurar o status à mão, o Discord Tracker olha a janela em foco e mostra, por exemplo, **"Escrevendo TypeScript · no projeto meu-projeto"** ou **"Revisando PR · dono/repositório"**, com ícone e tempo. Um executável de ~4 MB, ~15 MB de memória, sem telemetria, falando só com o Discord aberto no seu PC.

## Início rápido
Você precisa de: Windows 10/11 (ou [Linux](#linux)) e o Discord desktop aberto.

1. **Baixe** o `discord-tracker.exe` na [página de releases](https://github.com/joaovitormarquesdev/discord-tracker/releases/latest) e coloque numa pasta sua (por exemplo `C:\Users\você\discord-tracker`).
2. **Rode** o `discord-tracker.exe`. Na primeira vez ele mostra um guia e abre o [Discord Developer Portal](https://discord.com/developers/applications) no navegador.
3. **Crie o seu aplicativo**: *New Application* → dê o nome que quiser (o programa troca o "Jogando ..." para a ferramenta em uso) → na página *General Information*, copie o **Application ID**.
4. **Cole o ID**: clique com o botão direito no ícone do Discord Tracker na bandeja do Windows (perto do relógio) → **Colar Application ID**. Ele confere o número, salva e conecta, sem editar arquivo nenhum. Se precisar abrir o portal de novo, o mesmo menu tem **Abrir o Discord Developer Portal**.
5. Pronto. Ainda no menu da bandeja, marque **Iniciar com o Windows** para ele abrir sozinho.
6. *(Opcional)* Desative apps que você não quer mostrar: bandeja → **Esconder apps**, ou `"desativados": ["YouTube", "Netflix"]` na configuração.

> **Aviso do Windows:** o `.exe` não é assinado digitalmente, então o SmartScreen pode mostrar "O Windows protegeu o computador". Clique em *Mais informações* → *Executar assim mesmo*. O código é aberto e o programa fala só com o Discord no seu PC; para ter certeza, compare o SHA-256 da release (`certutil -hashfile discord-tracker.exe SHA256`) ou compile você mesmo.

**Compilar do código** (requer [Go](https://go.dev/dl/) 1.27+):
```powershell
go build -ldflags "-s -w -H=windowsgui" -o discord-tracker.exe .
```

### Menu da bandeja
Status atual · **Colar Application ID** · **Abrir o Discord Developer Portal** · **Mostrar** (fixar um dos apps abertos agora, ou Automático = janela em foco) · **Esconder apps** (nada deles é enviado) · **Perfil** (só os apps de um perfil da config) · **Status manual** (um texto fixo, como "Estudando" ou "Em reunião", no lugar do automático; também aceita o texto copiado) · **Hoje** (tempo de hoje por app) · Pausar/Retomar · Iniciar com o Windows (no Linux, "com o sistema") · **Adicionar app em foco...** · Abrir configuração · Sair.

**Adicionar app em foco...**: clique, troque para o programa que quer mostrar e espere 5 s; o Discord Tracker pega essa janela e cria a regra ("Usando *nome*") na configuração, sem editar JSON. O app novo aparece nos menus na próxima vez que o programa abrir. As escolhas ficam salvas em `%APPDATA%\discord-tracker\estado.json`.

Quando você volta a um app, o tempo dele continua de onde parou (zera após 30 min fora), e o status só troca depois de 10 s com o novo app em foco.


## Linux
O mesmo programa roda no Linux (X11, bandeja por StatusNotifierItem). Compile com `CGO_ENABLED=0 go build -ldflags "-s -w" -o discord-tracker .` e rode `./discord-tracker`; o passo a passo do setup é o mesmo do Windows, com estas diferenças:
- **Janela em foco:** precisa de X11 ou XWayland. Num Wayland puro (GNOME, KDE) só aparecem apps que rodam via XWayland (VS Code, Chrome e Electron em geral, com `--ozone-platform=x11` se preciso); janelas nativas do Wayland não são vistas.
- **Bandeja:** no GNOME instale a extensão *AppIndicator and KStatusNotifierItem Support*. KDE, XFCE, Cinnamon e MATE funcionam de fábrica.
- **Avisos e perguntas** usam `zenity` ou `kdialog`; **Colar Application ID** e **Usar o texto copiado** precisam de `xclip`, `xsel` ou `wl-paste`; o portal e a configuração abrem com `xdg-open`.
- **Iniciar com o sistema** cria `~/.config/autostart/discord-tracker.desktop`.
- Discord normal, Flatpak e Snap são encontrados sozinhos. A config fica em `~/.config/discord-tracker/`.
- Os testes rodam no Linux a cada push (com um servidor X virtual), mas a bandeja só foi verificada na compilação: se algo falhar na sua distro, abra uma issue com a distro e o ambiente gráfico.

## O que aparece
| Ferramenta | Status (exemplos) | Como é reconhecida |
|---|---|---|
| VS Code, Cursor, Windsurf | Escrevendo Go · no projeto *x*, com o ícone da linguagem no canto (vem da extensão; o nome do arquivo não é enviado) | programa; projeto e arquivo vêm do título |
| IntelliJ, PyCharm, WebStorm, Android Studio, Visual Studio, Zed | Programando no *IDE* · no projeto *x* | programa |
| Sublime Text, Notepad++ | Editando código | programa |
| Claude Code, Claude, ChatGPT | Programando com o Claude Code, Conversando com o Claude | título do terminal contém "claude"; app ou aba do navegador |
| GitHub | Revisando PR, Vendo commit, Vendo repositório, Lendo código, Vendo perfil... com `dono/repo` e botão com link | título da aba do navegador, ou GitHub Desktop |
| Terminal, Localhost | Rodando testes em Go, Rodando testes (npm), Compilando, Testando o projeto no navegador | CMD traz o comando no título; PowerShell/Windows Terminal só se o shell mudar o título. Localhost: título da aba com "localhost" |
| Docker, Postman, DBeaver, Unity, Godot | Cuidando de containers, Testando APIs, Fazendo um jogo... | programa |
| Figma, Notion, Vercel, Supabase, GitLab, Jira, Stack Overflow, MDN | Desenhando interfaces, Cuidando de deploys, Procurando respostas... | programa ou título da aba |
| YouTube, Twitch, Netflix, Spotify | **Assistindo** YouTube · Vendo vídeos (o título do vídeo/música nunca é enviado) | título da aba ou programa |
| Obsidian, OpenBot | Organizando notas, Trabalhando com agentes de IA | programa |
| CMD, PowerShell, Git Bash, Warp, Windows Terminal | Rodando comandos no *terminal* | programa |

O cartão pode dizer **Jogando**, **Assistindo**, **Ouvindo** ou **Competindo** (campo `tipo` da regra); o texto livre do Discord não dá para mudar. No GitHub também aparece um **botão clicável** no perfil (para outras pessoas; o Discord não mostra o botão no seu próprio perfil): Ver PR, Ver issue, Ver repositório ou Ver perfil.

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
- `"pausa": {"das": "23:00", "ate": "07:00"}` desliga o status nesse horário.
- `"status_manual": ["Revisando PRs"]` acrescenta textos à lista do menu **Status manual**.
- `"perfis": {"Trabalho": ["VS Code", "GitHub"]}` cria perfis para o menu.

Suas regras valem antes das padrão. Campos de uma regra: `exe` (programas, minúsculas, sem `.exe`, separados por vírgula), `titulo` (trecho do título), `regex` (o título precisa casar), `nome`, `tipo`, `icone` e `icone_pequeno` (URLs de PNG), `detalhes` e `estado` (aceitam `{nome}`, `{projeto}`, `{linguagem}` e `{num}`), `projeto`, `arquivo` e `numero` (regex com 1 grupo aplicadas ao título), `botao` e `link` (botão clicável). Para ver o que seria enviado agora: `.\discord-tracker.exe --teste`; a versão: `--versao`.

## Privacidade
- Só as ferramentas das regras são enviadas. Navegador (fora dos sites da tabela), jogos e o resto são ignorados; depois de 30 s fora da lista, o status some.
- Nunca vão para o Discord: nome de arquivo, título de vídeo ou música, título completo de aba.
- O botão do GitHub leva o nome do repositório no link: em repositório privado isso expõe o nome dele. Use `"sem_botoes": true` se não quiser.
- Sem conta, sem token de usuário, sem telemetria. Os ícones são links que o próprio Discord carrega.

## Desenvolvimento
```powershell
go vet ./...
go test -cover ./...
```
A lógica de decisão (`motor.go`), o cliente do Discord (`ipc.go`, testado com um Discord de mentira), as regras e a config têm testes; o GitHub Actions roda tudo a cada push. Só roda uma cópia do programa por vez.

## Licença
[MIT](LICENSE)
