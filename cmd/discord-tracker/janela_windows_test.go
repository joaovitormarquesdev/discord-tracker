//go:build windows

package main

import "testing"

// Regressão: criar um callback novo a cada chamada derrubava o programa depois de ~2000 checagens.
func TestJanelasMuitasChamadas(t *testing.T) {
	for i := 0; i < 2500; i++ {
		janelas()
	}
}
