package main

import (
	"strings"
	"testing"
)

// "Mostrar o que estou vendo": títulos reais lidos no Zen em 2026-12-04.
func TestVisto(t *testing.T) {
	_, rs, _ := carregarPadrao()
	casos := []struct{ exe, titulo, padrao, visto string }{
		{"zen", "Gaules - Twitch — Zen Browser", "Vendo lives", "Na Twitch: Gaules"},
		{"zen", "casimito - Twitch — Zen Browser", "Vendo lives", "Na Twitch: casimito"},
		{"chrome", "(3) Gaules - Twitch - Google Chrome", "Vendo lives", "Na Twitch: Gaules"},
		{"zen", "Twitch — Zen Browser", "Vendo lives", ""},                 // página inicial
		{"zen", "Just Chatting - Twitch — Zen Browser", "Vendo lives", ""}, // categoria, não streamer
		{"zen", "JUJUTSU KAISEN em português brasileiro - Crunchyroll — Zen Browser", "Vendo animes na Crunchyroll", "Vendo JUJUTSU KAISEN"},
		{"zen", "Crunchyroll - Assista a Animes, Jogue Games e Compre Online — Zen Browser", "Vendo animes na Crunchyroll", ""},
	}
	for _, c := range casos {
		a, ok := montar(rs, c.exe, c.titulo, "")
		if !ok || a.Details != c.padrao || a.DetalhesVisto != c.visto {
			t.Errorf("%q: %q / visto %q (ok=%v); esperado %q / %q", c.titulo, a.Details, a.DetalhesVisto, ok, c.padrao, c.visto)
		}
		// com a opção desligada nada do que está sendo visto vai para o Discord
		if c.visto != "" && containsTexto(montarAtividade(&a), c.visto[strings.LastIndex(c.visto, " ")+1:]) {
			t.Errorf("%q: o nome vazou com a opção desligada", c.titulo)
		}
	}
}

func TestVistoDesligadoPorPadrao(t *testing.T) {
	pastaTemp(t)
	if carregarEstado().Visto {
		t.Error("Mostrar o que estou vendo deve vir desligado")
	}
}

// Achados do Revisor (títulos reais de twitch.tv e crunchyroll.com).
func TestVistoPaginasDeLista(t *testing.T) {
	_, rs, _ := carregarPadrao()
	casos := []struct{ exe, titulo, visto string }{
		{"zen", "Minecraft - Twitch — Zen Browser", "Na Twitch: Minecraft"}, // categoria: texto neutro, não "live de"
		{"zen", "Todas as categorias - Twitch — Zen Browser", ""},
		{"zen", "Animes e Filmes Mais Populares - Crunchyroll — Zen Browser", ""},
		{"zen", "Lista de Animes e Filmes - Crunchyroll — Zen Browser", ""},
		{"msedge", "Gaules - Twitch - Perfil 1 — Microsoft​ Edge", "Na Twitch: Gaules"},
		{"msedge", "JUJUTSU KAISEN em português brasileiro - Crunchyroll - Perfil 1 — Microsoft​ Edge", "Vendo JUJUTSU KAISEN"},
	}
	for _, c := range casos {
		if a, ok := montar(rs, c.exe, c.titulo, ""); !ok || a.DetalhesVisto != c.visto {
			t.Errorf("%q: visto %q (ok=%v), esperado %q", c.titulo, a.DetalhesVisto, ok, c.visto)
		}
	}
}
