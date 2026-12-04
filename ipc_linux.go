//go:build linux

package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
)

// pastasDoPipe: onde o Discord cria o discord-ipc-N (instalação normal, Flatpak e Snap).
func pastasDoPipe(runtime, tmp string) []string {
	var ds []string
	for _, base := range []string{runtime, tmp, "/tmp"} {
		if base == "" {
			continue
		}
		ds = append(ds, base, filepath.Join(base, "app", "com.discordapp.Discord"),
			filepath.Join(base, "app", "com.discordapp.DiscordCanary"), filepath.Join(base, "snap.discord"))
	}
	return ds
}

func abrirPipe() (io.ReadWriteCloser, error) {
	err := fmt.Errorf("discord-ipc não encontrado")
	for _, d := range pastasDoPipe(os.Getenv("XDG_RUNTIME_DIR"), os.Getenv("TMPDIR")) {
		for i := 0; i < 10; i++ {
			c, e := net.Dial("unix", filepath.Join(d, fmt.Sprintf("discord-ipc-%d", i)))
			if e == nil {
				return c, nil
			}
			err = e
		}
	}
	return nil, err
}
