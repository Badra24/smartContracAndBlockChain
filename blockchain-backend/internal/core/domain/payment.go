package domain

import (
	"context"
	"time"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusDetected  PaymentStatus = "DETECTED"
	PaymentStatusConfirmed PaymentStatus = "CONFIRMED"
	PaymentStatusFailed    PaymentStatus = "FAILED"
)

type Payment struct {
	ID              string        `json:"id"`
	MerchantAddress string        `json:"merchant_address"`
	PayerAddress    string        `json:"payer_address"`
	Amount          string        `json:"amount"`                  // BigInt as string
	TokenAddress    string        `json:"token_address,omitempty"` // Empty for ETH
	TxHash          string        `json:"tx_hash"`
	Status          PaymentStatus `json:"status"`
	BlockNumber     uint64        `json:"block_number"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

type PaymentRepository interface {
	Save(ctx context.Context, payment *Payment) error
	UpdateStatus(ctx context.Context, txHash string, status PaymentStatus) error
	FindByTxHash(ctx context.Context, txHash string) (*Payment, error)
	GetLastCursor(ctx context.Context, chainID uint64) (uint64, string, error)
	SaveCursor(ctx context.Context, chainID uint64, height uint64, hash string) error
}
