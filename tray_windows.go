//go:build windows

package main

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

const rotuloInicio = "Iniciar com o Windows"

const chaveRun = `Software\Microsoft\Windows\CurrentVersion\Run`

func autostartAtivo() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, chaveRun, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue("DiscordTracker")
	return err == nil
}

func autostart(ligar bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, chaveRun, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if !ligar {
		k.DeleteValue("DiscordTracker")
		return
	}
	if exe, err := os.Executable(); err == nil {
		k.SetStringValue("DiscordTracker", `"`+exe+`"`)
	}
}

// anexarConsole liga a saída ao terminal que abriu o programa (o exe é gráfico e não tem console próprio).
func anexarConsole() {
	if _, err := os.Stdout.Stat(); err == nil {
		return // já há saída (terminal redirecionado ou pipe)
	}
	syscall.NewLazyDLL("kernel32.dll").NewProc("AttachConsole").Call(^uintptr(0))
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout = f
	}
}

// abrirConfig abre o config.json no programa padrão do Windows.
func abrirConfig() { exec.Command("cmd", "/c", "start", "", caminhoConfig()).Start() }
