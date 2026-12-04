//go:build windows

package main

import (
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	pGetWindowThreadPID  = user32.NewProc("GetWindowThreadProcessId")
	pGetWindowTextW      = user32.NewProc("GetWindowTextW")
	pEnumWindows         = user32.NewProc("EnumWindows")
	pIsWindowVisible     = user32.NewProc("IsWindowVisible")
	pOpenProcess         = kernel32.NewProc("OpenProcess")
	pCloseHandle         = kernel32.NewProc("CloseHandle")
	pQueryImageName      = kernel32.NewProc("QueryFullProcessImageNameW")
)

type janela struct{ exe, titulo string }

// infoJanela devolve o programa (sem .exe, ex.: "Code") e o título da janela.
func infoJanela(hwnd uintptr) janela {
	tb := make([]uint16, 512)
	pGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&tb[0])), uintptr(len(tb)))
	var pid uint32
	pGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	h, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if h == 0 {
		return janela{}
	}
	defer pCloseHandle.Call(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if r, _, _ := pQueryImageName.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); r == 0 {
		return janela{}
	}
	base := filepath.Base(syscall.UTF16ToString(buf[:n]))
	return janela{strings.TrimSuffix(base, filepath.Ext(base)), syscall.UTF16ToString(tb)}
}

func janelaAtiva() (exe, titulo string) {
	hwnd, _, _ := pGetForegroundWindow.Call()
	if hwnd == 0 {
		return "", ""
	}
	j := infoJanela(hwnd)
	return j.exe, j.titulo
}

// O Windows limita os callbacks por processo (~2000) e nunca os libera: por isso o callback
// do EnumWindows é criado uma única vez, e a lista vai numa variável de pacote.
var (
	enumMu    sync.Mutex
	enumLista []janela
	enumCb    = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if v, _, _ := pIsWindowVisible.Call(hwnd); v != 0 {
			if j := infoJanela(hwnd); j.exe != "" && j.titulo != "" {
				enumLista = append(enumLista, j)
			}
		}
		return 1
	})
)

// janelas lista as janelas visíveis com título, da frente para trás (a em foco vem primeiro).
func janelas() []janela {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumLista = nil
	pEnumWindows.Call(enumCb, 0)
	return enumLista
}
