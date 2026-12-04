package main

import "testing"

// "Mostrar o que estou vendo": títulos reais lidos no Zen em 2026-12-04.
func TestVisto(t *testing.T) {
	_, rs, _ := carregarPadrao()
	casos := []struct{ exe, titulo, padrao, visto string }{
		{"zen", "Gaules - Twitch — Zen Browser", "Vendo lives", "Vendo a live de Gaules"},
		{"zen", "casimito - Twitch — Zen Browser", "Vendo lives", "Vendo a live de casimito"},
		{"chrome", "(3) Gaules - Twitch - Google Chrome", "Vendo lives", "Vendo a live de Gaules"},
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
		if c.visto != "" && containsTexto(montarAtividade(&a), c.visto[len("Vendo "):]) {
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
