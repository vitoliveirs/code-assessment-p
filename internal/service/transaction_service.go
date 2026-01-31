package service

import (
	"errors"
	"math"
	"pismo/internal/model"
	"pismo/internal/repository"
	"time"
)

type TransactionService struct {
	transactionRepo   repository.TransactionRepositoryInterface
	accountRepo       repository.AccountRepositoryInterface
	operationTypeRepo repository.OperationTypeRepositoryInterface
}

func NewTransactionService(
	transactionRepo repository.TransactionRepositoryInterface,
	accountRepo repository.AccountRepositoryInterface,
	operationTypeRepo repository.OperationTypeRepositoryInterface,
) *TransactionService {
	return &TransactionService{
		transactionRepo:   transactionRepo,
		accountRepo:       accountRepo,
		operationTypeRepo: operationTypeRepo,
	}
}

func (s *TransactionService) CreateTransaction(accountID int64, operationTypeID int, amount float64) (*model.Transaction, error) {
	if accountID == 0 {
		return nil, errors.New("account ID is required")
	}

	if operationTypeID == 0 {
		return nil, errors.New("operation type ID is required")
	}

	if _, err := s.accountRepo.FindByID(accountID); err != nil {
		return nil, errors.New("account not found")
	}

	operationType, err := s.operationTypeRepo.FindByID(operationTypeID)
	if err != nil {
		return nil, errors.New("operation type not found")
	}

	finalAmount := math.Abs(amount)
	if operationType.IsNegative {
		finalAmount = -finalAmount
	}

	transaction := &model.Transaction{
		AccountID:       accountID,
		OperationTypeID: operationTypeID,
		Amount:          finalAmount,
		EventDate:       time.Now(),
	}

	return s.transactionRepo.Save(transaction)
}
