package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func exesDasRegras() []string {
	vistos := map[string]bool{}
	var out []string
	for _, r := range padrao {
		for _, e := range strings.Split(r.Exe, ",") {
			if e != "" && !vistos[e] {
				vistos[e] = true
				out = append(out, e)
			}
		}
	}
	sort.Strings(out)
	return append(out, "programa-desconhecido", "")
}

// Toda regra padrão tem nome, ícone https, exe em minúsculas e textos que cabem no Discord.
func TestRegrasPadraoBemFormadas(t *testing.T) {
	valores := map[string]string{"projeto": "dono/repositorio", "num": "123", "linguagem": "Go"}
	for _, r := range padrao {
		if r.Nome == "" {
			t.Errorf("regra sem nome: %+v", r)
		}
		if !strings.HasPrefix(r.Icone, "https://") {
			t.Errorf("%s: ícone precisa ser https (%q)", r.Nome, r.Icone)
		}
		if r.IconeP != "" && !strings.HasPrefix(r.IconeP, "https://") {
			t.Errorf("%s: ícone pequeno precisa ser https", r.Nome)
		}
		if r.Exe != strings.ToLower(r.Exe) || strings.Contains(r.Exe, ".exe") || strings.Contains(r.Exe, ", ") {
			t.Errorf("%s: exe deve ser minúsculo, sem .exe e sem espaço depois da vírgula (%q)", r.Nome, r.Exe)
		}
		if r.Titulo != strings.ToLower(r.Titulo) {
			t.Errorf("%s: titulo deve ser minúsculo (%q)", r.Nome, r.Titulo)
		}
		if r.Tipo != "" && tipoDe(r.Tipo) == 0 && r.Tipo != "jogando" {
			t.Errorf("%s: tipo desconhecido %q", r.Nome, r.Tipo)
		}
		for _, tpl := range []string{r.Detalhes, r.Estado} {
			if tpl == "" {
				continue
			}
			if n := utf8.RuneCountInString(expandir(tpl, r.Nome, valores)); n < 2 || n > maxTexto {
				t.Errorf("%s: texto %q fica com %d caracteres", r.Nome, tpl, n)
			}
		}
		if (r.Botao == "") != (r.Link == "") {
			t.Errorf("%s: botao e link vão juntos", r.Nome)
		}
		if r.Link != "" && !strings.HasPrefix(r.Link, "https://") {
			t.Errorf("%s: link do botão precisa ser https", r.Nome)
		}
	}
}

// Regra simples (só programa) tem que ser alcançada: nenhuma regra anterior pode engolir o programa dela.
func TestRegraSimplesNaoEhEngolida(t *testing.T) {
	_, rs, _ := carregarPadrao()
	for _, r := range padrao {
		if r.Exe == "" || r.Titulo != "" || r.Regex != "" {
			continue
		}
		for _, exe := range strings.Split(r.Exe, ",") {
			a, ok := montar(rs, exe, "Janela qualquer", "")
			if !ok || a.Name != r.Nome {
				t.Errorf("programa %q devia virar %q, virou %q (ok=%v): alguma regra anterior o engole", exe, r.Nome, a.Name, ok)
			}
		}
	}
}

// Nenhum nome de app se repete com ícones diferentes na mesma regra de programa: o menu agrupa por nome.
func TestNomesIguaisTemOMesmoIcone(t *testing.T) {
	icone := map[string]string{}
	for _, r := range padrao {
		if r.Tipo == "" && strings.Contains(r.Icone, "command-line") {
			continue
		}
		if i, ok := icone[r.Nome]; ok && i != r.Icone && r.Nome != "Terminal" {
			t.Errorf("%s tem dois ícones: %s e %s", r.Nome, i, r.Icone)
		}
		icone[r.Nome] = r.Icone
	}
}

func TestIconesDeLinguagemTemLinguagem(t *testing.T) {
	existe := map[string]bool{}
	for _, l := range linguagens {
		existe[l] = true
	}
	for l := range iconeLinguagem {
		if !existe[l] {
			t.Errorf("iconeLinguagem tem %q, que nenhuma extensão produz", l)
		}
	}
}

