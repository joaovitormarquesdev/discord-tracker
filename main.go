// discord-tracker: mostra no Discord o programa de desenvolvimento que você está usando.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/hugolgst/rich-go/client"
)

func main() {
	id := os.Getenv("DISCORD_TRACKER_CLIENT_ID")
	if id == "" {
		fmt.Fprintln(os.Stderr, "defina DISCORD_TRACKER_CLIENT_ID (Application ID do Discord Developer Portal)")
		os.Exit(1)
	}
	if err := client.Login(id); err != nil {
		fmt.Fprintln(os.Stderr, "não conectou ao Discord (ele está aberto?):", err)
		os.Exit(1)
	}
	defer client.Logout()

	var atual string
	var inicio time.Time
	for {
		exe, titulo := janelaAtiva()
		if r, ok := casar(exe, titulo); ok && r.nome != atual {
			if inicio.IsZero() {
				inicio = time.Now()
			}
			err := client.SetActivity(client.Activity{
				Details:    "Usando " + r.nome,
				LargeImage: r.icone,
				LargeText:  r.nome,
				Timestamps: &client.Timestamps{Start: &inicio},
			})
			if err != nil {
				fmt.Fprintln(os.Stderr, "erro ao atualizar:", err)
			} else {
				fmt.Println("status:", r.nome)
				atual = r.nome
			}
		}
		// Programa fora da lista (navegador, jogos...): não troca nem apaga o status. Privacidade: nada é enviado sobre eles.
		time.Sleep(5 * time.Second)
	}
}
