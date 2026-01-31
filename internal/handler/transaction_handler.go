package handler

import (
	"net/http"
	"pismo/internal/service"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	service *service.TransactionService
}

func NewTransactionHandler(service *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{service: service}
}

// CreateTransaction godoc
// @Summary      Create a new transaction
// @Description  Creates a new transaction for an account
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        transaction  body      object{account_id=int,operation_type_id=int,amount=number}  true  "Transaction data"
// @Success      201          {object}  model.Transaction
// @Failure      400          {object}  map[string]string
// @Router       /transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var req struct {
		AccountID       int64   `json:"account_id" binding:"required"`
		OperationTypeID int     `json:"operation_type_id" binding:"required"`
		Amount          float64 `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	transaction, err := h.service.CreateTransaction(req.AccountID, req.OperationTypeID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, transaction)
}