// Títulos esquisitos não derrubam nada e o que sai respeita os limites do Discord.
func TestTitulosEsquisitos(t *testing.T) {
	_, rs, _ := carregarPadrao()
	titulos := []string{"", " ", "\x00", "\xff\xfe invalido", "😀😀😀", strings.Repeat("a", 200000), strings.Repeat("(", 5000),
		"main.go - " + strings.Repeat("ã", 500) + " - Visual Studio Code", "· " + strings.Repeat("x/y", 300) + " · GitHub",
		"\n\r\t", "# 12 · Pull Request #99999999999999999999 ·"}
	ini := time.Now()
	for _, exe := range exesDasRegras() {
		for _, tit := range titulos {
			a, ok := montar(rs, exe, tit, "")
			if !ok {
				continue
			}
			m := montarAtividade(&a)
			if _, err := json.Marshal(m); err != nil {
				t.Fatalf("%s | %.20q: JSON inválido: %v", exe, tit, err)
			}
			for _, k := range []string{"details", "state", "name"} {
				if s, _ := m[k].(string); s != "" && (utf8.RuneCountInString(s) < 2 || utf8.RuneCountInString(s) > maxTexto || !utf8.ValidString(s)) {
					t.Errorf("%s | %.20q: %s inválido (%d caracteres)", exe, tit, k, utf8.RuneCountInString(s))
				}
			}
			if a.Details == "" {
				t.Errorf("%s | %.20q: sem detalhes", exe, tit)
			}
		}
	}
	if d := time.Since(ini); d > 20*time.Second {
		t.Errorf("lento demais com títulos enormes: %v", d)
	}
}

// Privacidade: um título que não casa com os padrões de extração nunca aparece no que vai para o Discord.
func TestTituloNaoVaza(t *testing.T) {
	_, rs, _ := carregarPadrao()
	comProjeto := map[string]bool{} // editores e IDEs mandam o nome do projeto de propósito
	for _, r := range padrao {
		if r.Projeto != "" && r.Nome != "GitHub" {
			for _, e := range strings.Split(r.Exe, ",") {
				comProjeto[e] = true
			}
		}
	}
	segredo := "SEGREDO123"
	for _, exe := range exesDasRegras() {
		if comProjeto[exe] {
			continue
		}
		for _, tit := range []string{segredo, segredo + " - Prime Video", "Meet - " + segredo, segredo + " | LinkedIn", segredo + " / X",
			segredo + " - YouTube", "Reunião " + segredo + " - Zoom", segredo + " - Slack", segredo + ".psd @ 50%"} {
			a, ok := montar(rs, exe, tit, "")
			if !ok {
				continue
			}
			tudo := strings.Join([]string{a.Name, a.Details, a.State, a.LargeText, a.SmallText, a.Botao, a.Link}, "|")
			if strings.Contains(tudo, segredo) {
				t.Errorf("%s | %q vazou: %+v", exe, tit, a)
			}
		}
	}
}

// Regra do usuário vem antes da padrão e uma regra com regex quebrada é ignorada sem derrubar o resto.
func TestRegraDoUsuario(t *testing.T) {
	d := pastaTemp(t)
	os.WriteFile(d+"/config.json", []byte(`{"client_id":"1","regras":[
		{"exe":"code","nome":"Meu Code","detalhes":"Codando"},
		{"exe":"x","nome":"Quebrada","regex":"("},
		{"exe":"figma","nome":"Figma 2","projeto":"(["}]}`), 0o644)
	_, rs, err := carregar()
	if err != nil {
		t.Fatal(err)
	}
	if a, _ := montar(rs, "code", "a.go - p - Visual Studio Code", ""); a.Name != "Meu Code" {
		t.Errorf("a regra do usuário devia vencer: %q", a.Name)
	}
	for _, r := range rs {
		if r.Nome == "Quebrada" || r.Nome == "Figma 2" {
			t.Errorf("regra inválida não foi descartada: %s", r.Nome)
		}
	}
	if a, ok := montar(rs, "obsidian", "x", ""); !ok || a.Name != "Obsidian" {
		t.Error("as regras padrão têm que continuar funcionando")
	}
}

