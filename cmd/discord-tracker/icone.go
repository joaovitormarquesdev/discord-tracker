package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
)

// bandeja.png é o logo (docs/logo.png) já reduzido para 64x64; fica aqui porque o go:embed
// só alcança arquivos da pasta do pacote.
//
//go:embed bandeja.png
var bandejaPNG []byte

// icone devolve o ícone da bandeja: o PNG 64x64 dentro de um ICO.
func icone() []byte {
	const n = 64
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, []uint16{0, 1, 1}) // ICONDIR
	b.Write([]byte{n, n, 0, 0})                              // largura, altura, cores, reservado
	binary.Write(&b, binary.LittleEndian, []uint16{1, 32})   // planos, bits
	binary.Write(&b, binary.LittleEndian, []uint32{uint32(len(bandejaPNG)), 22})
	b.Write(bandejaPNG)
	return b.Bytes()
}
