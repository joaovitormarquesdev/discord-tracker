//go:build windows

package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	pGetWindowThreadPID  = user32.NewProc("GetWindowThreadProcessId")
	pOpenProcess         = kernel32.NewProc("OpenProcess")
	pCloseHandle         = kernel32.NewProc("CloseHandle")
	pQueryImageName      = kernel32.NewProc("QueryFullProcessImageNameW")
	pGetWindowTextW      = user32.NewProc("GetWindowTextW")
)

// janelaAtiva devolve o programa em foco (sem .exe, ex.: "Code") e o título da janela.
func janelaAtiva() (exe, titulo string) {
	hwnd, _, _ := pGetForegroundWindow.Call()
	if hwnd == 0 {
		return "", ""
	}
	var pid uint32
	pGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	h, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if h == 0 {
		return "", ""
	}
	defer pCloseHandle.Call(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	r, _, _ := pQueryImageName.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		return "", ""
	}
	base := filepath.Base(syscall.UTF16ToString(buf[:n]))
	tb := make([]uint16, 512)
	pGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&tb[0])), uintptr(len(tb)))
	return strings.TrimSuffix(base, filepath.Ext(base)), syscall.UTF16ToString(tb)
}
