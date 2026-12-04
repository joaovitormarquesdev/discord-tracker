package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Atualização: pergunta ao GitHub qual é a última release, baixa o .exe e confere o SHA-256
// publicado junto (discord-tracker.exe.sha256) antes de trocar o programa.
const (
	urlUltima       = "https://api.github.com/repos/joaovitormarquesdev/discord-tracker/releases/latest"
	prefixoDownload = "https://github.com/joaovitormarquesdev/discord-tracker/releases/download/"
	nomeExe         = "discord-tracker.exe"
	maxExe          = 50 << 20 // 50 MB: o programa tem ~4 MB
)

type lancamento struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Nome string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// clienteHTTP: prazo só para conectar e para o servidor começar a responder. O tempo total fica com o
// contexto de quem chama, para internet lenta conseguir baixar o .exe inteiro.
var clienteHTTP = &http.Client{Transport: &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	DialContext:           (&net.Dialer{Timeout: 15 * time.Second}).DialContext,
	TLSHandshakeTimeout:   15 * time.Second,
	ResponseHeaderTimeout: 30 * time.Second,
	IdleConnTimeout:       30 * time.Second,
}}

// numerosVersao lê "v1.2.3" em [1 2 3]; ok=false para "dev" ou formato estranho.
func numerosVersao(v string) (n [3]int, ok bool) {
	partes := strings.Split(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".")
	if len(partes) != 3 {
		return n, false
	}
	for i, p := range partes {
		x, err := strconv.Atoi(p)
		if err != nil || x < 0 {
			return n, false
		}
		n[i] = x
	}
	return n, true
}

// versaoMaisNova diz se tag é mais nova que atual (atual "dev" nunca atualiza sozinha).
func versaoMaisNova(atual, tag string) bool {
	a, ok1 := numerosVersao(atual)
	t, ok2 := numerosVersao(tag)
	if !ok1 || !ok2 {
		return false
	}
	for i := range a {
		if t[i] != a[i] {
			return t[i] > a[i]
		}
	}
	return false
}

func pedir(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "discord-tracker/"+versao)
	resp, err := clienteHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub respondeu %s", resp.Status)
	}
	return resp, nil
}

// ultimaVersao consulta a última release publicada.
func ultimaVersao(ctx context.Context, url string) (lancamento, error) {
	var l lancamento
	resp, err := pedir(ctx, url)
	if err != nil {
		return l, err
	}
	defer resp.Body.Close()
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&l)
	return l, err
}

// asset devolve o link de um arquivo da release; só aceita links do próprio repositório.
func (l lancamento) asset(nome, prefixo string) (string, error) {
	for _, a := range l.Assets {
		if a.Nome == nome {
			if !strings.HasPrefix(a.URL, prefixo) {
				return "", fmt.Errorf("link inesperado para %s", nome)
			}
			return a.URL, nil
		}
	}
	return "", fmt.Errorf("a release %s não tem %s", l.Tag, nome)
}

// baixarVerificado baixa o .exe da release para destino e confere o SHA-256. Se não bater, apaga.
func baixarVerificado(ctx context.Context, l lancamento, prefixo, destino string) error {
	urlExe, err := l.asset(nomeExe, prefixo)
	if err != nil {
		return err
	}
	urlHash, err := l.asset(nomeExe+".sha256", prefixo)
	if err != nil {
		return err
	}
	resp, err := pedir(ctx, urlHash)
	if err != nil {
		return err
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	resp.Body.Close()
	if err != nil {
		return err
	}
	campos := strings.Fields(strings.TrimPrefix(string(b), bom)) // "hash" ou "hash  discord-tracker.exe" (aceita BOM)
	if len(campos) == 0 || len(campos[0]) != 64 {
		return errors.New("arquivo .sha256 inválido")
	}
	esperado := strings.ToLower(campos[0])

	resp, err = pedir(ctx, urlExe)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	f, err := os.Create(destino)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxExe+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxExe {
		err = errors.New("arquivo grande demais")
	}
	if err == nil && hex.EncodeToString(h.Sum(nil)) != esperado {
		err = errors.New("o arquivo baixado não confere com o SHA-256 da release")
	}
	if err != nil {
		os.Remove(destino)
	}
	return err
}

// bom: marca que o Bloco de Notas e o PowerShell põem no começo de arquivos de texto.
const bom = "\uFEFF"
