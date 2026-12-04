package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const portalURL = "https://discord.com/developers/applications"

var reID = regexp.MustCompile(`^\d{17,20}$`)

// idValido: um Application ID do Discord tem de 17 a 20 números.
func idValido(s string) bool { return reID.MatchString(strings.TrimSpace(s)) }

// gravarClientID põe o client_id no config.json sem perder o resto do arquivo.
// Se o arquivo existir mas estiver quebrado, não mexe nele.
func gravarClientID(caminho, id string) error {
	id = strings.TrimSpace(id)
	if !idValido(id) {
		return errors.New("Application ID inválido")
	}
	cfg := map[string]any{}
	if b, err := os.ReadFile(caminho); err == nil {
		if err := json.Unmarshal(b, &cfg); err != nil {
			return errors.New("o config.json está com erro de formatação; corrija ou apague o arquivo")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	cfg["client_id"] = id
	if _, ok := cfg["desativados"]; !ok {
		cfg["desativados"] = []string{}
	}
	if _, ok := cfg["regras"]; !ok {
		cfg["regras"] = []any{}
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		return err
	}
	return os.WriteFile(caminho, append(b, '\n'), 0o644)
}

const textoBoasVindas = "Bem-vindo ao Discord Tracker!\n\n" +
	"Falta só um passo: criar o seu aplicativo no Discord (é rápido e gratuito).\n\n" +
	"1. Clique em OK: o Discord Developer Portal vai abrir no navegador.\n" +
	"2. Clique em \"New Application\", escolha um nome e confirme.\n" +
	"3. Na página \"General Information\", copie o APPLICATION ID.\n" +
	"4. Clique com o botão direito no ícone do Discord Tracker (bandeja, perto do relógio) e em \"Colar Application ID\"."

// nomeDoExe transforma "obs-studio.exe" em "Obs Studio" (nome sugerido para um app novo).
func nomeDoExe(exe string) string {
	s := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(exe)), ".exe")
	partes := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' || r == ' ' || r == '.' })
	for i, p := range partes {
		partes[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(partes, " ")
}

// gravarRegra acrescenta uma regra simples ("Usando <nome>") ao config.json, sem perder o resto.
// Devolve false se já existe uma regra sua para esse programa.
func gravarRegra(caminho, exe, nome string) (bool, error) {
	exe = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(exe), ".exe"))
	if exe == "" || strings.TrimSpace(nome) == "" {
		return false, errors.New("programa ou nome vazio")
	}
	cfg := map[string]any{}
	if b, err := os.ReadFile(caminho); err == nil {
		if err := json.Unmarshal(b, &cfg); err != nil {
			return false, errors.New("o config.json está com erro de formatação; corrija ou apague o arquivo")
		}
	} else if !os.IsNotExist(err) {
		return false, err
	}
	regras, _ := cfg["regras"].([]any)
	for _, r := range regras {
		if m, ok := r.(map[string]any); ok {
			if e, _ := m["exe"].(string); strings.EqualFold(e, exe) {
				return false, nil
			}
		}
	}
	cfg["regras"] = append(regras, map[string]any{"exe": exe, "nome": nome, "detalhes": "Usando {nome}"})
	if _, ok := cfg["client_id"]; !ok {
		cfg["client_id"] = ""
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(caminho, append(b, '\n'), 0o644)
}

// presetsManuais: textos prontos do "Status manual" (os da config vêm depois, sem repetir).
func presetsManuais(extra []string) []string {
	out := []string{"Estudando", "Em reunião", "Focado", "Fazendo uma pausa"}
	vistos := map[string]bool{}
	for _, p := range out {
		vistos[strings.ToLower(p)] = true
	}
	for _, p := range extra {
		if p = textoManual(p); p != "" && !vistos[strings.ToLower(p)] {
			vistos[strings.ToLower(p)] = true
			out = append(out, p)
		}
	}
	return out
}

// textoManual limpa um texto para o status manual: 1ª linha, até 60 caracteres, mínimo 2 ("" se não servir).
func textoManual(s string) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) > 60 {
		s = strings.TrimSpace(string(r[:60]))
	}
	if len([]rune(s)) < 2 {
		return ""
	}
	return s
}

// iconesManuais: cada texto pronto do status manual tem seu ícone (hospedado em docs/icones).
var iconesManuais = map[string]string{
	"estudando": "manual-estudando.png", "em reunião": "manual-reuniao.png",
	"focado": "manual-focado.png", "fazendo uma pausa": "manual-pausa.png",
}

// atividadeManual monta o status manual: o texto, o ícone dele (ou o logo, se for um texto seu) e um botão
// que leva ao projeto para quem quiser instalar (o botão some com "sem_botoes").
func atividadeManual(texto string) activity {
	icone := logoURL
	if f, ok := iconesManuais[strings.ToLower(texto)]; ok {
		icone = raw + "icones/" + f
	}
	return activity{Name: "Discord Tracker", Details: texto, LargeImage: icone, LargeText: "Discord Tracker",
		Botao: "Conhecer o Discord Tracker", Link: repoURL, Tipo: tiposManuais[strings.ToLower(texto)]}
}

// tiposManuais: o verbo do cartão que mais combina com cada texto pronto (o Discord só tem Jogando, Ouvindo,
// Assistindo e Competindo). Quem não está aqui (texto próprio, "Fazendo uma pausa") fica em Jogando.
var tiposManuais = map[string]int{
	"estudando":  3, // Assistindo: aulas, leitura
	"em reunião": 2, // Ouvindo: a conversa da chamada
	"focado":     5, // Competindo: contra as distrações
}
