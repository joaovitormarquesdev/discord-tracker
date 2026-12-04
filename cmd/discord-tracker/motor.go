package main

import (
	"strconv"
	"time"
)

const (
	intervalo    = 5 * time.Second  // checa as janelas
	minEntre     = 15 * time.Second // o Discord limita as atualizações
	apagarDepois = 30 * time.Second // sem nada para mostrar por tanto tempo: apaga o status
	esperaTroca  = 10 * time.Second // o novo app precisa ficar em foco por tanto tempo para trocar o status
	reenviarA    = 2 * time.Minute  // reenvia o mesmo status de tempos em tempos (se o Discord reiniciou, ele volta)
	minUrgente   = 2 * time.Second  // mesmo com pedido do usuário, não manda mais de uma atualização a cada 2 s
)

type acao int

const (
	nada    acao = iota
	enviar       // enviar a atividade devolvida
	apagar_      // apagar o status
)

// motor decide, a cada checagem, o que fazer com o Discord. Não conversa com o Discord nem com o Windows: só decide
// (por isso dá para testar com tempos inventados).
type motor struct {
	cron           cronometro
	enviado        string // chave da última atividade enviada ("" = nada no Discord)
	ultimoEnvio    time.Time
	foraDesde      time.Time // desde quando não há app para mostrar
	candidato      string    // app novo esperando ficar estável
	candidatoDesde time.Time
	hoje           map[string]time.Duration // tempo mostrado hoje, por app
	diaHoje        string
	ultimoTick     time.Time
	urgente        bool // o usuário mexeu no menu: a próxima mudança vai sem esperar
}

// contar soma ao "hoje" o tempo desde a última checagem em que havia status.
func (m *motor) contar(agora time.Time) {
	if dia := agora.Format("2006-01-02"); dia != m.diaHoje { // novo dia: zera o contador
		m.diaHoje, m.hoje = dia, map[string]time.Duration{}
	}
	if gap := agora.Sub(m.ultimoTick); m.enviado != "" && m.cron.atual != "" && !m.ultimoTick.IsZero() && gap > 0 && gap <= 2*intervalo {
		m.hoje[m.cron.atual] += gap // intervalos longos (PC suspenso) não contam
	}
	m.ultimoTick = agora
}

// parar: o status deve sumir já (pausa). Devolve true se havia algo no Discord para apagar.
func (m *motor) parar(agora time.Time) bool {
	tinha := m.enviado != ""
	m.cron.sair(agora)
	m.enviado, m.foraDesde, m.candidato = "", time.Time{}, ""
	m.urgente = false // o pedido do menu já foi atendido (status apagado); evita acordar a cada 2 s durante a pausa
	return tinha
}

// forcar: o usuário escolheu algo no menu; a próxima mudança de status vai logo (respeitando só minUrgente).
func (m *motor) forcar() { m.urgente = true }

// falhou: o envio deu erro; esquece o que foi enviado para tentar de novo.
func (m *motor) falhou() { m.enviado = "" }

// decidir: a é o app que deveria aparecer agora; ok=false se não há nenhum.
func (m *motor) decidir(agora time.Time, a activity, ok bool) (acao, activity) {
	urg := m.urgente
	if !ok { // nada para mostrar: depois de um tempo o status some
		m.urgente = false
		m.candidato = ""
		if m.enviado == "" {
			return nada, a
		}
		if m.foraDesde.IsZero() {
			m.foraDesde = agora
			if !urg { // pedido do menu (esconder app, trocar perfil): o status some já
				return nada, a
			}
		}
		if urg || agora.Sub(m.foraDesde) >= apagarDepois {
			m.cron.sair(m.foraDesde) // o app deixou de ser usado quando saiu da lista, não quando o status sumiu
			m.enviado, m.foraDesde = "", time.Time{}
			return apagar_, a
		}
		return nada, a
	}
	m.foraDesde = time.Time{}
	// Troca de app: espera o novo ficar em foco por esperaTroca (uma olhada rápida não derruba o status).
	if !urg && m.cron.atual != "" && m.enviado != "" && a.Name != m.cron.atual {
		if m.candidato != a.Name {
			m.candidato, m.candidatoDesde = a.Name, agora
		}
		if agora.Sub(m.candidatoDesde) < esperaTroca {
			return nada, a
		}
	} else {
		m.candidato = ""
	}
	chave := a.Name + "|" + a.Details + "|" + a.State + "|" + a.Link + "|" + strconv.Itoa(a.Tipo) + "|" + a.LargeImage
	desde := agora.Sub(m.ultimoEnvio)
	if chave == m.enviado && desde < reenviarA {
		m.urgente = false
		return nada, a
	}
	if chave != m.enviado && desde < minEntre && !(urg && desde >= minUrgente) {
		return nada, a
	}
	m.urgente = false
	a.Start = m.cron.entrar(a.Name, agora).Unix()
	m.enviado, m.ultimoEnvio, m.candidato = chave, agora, ""
	return enviar, a
}
