package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"image"
	"image/png"
)

//go:embed docs/logo.png
var logoPNG []byte

// icone devolve o ícone da bandeja: o logo reduzido para 64x64, dentro de um ICO.
func icone() []byte {
	const n = 64
	src, err := png.Decode(bytes.NewReader(logoPNG))
	if err != nil {
		return nil
	}
	sb := src.Bounds()
	passo := sb.Dx() / n
	dst := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ { // média de cada bloco passo x passo
			var r, g, b, a, c uint32
			for j := 0; j < passo; j++ {
				for i := 0; i < passo; i++ {
					pr, pg, pb, pa := src.At(sb.Min.X+x*passo+i, sb.Min.Y+y*passo+j).RGBA()
					r, g, b, a, c = r+pr, g+pg, b+pb, a+pa, c+1
				}
			}
			o := dst.PixOffset(x, y)
			dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = byte(r/c>>8), byte(g/c>>8), byte(b/c>>8), byte(a/c>>8)
		}
	}
	var p bytes.Buffer
	png.Encode(&p, dst)
	return empacotarIcone(p.Bytes(), n)
}

func empacotarICO(png []byte, n int) []byte {
	var b bytes.Buffer
	p := bytes.NewBuffer(png)
	binary.Write(&b, binary.LittleEndian, []uint16{0, 1, 1}) // ICONDIR
	b.Write([]byte{byte(n), byte(n), 0, 0})                  // largura, altura, cores, reservado
	binary.Write(&b, binary.LittleEndian, []uint16{1, 32})   // planos, bits
	binary.Write(&b, binary.LittleEndian, []uint32{uint32(p.Len()), 22})
	b.Write(p.Bytes())
	return b.Bytes()
}
