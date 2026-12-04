//go:build linux

package main

// A bandeja do Linux (StatusNotifierItem) quer o PNG puro.
func empacotarIcone(png []byte, n int) []byte { return png }
