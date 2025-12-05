package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourname/blockchain-backend/internal/core/domain"
)

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Save(ctx context.Context, p *domain.Payment) error {
	query := `
		INSERT INTO payments (
			id, merchant_address, payer_address, amount, token_address, 
			tx_hash, status, block_number, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		ON CONFLICT (tx_hash) DO NOTHING
	`
	_, err := r.db.Exec(ctx, query,
		p.ID, p.MerchantAddress, p.PayerAddress, p.Amount, p.TokenAddress,
		p.TxHash, p.Status, p.BlockNumber,
	)
	return err
}

func (r *PostgresRepository) UpdateStatus(ctx context.Context, txHash string, status domain.PaymentStatus) error {
	query := `UPDATE payments SET status = $1, updated_at = NOW() WHERE tx_hash = $2`
	_, err := r.db.Exec(ctx, query, status, txHash)
	return err
}

func (r *PostgresRepository) FindByTxHash(ctx context.Context, txHash string) (*domain.Payment, error) {
	query := `SELECT id, merchant_address, payer_address, amount, token_address, tx_hash, status, block_number FROM payments WHERE tx_hash = $1`

	row := r.db.QueryRow(ctx, query, txHash)
	var p domain.Payment
	err := row.Scan(
		&p.ID, &p.MerchantAddress, &p.PayerAddress, &p.Amount, &p.TokenAddress,
		&p.TxHash, &p.Status, &p.BlockNumber,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetLastCursor fetches the last processed block for a chain
func (r *PostgresRepository) GetLastCursor(ctx context.Context, chainID uint64) (uint64, string, error) {
	var height uint64
	var hash string
	err := r.db.QueryRow(ctx, "SELECT last_processed_height, last_processed_hash FROM block_cursors WHERE chain_id = $1", chainID).Scan(&height, &hash)
	return height, hash, err
}

// SaveCursor updates the cursor position
func (r *PostgresRepository) SaveCursor(ctx context.Context, chainID uint64, height uint64, hash string) error {
	query := `
		INSERT INTO block_cursors (chain_id, last_processed_height, last_processed_hash, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (chain_id) DO UPDATE 
		SET last_processed_height = EXCLUDED.last_processed_height,
		    last_processed_hash = EXCLUDED.last_processed_hash,
		    updated_at = NOW()
	`
	_, err := r.db.Exec(ctx, query, chainID, height, hash)
	return err
}
