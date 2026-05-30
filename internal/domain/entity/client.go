package entity

import "time"

// ClientStatus is the lifecycle state of a client request.
type ClientStatus string

// ClientPriority is the priority bucket derived from the client's net worth.
type ClientPriority string

const (
	// StatusAguardando is the initial status assigned on creation.
	StatusAguardando ClientStatus = "Aguardando Análise"
	// StatusProcessado is set after the webhook processes the client.
	StatusProcessado ClientStatus = "Processado"

	// PrioridadeAlta is assigned when net worth reaches PatrimonioLimite.
	PrioridadeAlta ClientPriority = "prioridade_alta"
	// PrioridadeNormal is assigned below PatrimonioLimite.
	PrioridadeNormal ClientPriority = "prioridade_normal"

	// PatrimonioLimite is the net-worth threshold (inclusive) for high priority.
	PatrimonioLimite float64 = 200_000
)

// Client represents an investor client and its invested net worth.
type Client struct {
	ID              int64
	Nome            string
	Email           string
	TipoSolicitacao string
	ValorPatrimonio float64
	Status          ClientStatus
	Prioridade      ClientPriority
	PipefyCardID    string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// CalculatePriority applies the core business rule: a net worth greater than or
// equal to PatrimonioLimite yields high priority, otherwise normal priority.
// This rule lives in the domain and must not be duplicated in use cases/handlers.
func (c *Client) CalculatePriority() ClientPriority {
	if c.ValorPatrimonio >= PatrimonioLimite {
		return PrioridadeAlta
	}
	return PrioridadeNormal
}
