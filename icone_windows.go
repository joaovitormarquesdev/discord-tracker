//go:build windows

package main

// A bandeja do Windows quer um ICO.
func empacotarIcone(png []byte, n int) []byte { return empacotarICO(png, n) }
