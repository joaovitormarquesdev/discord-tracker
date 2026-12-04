//go:build linux

package main

import (
	"os"
	"strings"
	"testing"
)

func TestClasseDaJanela(t *testing.T) {
	if got := classeDaJanela([]byte("jetbrains-idea\x00jetbrains-idea\x00")); got != "jetbrains-idea" {
		t.Errorf("got %q", got)
	}
	if got := classeDaJanela([]byte("navigator\x00Firefox\x00")); got != "firefox" {
		t.Errorf("got %q", got)
	}
	if classeDaJanela(nil) != "" {
		t.Error("vazio devia dar vazio")
	}
}

func TestNomeDoProcessoUsaProc(t *testing.T) {
	if got := nomeDoProcesso(uint32(os.Getpid()), nil); got == "" || strings.ContainsAny(got, "/ ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		t.Errorf("nome do processo estranho: %q", got)
	}
	if got := nomeDoProcesso(0, []byte("x\x00Code\x00")); got != "code" {
		t.Errorf("sem pid devia usar a classe, veio %q", got)
	}
}

func TestPastasDoPipe(t *testing.T) {
	ds := pastasDoPipe("/run/user/1000", "")
	var flatpak bool
	for _, d := range ds {
		flatpak = flatpak || d == "/run/user/1000/app/com.discordapp.Discord"
	}
	if ds[0] != "/run/user/1000" || !flatpak {
		t.Errorf("pastas = %v", ds)
	}
}

func TestInstanciaUnica(t *testing.T) {
	if !instanciaUnica() {
		t.Fatal("a primeira cópia devia poder rodar")
	}
	if instanciaUnica() {
		t.Error("a segunda cópia devia ser recusada")
	}
	instancia.Close()
}
