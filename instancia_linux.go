//go:build linux

package main

import (
	"fmt"
	"net"
	"os"
)

var instancia net.Listener // mantém o socket vivo enquanto o programa roda

// instanciaUnica devolve false se já existe outro discord-tracker rodando neste usuário.
// Usa um socket abstrato (some sozinho quando o programa fecha ou cai).
func instanciaUnica() bool {
	l, err := net.Listen("unix", fmt.Sprintf("@discord-tracker-%d", os.Getuid()))
	if err != nil {
		return false
	}
	instancia = l
	return true
}
