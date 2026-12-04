//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var instancia syscall.Handle // mantém o mutex vivo enquanto o programa roda

// instanciaUnica devolve false se já existe outro discord-tracker rodando neste usuário.
func instanciaUnica() bool {
	nome, _ := syscall.UTF16PtrFromString(`Local\DiscordTracker`)
	h, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(nome)))
	if h == 0 {
		return true // não deu para checar: segue
	}
	instancia = syscall.Handle(h)
	return err != syscall.Errno(183) // ERROR_ALREADY_EXISTS
}
