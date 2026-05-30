package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"mundoinvest/internal/domain/apperr"
	"mundoinvest/internal/domain/entity"
	"mundoinvest/internal/domain/repository"
)

// clientColumns is the canonical projection shared by the single-row and list
// reads. valor_patrimonio is cast to float8 so it scans into a Go float64, and
// nullable columns are coalesced to empty strings.
const clientColumns = `id, nome, email, tipo_solicitacao, valor_patrimonio::double precision,
       status, COALESCE(prioridade, ''), COALESCE(pipefy_card_id, ''),
       created_at, updated_at`

// scanClient scans one row in the clientColumns order into c.
func scanClient(row pgx.Row, c *entity.Client) error {
	return row.Scan(
		&c.ID, &c.Nome, &c.Email, &c.TipoSolicitacao, &c.ValorPatrimonio,
		&c.Status, &c.Prioridade, &c.PipefyCardID,
		&c.CreatedAt, &c.UpdatedAt,
	)
}

// uniqueViolation is the PostgreSQL SQLSTATE for a unique constraint violation.
const uniqueViolation = "23505"

// isUniqueViolation reports whether err is a unique-constraint violation.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}

// ClientRepo is the pgx-backed implementation of repository.ClientRepository.
type ClientRepo struct {
	pool *pgxpool.Pool
}

// Ensure ClientRepo satisfies the domain interface at compile time.
var _ repository.ClientRepository = (*ClientRepo)(nil)

// NewClientRepo builds a ClientRepo over the given connection pool.
func NewClientRepo(pool *pgxpool.Pool) *ClientRepo {
	return &ClientRepo{pool: pool}
}

// Create inserts a new client and populates ID/timestamps from the database.
// A duplicate email surfaces as apperr.ErrConflict.
func (r *ClientRepo) Create(ctx context.Context, client *entity.Client) error {
	const query = `
INSERT INTO clients (nome, email, tipo_solicitacao, valor_patrimonio, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query,
		client.Nome, client.Email, client.TipoSolicitacao, client.ValorPatrimonio, client.Status,
	).Scan(&client.ID, &client.CreatedAt, &client.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("%w: client email %q already registered", apperr.ErrConflict, client.Email)
		}
		return fmt.Errorf("create client: %w", err)
	}
	return nil
}

// FindByEmail returns the client with the given email or apperr.ErrNotFound.
func (r *ClientRepo) FindByEmail(ctx context.Context, email string) (*entity.Client, error) {
	query := `SELECT ` + clientColumns + ` FROM clients WHERE email = $1`

	var c entity.Client
	if err := scanClient(r.pool.QueryRow(ctx, query, email), &c); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: client with email %q", apperr.ErrNotFound, email)
		}
		return nil, fmt.Errorf("find client by email: %w", err)
	}
	return &c, nil
}

// FindByID returns the client with the given id or apperr.ErrNotFound.
func (r *ClientRepo) FindByID(ctx context.Context, id int64) (*entity.Client, error) {
	query := `SELECT ` + clientColumns + ` FROM clients WHERE id = $1`

	var c entity.Client
	if err := scanClient(r.pool.QueryRow(ctx, query, id), &c); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: client id %d", apperr.ErrNotFound, id)
		}
		return nil, fmt.Errorf("find client by id: %w", err)
	}
	return &c, nil
}

// List returns clients matching the optional filters, ordered by id and paginated.
func (r *ClientRepo) List(ctx context.Context, filter repository.ClientFilter) ([]*entity.Client, error) {
	query := `SELECT ` + clientColumns + ` FROM clients`

	var conds []string
	var args []any
	if filter.Status != "" {
		args = append(args, filter.Status)
		conds = append(conds, fmt.Sprintf("status = $%d", len(args)))
	}
	if filter.Prioridade != "" {
		args = append(args, filter.Prioridade)
		conds = append(conds, fmt.Sprintf("prioridade = $%d", len(args)))
	}
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY id"

	args = append(args, filter.Limit)
	query += fmt.Sprintf(" LIMIT $%d", len(args))
	args = append(args, filter.Offset)
	query += fmt.Sprintf(" OFFSET $%d", len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list clients: %w", err)
	}
	defer rows.Close()

	clients := make([]*entity.Client, 0)
	for rows.Next() {
		var c entity.Client
		if err := scanClient(rows, &c); err != nil {
			return nil, fmt.Errorf("scan client: %w", err)
		}
		clients = append(clients, &c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate clients: %w", err)
	}
	return clients, nil
}

// UpdateStatusAndPriority sets the status and priority for the client identified
// by email. A missing client surfaces as apperr.ErrNotFound.
func (r *ClientRepo) UpdateStatusAndPriority(ctx context.Context, email string, status entity.ClientStatus, priority entity.ClientPriority) error {
	const query = `
UPDATE clients
SET status = $1, prioridade = $2, updated_at = NOW()
WHERE email = $3`

	tag, err := r.pool.Exec(ctx, query, status, priority, email)
	if err != nil {
		return fmt.Errorf("update client status/priority: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: client with email %q", apperr.ErrNotFound, email)
	}
	return nil
}

// UpdatePipefyCardID stores the Pipefy card id for the client identified by id.
func (r *ClientRepo) UpdatePipefyCardID(ctx context.Context, id int64, cardID string) error {
	const query = `UPDATE clients SET pipefy_card_id = $1, updated_at = NOW() WHERE id = $2`

	tag, err := r.pool.Exec(ctx, query, cardID, id)
	if err != nil {
		return fmt.Errorf("update pipefy card id: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: client id %d", apperr.ErrNotFound, id)
	}
	return nil
}

// UpdateProfile updates the editable fields (nome, tipo_solicitacao,
// valor_patrimonio) of the client identified by client.ID and refreshes the
// remaining fields from the database. A missing client surfaces as
// apperr.ErrNotFound.
func (r *ClientRepo) UpdateProfile(ctx context.Context, client *entity.Client) error {
	const query = `
UPDATE clients
SET nome = $1, tipo_solicitacao = $2, valor_patrimonio = $3, updated_at = NOW()
WHERE id = $4
RETURNING email, status, COALESCE(prioridade, ''), COALESCE(pipefy_card_id, ''), created_at, updated_at`

	err := r.pool.QueryRow(ctx, query,
		client.Nome, client.TipoSolicitacao, client.ValorPatrimonio, client.ID,
	).Scan(&client.Email, &client.Status, &client.Prioridade, &client.PipefyCardID, &client.CreatedAt, &client.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: client id %d", apperr.ErrNotFound, client.ID)
		}
		return fmt.Errorf("update client profile: %w", err)
	}
	return nil
}

// Delete removes the client identified by id. A missing client surfaces as
// apperr.ErrNotFound.
func (r *ClientRepo) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM clients WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete client: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: client id %d", apperr.ErrNotFound, id)
	}
	return nil
}
