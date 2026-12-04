package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
)

// icone gera o ícone da bandeja (ICO com um PNG 32x32 dentro): alvo roxo com ponto verde.
func icone() []byte {
	const n = 32
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	roxo, branco, verde := color.RGBA{88, 101, 242, 255}, color.RGBA{255, 255, 255, 255}, color.RGBA{67, 181, 129, 255}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := float64(x)-15.5, float64(y)-15.5
			d := dx*dx + dy*dy
			switch {
			case d <= 16: // ponto
				img.Set(x, y, verde)
			case d >= 49 && d <= 81, d >= 144 && d <= 196: // anéis
				img.Set(x, y, branco)
			case d <= 256:
				img.Set(x, y, roxo)
			}
		}
	}
	var p bytes.Buffer
	png.Encode(&p, img)
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, []uint16{0, 1, 1})             // ICONDIR
	b.Write([]byte{n, n, 0, 0})                                          // largura, altura, cores, reservado
	binary.Write(&b, binary.LittleEndian, []uint16{1, 32})               // planos, bits
	binary.Write(&b, binary.LittleEndian, []uint32{uint32(p.Len()), 22}) // tamanho, offset
	b.Write(p.Bytes())
	return b.Bytes()
}
