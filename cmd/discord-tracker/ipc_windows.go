//go:build windows

package main

import (
	"fmt"
	"io"
	"os"
)

func abrirPipe() (io.ReadWriteCloser, error) {
	var err error
	for i := 0; i < 10; i++ {
		var f *os.File
		if f, err = os.OpenFile(fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, i), os.O_RDWR, 0); err == nil {
			return f, nil
		}
	}
	return nil, err
}
