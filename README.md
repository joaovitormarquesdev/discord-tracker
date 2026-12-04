<p align="center"><img src="docs/logo.svg" width="72" alt="Discord Tracker"></p>
<h1 align="center">Discord Tracker</h1>
<p align="center"><b>Mostre no Discord o que você está fazendo, como o Rich Presence.</b><br>
Um programa pequeno, na bandeja do Windows, que atualiza seu status quando você troca de ferramenta.</p>
<p align="center"><a href="#início-rápido">Início rápido</a> · <a href="#o-que-aparece">O que aparece</a> · <a href="#configuração">Configuração</a> · <a href="#privacidade">Privacidade</a></p>
<p align="center">
<img alt="Go" src="https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white">
<img alt="Windows" src="https://img.shields.io/badge/Windows-0078D6?logo=windows&logoColor=white">
<img alt="Licença MIT" src="https://img.shields.io/badge/licen%C3%A7a-MIT-5865F2">
</p>

<p align="center"><img src="docs/screenshots/perfil.png" width="420" alt="Cartão de atividade no perfil do Discord"><br><sub>Como aparece no perfil: VS Code com o ícone da linguagem no canto, projeto e tempo.</sub></p>

Em vez de configurar o status à mão, o Discord Tracker olha a janela em foco e mostra, por exemplo, **"Usando VS Code · Editando meu-projeto"** ou **"Revisando PR · dono/repositório"**, com ícone e tempo. Um executável de ~4 MB, ~15 MB de memória, sem telemetria, falando só com o Discord aberto no seu PC.

## O que aparece
| Ferramenta | Status (exemplos) | Como é reconhecida |
|---|---|---|
| VS Code, Cursor | Escrevendo Go · no projeto *x*, com o ícone da linguagem no canto (vem da extensão; o nome do arquivo não é enviado) | programa; projeto e arquivo vêm do título |
| IntelliJ, PyCharm, WebStorm, Android Studio, Visual Studio | Programando no *IDE* · no projeto *x* | programa |
| Sublime Text, Notepad++ | Editando código | programa |
| Claude Code | Programando com o Claude Code | título do terminal contém "claude" |
| GitHub | Revisando PR, Vendo commit, Vendo repositório, Lendo código, Vendo perfil... com `dono/repo` e botão com link | título da aba do navegador, ou GitHub Desktop |
| Terminal, Localhost | Rodando testes em Go, Rodando testes (npm), Compilando, Testando o projeto no navegador | CMD traz o comando no título; PowerShell/Windows Terminal só se o shell mudar o título. Localhost: título da aba com "localhost" |
| Docker, Postman, DBeaver, Unity, Godot | Cuidando de containers, Testando APIs, Fazendo um jogo... | programa |
| Figma, Notion, Vercel, Supabase, GitLab, Jira | Desenhando interfaces, Cuidando de deploys... | programa ou título da aba |
| Obsidian, OpenBot | Organizando notas, Trabalhando com agentes de IA | programa |
| CMD, PowerShell, Git Bash, Windows Terminal | Rodando comandos no *terminal* | programa |

No GitHub também aparece um **botão clicável** no perfil (para outras pessoas; o Discord não mostra o botão no seu próprio perfil): Ver PR, Ver issue, Ver repositório ou Ver perfil. Em "Perfil" o título da aba é "usuário (Nome)".

Funciona com a **aba ativa** do navegador (o título da janela traz o título da aba). Só o nome do repositório vai para o Discord, nunca o título da página.

## Início rápido
Requisitos: Windows, Discord desktop aberto, [Go](https://go.dev/dl/) 1.27+.

1. Crie um aplicativo em [discord.com/developers/applications](https://discord.com/developers/applications). O nome dele aparece como "Jogando ..." (o programa troca esse nome para a ferramenta em uso, ex.: "Jogando VS Code"). Copie o **Application ID**.
2. Compile e rode:
```powershell
go build -ldflags "-s -w -H=windowsgui" -o discord-tracker.exe .
.\discord-tracker.exe
```
3. Clique no ícone da bandeja → **Abrir configuração** e cole o `client_id`. Não precisa reiniciar.

Menu da bandeja: status atual, **Mostrar** (fixar um dos apps abertos agora, ou Automático = janela em foco), **Esconder apps** (nada deles é enviado), **Perfil** (só os apps de um perfil da config), **Hoje** (tempo de hoje por app), Pausar/Retomar, Iniciar com o Windows, Abrir configuração e Sair. As escolhas ficam salvas em `%APPDATA%discord-trackerstado.json`.

Quando você volta a um app, o tempo dele continua de onde parou (zera após 30 min fora), e o status só troca depois de 10 s com o novo app em foco.

## Configuração
Arquivo `%APPDATA%\discord-tracker\config.json` (criado na primeira execução):
```json
{
  "client_id": "SEU_APPLICATION_ID",
  "regras": [
    { "exe": "figma", "nome": "Figma", "detalhes": "Desenhando no {nome}", "icone": "https://exemplo.com/figma.png" }
  ]
}
```
Opções gerais: `"exibir_na_lista"` (`"detalhes"` padrão, `"estado"` ou `"nome"`) escolhe o que aparece na lista de membros, e `"sem_botoes": true` desliga o botão com link. `"pausa": {"das": "23:00", "ate": "07:00"}` desliga o status nesse horário, e `"perfis": {"Trabalho": ["VS Code", "GitHub"]}` cria perfis para o menu. Suas regras valem antes das padrão. Campos: `exe` (programas, minúsculas, sem `.exe`, separados por vírgula), `titulo` (trecho do título), `regex` (o título precisa casar), `nome`, `icone` (URL de PNG), `detalhes` e `estado` (aceitam `{nome}` e `{projeto}`) e `projeto` (regex com 1 grupo aplicada ao título), `numero` (idem, para `{num}`), `botao` e `link` (botão clicável; aceita `{projeto}` e `{num}`). Para ver o que seria enviado agora: `.\discord-tracker.exe --teste`.

## Privacidade
- Só as ferramentas das regras são enviadas. Navegador (fora do GitHub), jogos e o resto são ignorados; depois de 30 s fora da lista, o status some.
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
