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
