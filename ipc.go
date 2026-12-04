package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// activity é o que aparece no perfil. Textos vazios (ou com menos de 2 letras) são omitidos:
// o Discord recusa a atividade inteira se algum tiver menos de 2 caracteres.
type activity struct {
	Name                  string // título do status ("Jogando <Name>"); vazio = nome do app no Portal
	Details, State        string
	LargeImage, LargeText string
	Start                 int64  // segundos desde 1970; 0 = sem contador
	Botao, Link           string // botão clicável (aparece no perfil para os outros; precisa de https)
	SmallImage, SmallText string // ícone pequeno no canto do ícone grande
	Exibir                int    // o que aparece na lista de membros: 0 nome do app, 1 segunda linha, 2 primeira linha
}

// ipc fala o protocolo local do Discord (RPC por pipe): quadros de 8 bytes de cabeçalho + JSON.
type ipc struct {
	rw    io.ReadWriteCloser
	nonce int
}

func (c *ipc) close() { c.rw.Close() }

func (c *ipc) escrever(op uint32, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	buf := make([]byte, 8, 8+len(b))
	binary.LittleEndian.PutUint32(buf, op)
	binary.LittleEndian.PutUint32(buf[4:], uint32(len(b)))
	_, err = c.rw.Write(append(buf, b...))
	return err
}

func (c *ipc) ler() (op uint32, corpo []byte, err error) {
	h := make([]byte, 8)
	if _, err = io.ReadFull(c.rw, h); err != nil {
		return
	}
	op = binary.LittleEndian.Uint32(h)
	corpo = make([]byte, binary.LittleEndian.Uint32(h[4:]))
	_, err = io.ReadFull(c.rw, corpo)
	return
}

// conectar abre o pipe do Discord e faz o handshake com o Application ID.
func conectar(clientID string) (*ipc, error) {
	rw, err := abrirPipe()
	if err != nil {
		return nil, errors.New("Discord fechado?")
	}
	c := &ipc{rw: rw}
	if err := c.escrever(0, map[string]any{"v": 1, "client_id": clientID}); err != nil {
		c.close()
		return nil, err
	}
	if _, _, err := c.ler(); err != nil { // READY
		c.close()
		return nil, err
	}
	return c, nil
}

// definir envia a atividade; a == nil apaga o status.
func (c *ipc) definir(a *activity) error {
	args := map[string]any{"pid": os.Getpid()}
	if a != nil {
		act := map[string]any{}
		if len(a.Name) >= 2 {
			act["name"] = a.Name
		}
		if len(a.Details) >= 2 {
			act["details"] = a.Details
		}
		if len(a.State) >= 2 {
			act["state"] = a.State
		}
		assets := map[string]any{}
		if a.LargeImage != "" {
			assets["large_image"] = a.LargeImage
			if len(a.LargeText) >= 2 {
				assets["large_text"] = a.LargeText
			}
		}
		if a.SmallImage != "" {
			assets["small_image"] = a.SmallImage
			if len(a.SmallText) >= 2 {
				assets["small_text"] = a.SmallText
			}
		}
		if len(assets) > 0 {
			act["assets"] = assets
		}
		if a.Botao != "" && len(a.Botao) >= 2 && strings.HasPrefix(a.Link, "https://") {
			act["buttons"] = []map[string]string{{"label": a.Botao, "url": a.Link}}
		}
		if a.Exibir > 0 {
			act["status_display_type"] = a.Exibir
		}
		if a.Start > 0 {
			act["timestamps"] = map[string]any{"start": a.Start}
		}
		args["activity"] = act
	}
	c.nonce++
	n := strconv.Itoa(c.nonce)
	if err := c.escrever(1, map[string]any{"cmd": "SET_ACTIVITY", "args": args, "nonce": n}); err != nil {
		return err
	}
	for {
		op, corpo, err := c.ler()
		if err != nil {
			return err
		}
		if op == 3 { // ping: responde com pong
			c.rw.Write(append(append([]byte{4, 0, 0, 0}, byte(len(corpo)), 0, 0, 0), corpo...))
			continue
		}
		var r struct {
			Evt  string `json:"evt"`
			Data struct {
				Message string `json:"message"`
			} `json:"data"`
		}
		json.Unmarshal(corpo, &r)
		if r.Evt == "ERROR" {
			return fmt.Errorf("Discord recusou: %s", r.Data.Message)
		}
		return nil
	}
}
