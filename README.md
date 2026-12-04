<p align="center"><img src="docs/logo.svg" width="72" alt="Discord Tracker"></p>
<h1 align="center">Discord Tracker</h1>
<p align="center"><b>Mostre no Discord o que você está fazendo, como o Rich Presence.</b><br>
Um programa pequeno, sem interface, que roda no seu PC e atualiza seu status quando você troca de ferramenta.</p>
<p align="center"><a href="#início-rápido">Início rápido</a> · <a href="#o-que-aparece">O que aparece</a> · <a href="#privacidade">Privacidade</a></p>
<p align="center">
<img alt="Go" src="https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white">
<img alt="Windows" src="https://img.shields.io/badge/Windows-0078D6?logo=windows&logoColor=white">
<img alt="Licença MIT" src="https://img.shields.io/badge/licen%C3%A7a-MIT-5865F2">
</p>

Em vez de configurar o status à mão, o Discord Tracker olha a janela em foco e mostra **"Usando VS Code"**, com o ícone e o tempo. Um executável único de poucos MB, sem telemetria, falando só com o Discord aberto no seu PC.

## O que aparece
| Ferramenta | Como é reconhecida |
|---|---|
| Claude Code | título da janela contém "claude" |
| VS Code | programa `Code` |
| Obsidian | programa `Obsidian` |
| GitHub | GitHub Desktop ou aba com "GitHub" no título |
| OpenBot | programa `OpenBot` |
| CMD / Terminal | `cmd` ou Windows Terminal |

A lista fica em [`regras.go`](regras.go). Para adicionar uma ferramenta, é uma linha.

## Início rápido
Requisitos: Windows, Discord desktop aberto, [Go](https://go.dev/dl/) 1.27+.

1. Crie um aplicativo em [discord.com/developers/applications](https://discord.com/developers/applications). O nome dele aparece como "Jogando ...". Copie o **Application ID**.
2. Compile e rode:
```powershell
go build -ldflags "-s -w" -o discord-tracker.exe .
$env:DISCORD_TRACKER_CLIENT_ID = "SEU_APPLICATION_ID"
.\discord-tracker.exe
```

## Privacidade
- Só as ferramentas da lista são enviadas. Navegador, jogos e o resto são ignorados.
- Nada sai do seu PC, exceto o status que o Discord já recebe. Os ícones são links que o próprio Discord carrega.
- Sem conta, sem token de usuário, sem telemetria.

## Desenvolvimento
```powershell
go test ./...
```

## Licença
[MIT](LICENSE)
