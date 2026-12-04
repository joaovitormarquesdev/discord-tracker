//go:build linux

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const rotuloInicio = "Iniciar com o sistema"

func tem(cmd string) bool { _, err := exec.LookPath(cmd); return err == nil }

// caixa mostra um aviso (zenity ou kdialog); sem eles, notificação e saída de erro.
func caixa(titulo, texto string) {
	switch {
	case tem("zenity"):
		exec.Command("zenity", "--info", "--no-markup", "--title", titulo, "--text", texto).Run()
	case tem("kdialog"):
		exec.Command("kdialog", "--title", titulo, "--msgbox", texto).Run()
	default:
		if tem("notify-send") {
			exec.Command("notify-send", titulo, texto).Run()
		}
		fmt.Fprintln(os.Stderr, titulo+": "+texto)
	}
}

// confirmar faz uma pergunta Sim/Não; sem zenity nem kdialog devolve false.
func confirmar(titulo, texto string) bool {
	switch {
	case tem("zenity"):
		return exec.Command("zenity", "--question", "--no-markup", "--title", titulo, "--text", texto).Run() == nil
	case tem("kdialog"):
		return exec.Command("kdialog", "--title", titulo, "--yesno", texto).Run() == nil
	}
	caixa(titulo, "Instale o zenity ou o kdialog para confirmar pela tela.")
	return false
}

// areaDeTransferencia devolve o texto copiado ("" se não houver ou faltar wl-paste/xclip/xsel).
func areaDeTransferencia() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var c *exec.Cmd
	switch {
	case os.Getenv("WAYLAND_DISPLAY") != "" && tem("wl-paste"):
		c = exec.CommandContext(ctx, "wl-paste", "--no-newline")
	case tem("xclip"):
		c = exec.CommandContext(ctx, "xclip", "-o", "-selection", "clipboard")
	case tem("xsel"):
		c = exec.CommandContext(ctx, "xsel", "-ob")
	default:
		return ""
	}
	b, err := c.Output()
	if err != nil || len(b) > 4096 {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func abrirPortal() { exec.Command("xdg-open", portalURL).Start() }

func abrirConfig() { exec.Command("xdg-open", caminhoConfig()).Start() }

func caminhoAutostart() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "autostart", "discord-tracker.desktop")
}

func autostartAtivo() bool { _, err := os.Stat(caminhoAutostart()); return err == nil }

func autostart(ligar bool) {
	p := caminhoAutostart()
	if !ligar {
		os.Remove(p)
		return
	}
	if exe, err := os.Executable(); err == nil {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(entradaDesktop(exe)), 0o644)
	}
}

// anexarConsole não faz nada no Linux: o programa já roda ligado ao terminal.
func anexarConsole() {}
