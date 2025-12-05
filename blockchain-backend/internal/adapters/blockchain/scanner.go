package blockchain

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/yourname/blockchain-backend/internal/core/domain"
)

// Scanner handles block scanning and event detection
type Scanner struct {
	client           *ethclient.Client
	paymentRepo      domain.PaymentRepository
	trackedAddress   common.Address
	confirmations    uint64
	lastScannedBlock uint64
}

func NewScanner(client *ethclient.Client, repo domain.PaymentRepository, merchantAddr string, confirmations uint64) *Scanner {
	return &Scanner{
		client:         client,
		paymentRepo:    repo,
		trackedAddress: common.HexToAddress(merchantAddr),
		confirmations:  confirmations,
	}
}

// StartWorker begins the polling loop
func (s *Scanner) StartWorker(ctx context.Context) {
	ticker := time.NewTicker(12 * time.Second) // Average block time
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.processNewBlocks(ctx); err != nil {
				fmt.Printf("Error processing blocks: %v\n", err)
			}
		}
	}
}

func (s *Scanner) processNewBlocks(ctx context.Context) error {
	// 1. Get current chain tip
	header, err := s.client.HeaderByNumber(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to get header: %w", err)
	}
	currentHeight := header.Number.Uint64()

	// 2. Determine safety range
	// We only process blocks that are 'confirmations' deep to avoid basic reorgs
	safeHeight := currentHeight - s.confirmations

	if s.lastScannedBlock == 0 {
		s.lastScannedBlock = safeHeight - 1 // Start from current safe tip if no history
	}

	// 3. Scan range
	start := s.lastScannedBlock + 1
	end := safeHeight

	if start > end {
		return nil // Nothing to do
	}

	// Limit batch size to avoid RPC timeout
	if end-start > 10 {
		end = start + 10
	}

	fmt.Printf("Scanning blocks %d to %d\n", start, end)

	// In production: Create specific filter query
	// filtering for both Ether transfers (via Block iteration) and ERC20 Logs

	// A. Check for Native ETH Transfers (simplified: checking block txs)
	for i := start; i <= end; i++ {
		block, err := s.client.BlockByNumber(ctx, big.NewInt(int64(i)))
		if err != nil {
			return err
		}

		for _, tx := range block.Transactions() {
			if tx.To() != nil && *tx.To() == s.trackedAddress {
				s.handleTransaction(ctx, tx, block.NumberU64())
			}
		}
	}

	// B. Check for ERC20 Transfers (Logs)
	// Filter for logs: Address = any token, Topic0 = Transfer, Topic2 (to) = trackedAddress
	query := ethereum.FilterQuery{
		FromBlock: big.NewInt(int64(start)),
		ToBlock:   big.NewInt(int64(end)),
		Topics: [][]common.Hash{
			{common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")}, // Transfer
			{}, // From (any)
			{common.HexToHash(s.trackedAddress.Hex())}, // To (our merchant)
		},
	}

	logs, err := s.client.FilterLogs(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to filter logs: %w", err)
	}

	for _, vLog := range logs {
		s.handleLog(ctx, vLog)
	}

	s.lastScannedBlock = end
	return nil
}

func (s *Scanner) handleTransaction(ctx context.Context, tx *types.Transaction, blockNum uint64) {
	fmt.Printf("Native confirmed payment sensed: %s, Val: %s\n", tx.Hash().Hex(), tx.Value().String())
	// s.paymentRepo.Save(ctx, ...)
}

func (s *Scanner) handleLog(ctx context.Context, vLog types.Log) {
	fmt.Printf("ERC20 confirmed payment sensed: %s\n", vLog.TxHash.Hex())
	// s.paymentRepo.Save(ctx, ...)
}