func TestConfigQuebradaNaoPerdeAsPadrao(t *testing.T) {
	d := pastaTemp(t)
	os.WriteFile(d+"/config.json", []byte(`{"client_id": `), 0o644)
	_, rs, err := carregar()
	if err == nil || len(rs) == 0 {
		t.Errorf("JSON quebrado devia dar erro mas manter as regras padrão (err=%v, regras=%d)", err, len(rs))
	}
}

// Simula 8 horas de trocas aleatórias de janela e confere as promessas do motor.
func TestMotorSimulado(t *testing.T) {
	apps := []string{"VS Code", "GitHub", "Obsidian", "YouTube", "Slack"}
	for semente := int64(1); semente <= 30; semente++ {
		rng := rand.New(rand.NewSource(semente))
		var m motor
		agora := time.Date(2026, 1, 5, 9, 0, 0, 0, time.Local)
		fim := agora.Add(8 * time.Hour)
		var ultimoEnvio time.Time
		var ultimaChave string
		atual, desde := "", agora // app em foco e desde quando
		for ; agora.Before(fim); agora = agora.Add(intervalo) {
			if rng.Intn(6) == 0 { // às vezes troca de janela (ou sai da lista)
				novo := apps[rng.Intn(len(apps))]
				if rng.Intn(5) == 0 {
					novo = ""
				}
				if novo != atual {
					atual, desde = novo, agora
				}
			}
			m.contar(agora)
			ok := atual != ""
			acao, a := m.decidir(agora, activity{Name: atual, Details: "Usando " + atual}, ok)
			switch acao {
			case enviar:
				if !ok {
					t.Fatalf("semente %d: enviou sem app", semente)
				}
				if a.Name != atual || a.Start <= 0 || a.Start > agora.Unix() {
					t.Fatalf("semente %d: atividade errada %+v", semente, a)
				}
				if a.Name != ultimaChave && !ultimoEnvio.IsZero() && agora.Sub(ultimoEnvio) < minEntre {
					t.Fatalf("semente %d: duas trocas com %v de intervalo", semente, agora.Sub(ultimoEnvio))
				}
				if ultimaChave != "" && a.Name != ultimaChave && agora.Sub(desde) < esperaTroca {
					t.Fatalf("semente %d: trocou para %s após %v em foco", semente, a.Name, agora.Sub(desde))
				}
				ultimoEnvio, ultimaChave = agora, a.Name
			case apagar_:
				if ultimaChave == "" {
					t.Fatalf("semente %d: apagou sem ter enviado", semente)
				}
				ultimaChave = ""
			}
		}
		var total time.Duration
		for _, d := range m.hoje {
			total += d
		}
		if total > 8*time.Hour+time.Minute { // pode virar o dia: o contador é por dia
			t.Errorf("semente %d: hoje (%v) maior que o tempo simulado", semente, total)
		}
	}
}

// Confere na internet se todo ícone existe. Só roda com DT_TEST_REDE=1 (não vai no CI).
func TestIconesExistem(t *testing.T) {
	if os.Getenv("DT_TEST_REDE") != "1" {
		t.Skip("defina DT_TEST_REDE=1 para checar os ícones na internet")
	}
	urls := map[string]string{}
	for _, r := range padrao {
		urls[r.Icone] = r.Nome
		if r.IconeP != "" {
			urls[r.IconeP] = r.Nome
		}
	}
	for _, i := range iconeLinguagem {
		urls[icon8+"color/512/"+i+".png"] = "linguagem " + i
	}
	cli := &http.Client{Timeout: 20 * time.Second}
	for u, nome := range urls {
		resp, err := cli.Get(u)
		if err != nil {
			t.Errorf("%s (%s): %v", nome, u, err)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/") {
			t.Errorf("%s (%s): HTTP %d %s", nome, u, resp.StatusCode, resp.Header.Get("Content-Type"))
		}
	}
}

