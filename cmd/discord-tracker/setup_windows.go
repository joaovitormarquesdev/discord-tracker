//go:build windows

package main

import (
	"strings"
	"syscall"
	"unsafe"
)

var (
	pMessageBoxW      = user32.NewProc("MessageBoxW")
	pOpenClipboard    = user32.NewProc("OpenClipboard")
	pCloseClipboard   = user32.NewProc("CloseClipboard")
	pGetClipboardData = user32.NewProc("GetClipboardData")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
)

// caixa mostra uma janela de aviso do Windows (bloqueia até o OK).
func caixa(titulo, texto string) {
	t, _ := syscall.UTF16PtrFromString(texto)
	c, _ := syscall.UTF16PtrFromString(titulo)
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x40) // MB_OK | MB_ICONINFORMATION
}

// areaDeTransferencia devolve o texto copiado ("" se não houver).
func areaDeTransferencia() string {
	if r, _, _ := pOpenClipboard.Call(0); r == 0 {
		return ""
	}
	defer pCloseClipboard.Call()
	h, _, _ := pGetClipboardData.Call(13) // CF_UNICODETEXT
	if h == 0 {
		return ""
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return ""
	}
	defer pGlobalUnlock.Call(h)
	ptr := *(*unsafe.Pointer)(unsafe.Pointer(&p)) // endereço devolvido pelo GlobalLock
	var u []uint16
	for i := 0; i < 4096; i++ { // um ID tem poucos caracteres; o limite evita ler lixo
		c := *(*uint16)(unsafe.Add(ptr, i*2))
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return strings.TrimSpace(syscall.UTF16ToString(u))
}

func abrirPortal() { abrir(portalURL) }

var pShellExecuteW = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")

// abrir abre um link ou arquivo no programa padrão do Windows, sem console piscando
// e sem o cmd interpretar caracteres como & no caminho.
func abrir(alvo string) {
	op, _ := syscall.UTF16PtrFromString("open")
	a, err := syscall.UTF16PtrFromString(alvo)
	if err != nil {
		return
	}
	if r, _, _ := pShellExecuteW.Call(0, uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(a)), 0, 0, 1); r <= 32 { // SW_SHOWNORMAL; <= 32 é erro
		caixa("Discord Tracker", "Não consegui abrir:\n"+alvo+"\n\nAbra pelo Explorador de Arquivos ou pelo navegador.")
	}
}

// confirmar mostra uma pergunta Sim/Não do Windows.
func confirmar(titulo, texto string) bool {
	t, _ := syscall.UTF16PtrFromString(texto)
	c, _ := syscall.UTF16PtrFromString(titulo)
	r, _, _ := pMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x24) // MB_YESNO | MB_ICONQUESTION
	return r == 6                                                                                 // IDYES
}
