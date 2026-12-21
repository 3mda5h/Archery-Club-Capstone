package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore keeps officer logins in the admin_token table, so they
// survive restarts and are shared by every copy of the server.
type PostgresStore struct {
	db *pgxpool.Pool
}

// NewPostgresStore returns a Store backed by the given connection pool.
func NewPostgresStore(db *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{db: db}
}

// Compile-time check: this fails to build if PostgresStore stops
// satisfying the Store interface.
var _ Store = (*PostgresStore)(nil)

func (p *PostgresStore) SaveAdminToken(ctx context.Context, t AdminToken) error {
	// Housekeeping: expired rows are already refused by RequireAdmin, but
	// without this they'd pile up forever.
	if _, err := p.db.Exec(ctx, `DELETE FROM admin_token WHERE expires_at < now()`); err != nil {
		return err
	}
	_, err := p.db.Exec(ctx, `
		INSERT INTO admin_token (token_hash, expires_at) VALUES ($1, $2)
		ON CONFLICT (token_hash) DO UPDATE SET expires_at = EXCLUDED.expires_at`,
		t.Hash, t.ExpiresAt)
	return err
}

func (p *PostgresStore) GetAdminToken(ctx context.Context, hash string) (AdminToken, error) {
	var t AdminToken
	err := p.db.QueryRow(ctx,
		`SELECT token_hash, expires_at FROM admin_token WHERE token_hash = $1`,
		hash).Scan(&t.Hash, &t.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return AdminToken{}, ErrNotFound // RequireAdmin checks for exactly this error
	}
	return t, err
}

func (p *PostgresStore) DeleteAdminToken(ctx context.Context, hash string) error {
	_, err := p.db.Exec(ctx, `DELETE FROM admin_token WHERE token_hash = $1`, hash)
	return err
}
