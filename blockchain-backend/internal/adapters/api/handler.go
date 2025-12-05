package api

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/yourname/blockchain-backend/internal/core/domain"
)

type Handler struct {
	paymentRepo domain.PaymentRepository
}

func NewHandler(repo domain.PaymentRepository) *Handler {
	return &Handler{paymentRepo: repo}
}

func (h *Handler) RegisterRoutes(e *echo.Echo) {
	e.Use(middleware.CORS())
	e.GET("/health", h.HealthCheck)
	e.POST("/payments", h.CreatePayment) // For manual creation if needed
	e.GET("/payments/:tx_hash", h.GetPaymentStatus)
}

func (h *Handler) HealthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) CreatePayment(c echo.Context) error {
	// Simple stub for creating a payment intent
	return c.JSON(http.StatusOK, map[string]string{"message": "not implemented yet"})
}

func (h *Handler) GetPaymentStatus(c echo.Context) error {
	txHash := c.Param("tx_hash")
	if txHash == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tx_hash required"})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	payment, err := h.paymentRepo.FindByTxHash(ctx, txHash)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "payment not found", "details": err.Error()})
	}

	return c.JSON(http.StatusOK, payment)
}
