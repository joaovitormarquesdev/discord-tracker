package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestVersaoMaisNova(t *testing.T) {
	casos := []struct {
		atual, tag string
		nova       bool
	}{
		{"v0.1.5", "v0.1.6", true}, {"v0.1.5", "v0.2.0", true}, {"v0.1.9", "v0.1.10", true}, {"v0.9.9", "v1.0.0", true},
		{"v0.1.6", "v0.1.6", false}, {"v0.1.6", "v0.1.5", false}, {"v1.0.0", "v0.9.9", false},
		{"dev", "v9.9.9", false}, {"v0.1.5", "nightly", false}, {"v0.1.5", "v0.1", false}, {"v0.1.5", "v0.1.-1", false},
	}
	for _, c := range casos {
		if got := versaoMaisNova(c.atual, c.tag); got != c.nova {
			t.Errorf("%s -> %s: %v, esperado %v", c.atual, c.tag, got, c.nova)
		}
	}
}

// servidorRelease simula a API e os downloads do GitHub.
func servidorRelease(t *testing.T, exe []byte, hash string, semHash bool) (*httptest.Server, string) {
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	prefixo := srv.URL + "/dl/"
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("sem User-Agent (o GitHub exige)")
		}
		assets := fmt.Sprintf(`{"name":%q,"browser_download_url":%q}`, nomeExe, prefixo+"exe")
		if !semHash {
			assets += fmt.Sprintf(`,{"name":%q,"browser_download_url":%q}`, nomeExe+".sha256", prefixo+"sha")
		}
		fmt.Fprintf(w, `{"tag_name":"v9.0.0","assets":[%s]}`, assets)
	})
	mux.HandleFunc("/dl/exe", func(w http.ResponseWriter, r *http.Request) { w.Write(exe) })
	mux.HandleFunc("/dl/sha", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "%s  %s\n", hash, nomeExe) })
	return srv, prefixo
}

func hashDe(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func TestBaixarVerificado(t *testing.T) {
	exe := []byte("programa novo")
	ctx := context.Background()

	srv, prefixo := servidorRelease(t, exe, hashDe(exe), false)
	l, err := ultimaVersao(ctx, srv.URL+"/latest")
	if err != nil || l.Tag != "v9.0.0" {
		t.Fatalf("ultimaVersao: %+v %v", l, err)
	}
	destino := filepath.Join(t.TempDir(), "novo.exe")
	if err := baixarVerificado(ctx, l, prefixo, destino); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(destino); string(b) != string(exe) {
		t.Errorf("conteúdo %q", b)
	}

	// hash errado: recusa e não deixa arquivo
	srv2, prefixo2 := servidorRelease(t, exe, hashDe([]byte("outro")), false)
	l2, _ := ultimaVersao(ctx, srv2.URL+"/latest")
	d2 := filepath.Join(t.TempDir(), "novo.exe")
	if err := baixarVerificado(ctx, l2, prefixo2, d2); err == nil {
		t.Error("hash errado devia ser recusado")
	}
	if _, err := os.Stat(d2); !os.IsNotExist(err) {
		t.Error("arquivo com hash errado ficou no disco")
	}

	// release sem .sha256: não atualiza
	srv3, prefixo3 := servidorRelease(t, exe, "", true)
	l3, _ := ultimaVersao(ctx, srv3.URL+"/latest")
	if err := baixarVerificado(ctx, l3, prefixo3, filepath.Join(t.TempDir(), "x")); err == nil {
		t.Error("sem .sha256 não devia atualizar")
	}

	// link fora do repositório: recusa
	if err := baixarVerificado(ctx, l, "https://github.com/outro/repo/releases/download/", filepath.Join(t.TempDir(), "x")); err == nil {
		t.Error("link de outro lugar devia ser recusado")
	}
}

func TestPrefixoDownloadEhDoRepositorio(t *testing.T) {
	if prefixoDownload != repoURL+"/releases/download/" {
		t.Errorf("prefixo %q não bate com o repositório %q", prefixoDownload, repoURL)
	}
}

// .sha256 salvo com BOM (Bloco de Notas/PowerShell) também vale; corpo lento não estoura prazo fixo.
func TestBaixarComBOMELento(t *testing.T) {
	exe := make([]byte, 64<<10)
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	defer srv.Close()
	prefixo := srv.URL + "/dl/"
	mux.HandleFunc("/dl/sha", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "\ufeff%s  %s\r\n", hashDe(exe), nomeExe) })
	mux.HandleFunc("/dl/exe", func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < len(exe); i += 16 << 10 { // em pedaços, com pausa: simula internet lenta
			w.Write(exe[i : i+16<<10])
			w.(http.Flusher).Flush()
			time.Sleep(200 * time.Millisecond)
		}
	})
	l := lancamento{Tag: "v9.0.0"}
	l.Assets = append(l.Assets, struct {
		Nome string `json:"name"`
		URL  string `json:"browser_download_url"`
	}{nomeExe, prefixo + "exe"}, struct {
		Nome string `json:"name"`
		URL  string `json:"browser_download_url"`
	}{nomeExe + ".sha256", prefixo + "sha"})
	if err := baixarVerificado(context.Background(), l, prefixo, filepath.Join(t.TempDir(), "x.exe")); err != nil {
		t.Fatal(err)
	}
}
