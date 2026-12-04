//go:build windows

package main

import (
	"context"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/energye/systray"
)

const (
	primeiraChecagem = 20 * time.Second // espera o programa subir antes de olhar o GitHub
	entreChecagens   = 6 * time.Hour
)

var (
	atualizando sync.Mutex // um download/troca por vez (checagem automática e menu)
	recusada    string     // versão que o usuário disse "não" nesta sessão: não pergunta de novo
)

// limparAntigo apaga o .exe anterior que ficou da última atualização. Logo depois de atualizar, o antigo
// ainda está fechando e o Windows não deixa apagar: tenta por até 30 s, em segundo plano.
func limparAntigo() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	go func() {
		for i := 0; i < 30; i++ {
			if err := os.Remove(exe + ".old"); err == nil || os.IsNotExist(err) {
				return
			}
			time.Sleep(time.Second)
		}
	}()
}

// esperarInstancia: depois de uma atualização o programa antigo ainda está fechando; espera ele soltar o mutex.
func esperarInstancia(prazo time.Duration) bool {
	fim := time.Now().Add(prazo)
	for {
		if instanciaUnica() {
			return true
		}
		syscall.CloseHandle(instancia)
		if time.Now().After(fim) {
			return false
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// verificarSempre olha o GitHub pouco depois de abrir e depois a cada 6 h.
func (u *ui) verificarSempre() {
	time.Sleep(primeiraChecagem)
	for {
		u.procurarAtualizacao(false)
		time.Sleep(entreChecagens)
	}
}

// procurarAtualizacao: manual=true vem do menu e sempre responde; a automática só fala quando há versão nova.
func (u *ui) procurarAtualizacao(manual bool) {
	if !atualizando.TryLock() {
		if manual {
			caixa("Discord Tracker", "Já estou verificando ou baixando uma atualização.")
		}
		return
	}
	defer atualizando.Unlock()
	if _, ok := numerosVersao(versao); !ok {
		if manual {
			caixa("Discord Tracker", "Esta é uma versão de desenvolvimento ("+versao+"): ela não se atualiza sozinha.")
		}
		return
	}
	ctxChecar, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	l, err := ultimaVersao(ctxChecar, urlUltima)
	if err != nil {
		if manual {
			caixa("Discord Tracker", "Não consegui verificar atualizações: "+err.Error())
		}
		return
	}
	if !versaoMaisNova(versao, l.Tag) {
		if manual {
			caixa("Discord Tracker", "Você já está na versão mais recente ("+versao+").")
		}
		return
	}
	if !manual && recusada == l.Tag {
		return
	}
	if !confirmar("Discord Tracker", "Saiu a versão "+l.Tag+" (você tem "+versao+").\n\nAtualizar agora? O Discord Tracker baixa a nova versão do GitHub, confere o arquivo e abre de novo sozinho.") {
		recusada = l.Tag
		return
	}
	u.status("Baixando " + l.Tag + "...")
	// prazo do download começa depois do "Sim" (a pergunta pode ficar aberta por quanto tempo for)
	ctx, cancelBaixar := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancelBaixar()
	if err := atualizarPara(ctx, l); err != nil {
		caixa("Discord Tracker", "A atualização não deu certo: "+err.Error()+"\n\nO programa continua na versão "+versao+". Você pode baixar a nova em "+repoURL+"/releases/latest")
		u.status("Atualização falhou")
		return
	}
	systray.Quit() // a nova versão já foi aberta e espera esta fechar
}

// atualizarPara baixa, confere, troca o .exe (o que está rodando pode ser renomeado, não sobrescrito) e abre a nova versão.
func atualizarPara(ctx context.Context, l lancamento) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	novo, velho := exe+".new", exe+".old"
	if err := baixarVerificado(ctx, l, prefixoDownload, novo); err != nil {
		return err
	}
	os.Remove(velho)
	if err := os.Rename(exe, velho); err != nil {
		os.Remove(novo)
		return err
	}
	if err := os.Rename(novo, exe); err != nil {
		os.Rename(velho, exe) // volta o antigo
		os.Remove(novo)
		return err
	}
	// Solta a trava de instância única antes de abrir a nova: assim ela sobe mesmo que seja uma versão
	// que não sabe esperar (--atualizado). Esta fecha logo em seguida.
	syscall.CloseHandle(instancia)
	if err := exec.Command(exe, "--atualizado").Start(); err != nil {
		os.Remove(exe)
		os.Rename(velho, exe)
		instanciaUnica() // continua na versão antiga: pega a trava de volta
		return err
	}
	return nil
}
