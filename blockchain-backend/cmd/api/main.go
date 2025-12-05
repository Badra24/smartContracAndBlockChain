package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/yourname/blockchain-backend/internal/adapters/api"
	"github.com/yourname/blockchain-backend/internal/adapters/blockchain"
	"github.com/yourname/blockchain-backend/internal/adapters/storage"
)

func main() {
	// Configuration (Env vars would be better)
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/blockchain_payment"
	}
	rpcURL := os.Getenv("RPC_URL")
	if rpcURL == "" {
		rpcURL = "https://rpc.ankr.com/eth_sepolia" // Default to Sepolia
	}
	merchantAddr := os.Getenv("MERCHANT_ADDRESS")
	if merchantAddr == "" {
		log.Println("WARNING: MERCHANT_ADDRESS not set")
	}

	// 1. Database
	dbPool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbPool.Close()

	// 2. Repository
	repo := storage.NewPostgresRepository(dbPool)

	// 3. Blockchain Scanner
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatalf("Failed to connect to RPC: %v", err)
	}

	scanner := blockchain.NewScanner(client, repo, merchantAddr, 6) // 6 confirmations

	// Start Scanner in background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go scanner.StartWorker(ctx)

	// 4. API Server
	e := echo.New()
	handler := api.NewHandler(repo)
	handler.RegisterRoutes(e)

	// Graceful Shutdown
	go func() {
		if err := e.Start(":8080"); err != nil {
			e.Logger.Info("shutting down the server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := e.Shutdown(ctxShutdown); err != nil {
		e.Logger.Fatal(err)
	}
}