func FuzzMontar(f *testing.F) {
	for _, s := range []string{"", "a.go - p - Visual Studio Code", "x · dono/repo · GitHub", "(3) Home / X", "Meet - abc"} {
		f.Add("code", s)
		f.Add("chrome", s)
	}
	_, rs, _ := carregarPadrao()
	f.Fuzz(func(t *testing.T, exe, titulo string) {
		a, ok := montar(rs, exe, titulo, "")
		if ok {
			m := montarAtividade(&a)
			if _, err := json.Marshal(m); err != nil {
				t.Fatal(err)
			}
		}
	})
}

// Quanto custa decidir o status de uma janela (o programa faz isso a cada 5 s).
func BenchmarkMontar(b *testing.B) {
	_, rs, _ := carregarPadrao()
	titulos := []struct{ exe, t string }{
		{"code", "main.go - meu-projeto - Visual Studio Code"}, {"zen", "Revisando · Pull Request #12 · dono/repo · GitHub"},
		{"zen", "Receita de bolo - Google"}, {"explorer", "Documentos"}, {"chrome", "Filme | Prime Video"},
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		t := titulos[i%len(titulos)]
		montar(rs, t.exe, t.t, "")
	}
}

func BenchmarkDecidir(b *testing.B) {
	var m motor
	agora := time.Now()
	a := activity{Name: "VS Code", Details: "Escrevendo Go"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		agora = agora.Add(intervalo)
		m.contar(agora)
		m.decidir(agora, a, true)
	}
}

// Cada app usa o verbo do cartão que combina: vídeo = Assistindo, música/reunião = Ouvindo, o resto = Jogando.
func TestTiposDosApps(t *testing.T) {
	_, rs, _ := carregarPadrao()
	casos := []struct {
		exe, titulo string
		tipo        int
	}{
		{"zen", "Vídeo - YouTube", 3}, {"zen", "Filme | Prime Video", 3}, {"zen", "Disney+ | Filme", 3}, {"zen", "Anime - Crunchyroll", 3},
		{"zen", "Série - Netflix", 3}, {"zen", "streamer - Twitch", 3}, {"zen", "Home / X", 3},
		{"spotify", "Música", 2}, {"zoom", "Zoom Meeting", 2}, {"zen", "Meet - abc-defg-hij", 2},
		{"code", "a.go - p - Visual Studio Code", 0}, {"slack", "geral - Slack", 0}, {"photoshop", "x.psd", 0}, {"obsidian", "Notas", 0},
	}
	for _, c := range casos {
		if a, ok := montar(rs, c.exe, c.titulo, ""); !ok || a.Tipo != c.tipo {
			t.Errorf("%s | %q: tipo %d (ok=%v), esperado %d", c.exe, c.titulo, a.Tipo, ok, c.tipo)
		}
	}
	// só existem 4 verbos válidos no Discord para este tipo de status
	for _, r := range padrao {
		if v := tipoDe(r.Tipo); v != 0 && v != 2 && v != 3 && v != 5 {
			t.Errorf("%s: tipo inválido %d", r.Nome, v)
		}
	}
}

func TestTiposDoStatusManual(t *testing.T) {
	esperado := map[string]int{"Estudando": 3, "Em reunião": 2, "Focado": 5, "Fazendo uma pausa": 0, "Texto meu": 0}
	for txt, tipo := range esperado {
		a := atividadeManual(txt)
		if a.Tipo != tipo {
			t.Errorf("%q: tipo %d, esperado %d", txt, a.Tipo, tipo)
		}
		if m := montarAtividade(&a); tipo > 0 && m["type"] != tipo {
			t.Errorf("%q: o tipo não chegou no JSON: %v", txt, m["type"])
		}
	}
}
