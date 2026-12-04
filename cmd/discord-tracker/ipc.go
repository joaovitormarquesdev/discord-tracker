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
	"time"
	"unicode/utf8"
)

var prazoDiscord = 5 * time.Second // se o Discord não responder em tanto tempo, a conexão é derrubada

const (
	maxQuadro = 1 << 20 // tamanho máximo aceito de uma mensagem do Discord
	maxTexto  = 128     // limite do Discord para cada linha de texto
)

// activity é o que aparece no perfil. Textos vazios (ou com menos de 2 caracteres) são omitidos:
// o Discord recusa a atividade inteira se algum tiver menos de 2 caracteres.
type activity struct {
	Name                  string // título do status ("Jogando <Name>"); vazio = nome do app no Portal
	Details, State        string
	LargeImage, LargeText string
	Start                 int64  // segundos desde 1970; 0 = sem contador
	Botao, Link           string // botão clicável (aparece no perfil para os outros; precisa de https)
	SmallImage, SmallText string // ícone pequeno no canto do ícone grande
	Exibir                int    // o que aparece na lista de membros: 0 nome do app, 1 segunda linha, 2 primeira linha
	Tipo                  int    // 0 jogando, 2 ouvindo, 3 assistindo, 5 competindo
	DetalhesVisto         string // 1ª linha com o que está vendo; só substitui Details com "Mostrar o que estou vendo" ligado (não é enviado)
}

// ipc fala o protocolo local do Discord (RPC por pipe): quadros de 8 bytes de cabeçalho + JSON.
type ipc struct {
	rw    io.ReadWriteCloser
	nonce int
}

func (c *ipc) close() { c.rw.Close() }

// comPrazo roda f; se passar de prazoDiscord, fecha a conexão (o que destrava f) e devolve erro.
func (c *ipc) comPrazo(f func() error) error {
	feito := make(chan error, 1)
	go func() { feito <- f() }()
	select {
	case err := <-feito:
		return err
	case <-time.After(prazoDiscord):
		c.rw.Close()
		return errors.New("Discord não respondeu")
	}
}

func (c *ipc) escrever(op uint32, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.escreverBytes(op, b)
}

func (c *ipc) escreverBytes(op uint32, b []byte) error {
	buf := make([]byte, 8, 8+len(b))
	binary.LittleEndian.PutUint32(buf, op)
	binary.LittleEndian.PutUint32(buf[4:], uint32(len(b)))
	_, err := c.rw.Write(append(buf, b...))
	return err
}

func (c *ipc) ler() (op uint32, corpo []byte, err error) {
	h := make([]byte, 8)
	if _, err = io.ReadFull(c.rw, h); err != nil {
		return
	}
	op = binary.LittleEndian.Uint32(h)
	n := binary.LittleEndian.Uint32(h[4:])
	if n > maxQuadro {
		return 0, nil, fmt.Errorf("mensagem grande demais do Discord (%d bytes)", n)
	}
	corpo = make([]byte, n)
	_, err = io.ReadFull(c.rw, corpo)
	return
}

// conectar abre o pipe do Discord e faz o handshake com o Application ID.
func conectar(clientID string) (*ipc, error) {
	rw, err := abrirPipe()
	if err != nil {
		return nil, errors.New("Discord fechado?")
	}
	return conectarEm(rw, clientID)
}

func conectarEm(rw io.ReadWriteCloser, clientID string) (*ipc, error) {
	c := &ipc{rw: rw}
	err := c.comPrazo(func() error {
		if err := c.escrever(0, map[string]any{"v": 1, "client_id": clientID}); err != nil {
			return err
		}
		op, corpo, err := c.ler() // READY
		if err != nil {
			return err
		}
		var r struct {
			Evt     string `json:"evt"`
			Message string `json:"message"`
			Data    struct {
				Message string `json:"message"`
			} `json:"data"`
		}
		json.Unmarshal(corpo, &r)
		if op == 2 || r.Evt == "ERROR" { // o Discord fecha a conexão com ID inválido
			msg := r.Message
			if msg == "" {
				msg = r.Data.Message
			}
			return fmt.Errorf("Application ID recusado pelo Discord (%s)", msg)
		}
		return nil
	})
	if err != nil {
		c.close()
		return nil, err
	}
	return c, nil
}

// texto limita a maxTexto caracteres e devolve "" se sobrar menos de 2 (o Discord recusa).
func texto(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxTexto {
		s = string([]rune(s)[:maxTexto-1]) + "…"
	}
	if utf8.RuneCountInString(s) < 2 {
		return ""
	}
	return s
}

// montarAtividade monta o JSON de SET_ACTIVITY (separado de definir para poder ser testado).
func montarAtividade(a *activity) map[string]any {
	act := map[string]any{}
	if a.Tipo > 0 {
		act["type"] = a.Tipo
	}
	if t := texto(a.Name); t != "" {
		act["name"] = t
	}
	if t := texto(a.Details); t != "" {
		act["details"] = t
	}
	if t := texto(a.State); t != "" {
		act["state"] = t
	}
	assets := map[string]any{}
	if a.LargeImage != "" {
		assets["large_image"] = a.LargeImage
		if t := texto(a.LargeText); t != "" {
			assets["large_text"] = t
		}
	}
	if a.SmallImage != "" {
		assets["small_image"] = a.SmallImage
		if t := texto(a.SmallText); t != "" {
			assets["small_text"] = t
		}
	}
	if len(assets) > 0 {
		act["assets"] = assets
	}
	if b := texto(a.Botao); b != "" && strings.HasPrefix(a.Link, "https://") && len(a.Link) <= 512 {
		if len([]rune(b)) > 32 {
			b = string([]rune(b)[:32])
		}
		act["buttons"] = []map[string]string{{"label": b, "url": a.Link}}
	}
	if a.Exibir > 0 {
		act["status_display_type"] = a.Exibir
	}
	if a.Start > 0 {
		act["timestamps"] = map[string]any{"start": a.Start}
	}
	return act
}

// definir envia a atividade; a == nil apaga o status.
func (c *ipc) definir(a *activity) error {
	args := map[string]any{"pid": os.Getpid()}
	if a != nil {
		args["activity"] = montarAtividade(a)
	}
	c.nonce++
	n := strconv.Itoa(c.nonce)
	return c.comPrazo(func() error {
		if err := c.escrever(1, map[string]any{"cmd": "SET_ACTIVITY", "args": args, "nonce": n}); err != nil {
			return err
		}
		for {
			op, corpo, err := c.ler()
			if err != nil {
				return err
			}
			if op == 3 { // ping: responde com pong (mesmo conteúdo)
				if err := c.escreverBytes(4, corpo); err != nil {
					return err
				}
				continue
			}
			if op == 2 { // o Discord fechou a conexão: não é resposta ao pedido
				return errors.New("o Discord fechou a conexão")
			}
			var r struct {
				Cmd   string `json:"cmd"`
				Evt   string `json:"evt"`
				Nonce string `json:"nonce"`
				Data  struct {
					Message string `json:"message"`
				} `json:"data"`
			}
			json.Unmarshal(corpo, &r)
			if r.Cmd == "DISPATCH" || (r.Nonce != "" && r.Nonce != n) { // evento avulso ou resposta de outro pedido: espera a nossa
				continue
			}
			if r.Evt == "ERROR" {
				return fmt.Errorf("Discord recusou: %s", r.Data.Message)
			}
			return nil
		}
	})
}
