package usecase

import (
	"time"

	"mundoinvest/internal/domain/entity"
)

// ClientView is the read representation of a client returned by the read
// endpoints (GET list / GET by id / PUT response).
type ClientView struct {
	ID              int64     `json:"id"`
	Nome            string    `json:"nome"`
	Email           string    `json:"email"`
	TipoSolicitacao string    `json:"tipo_solicitacao"`
	ValorPatrimonio float64   `json:"valor_patrimonio"`
	Status          string    `json:"status"`
	Prioridade      string    `json:"prioridade"`
	PipefyCardID    string    `json:"pipefy_card_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// newClientView maps a domain entity to its read representation.
func newClientView(c *entity.Client) ClientView {
	return ClientView{
		ID:              c.ID,
		Nome:            c.Nome,
		Email:           c.Email,
		TipoSolicitacao: c.TipoSolicitacao,
		ValorPatrimonio: c.ValorPatrimonio,
		Status:          string(c.Status),
		Prioridade:      string(c.Prioridade),
		PipefyCardID:    c.PipefyCardID,
		CreatedAt:       c.CreatedAt,
		UpdatedAt:       c.UpdatedAt,
	}
}
