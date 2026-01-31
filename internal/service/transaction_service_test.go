package service

import (
	"errors"
	"pismo/internal/model"
	"testing"
	"time"
)

// Mock TransactionRepository
type mockTransactionRepository struct {
	saveFunc func(transaction *model.Transaction) (*model.Transaction, error)
}

func (m *mockTransactionRepository) Save(transaction *model.Transaction) (*model.Transaction, error) {
	if m.saveFunc != nil {
		return m.saveFunc(transaction)
	}
	return nil, errors.New("not implemented")
}

// Mock OperationTypeRepository
type mockOperationTypeRepository struct {
	findByIDFunc func(id int) (*model.OperationType, error)
}

func (m *mockOperationTypeRepository) FindByID(id int) (*model.OperationType, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(id)
	}
	return nil, errors.New("not implemented")
}

func TestCreateTransaction_PurchaseWithNegativeAmount(t *testing.T) {
	mockTransactionRepo := &mockTransactionRepository{
		saveFunc: func(transaction *model.Transaction) (*model.Transaction, error) {
			transaction.TransactionID = 1
			transaction.EventDate = time.Now()
			return transaction, nil
		},
	}

	mockAccountRepo := &mockAccountRepository{
		findByIDFunc: func(id int64) (*model.Account, error) {
			if id == 1 {
				return &model.Account{AccountID: 1, DocumentNumber: "12345678900"}, nil
			}
			return nil, errors.New("account not found")
		},
	}

	mockOperationTypeRepo := &mockOperationTypeRepository{
		findByIDFunc: func(id int) (*model.OperationType, error) {
			if id == 1 {
				return &model.OperationType{
					OperationTypeID: 1,
					Description:     "PURCHASE",
					IsNegative:      true,
				}, nil
			}
			return nil, errors.New("operation type not found")
		},
	}

	service := NewTransactionService(mockTransactionRepo, mockAccountRepo, mockOperationTypeRepo)

	transaction, err := service.CreateTransaction(1, 1, 123.45)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if transaction.Amount >= 0 {
		t.Errorf("expected negative amount for purchase, got %f", transaction.Amount)
	}

	if transaction.Amount != -123.45 {
		t.Errorf("expected amount -123.45, got %f", transaction.Amount)
	}
}

func TestCreateTransaction_PaymentWithPositiveAmount(t *testing.T) {
	mockTransactionRepo := &mockTransactionRepository{
		saveFunc: func(transaction *model.Transaction) (*model.Transaction, error) {
			transaction.TransactionID = 2
			transaction.EventDate = time.Now()
			return transaction, nil
		},
	}

	mockAccountRepo := &mockAccountRepository{
		findByIDFunc: func(id int64) (*model.Account, error) {
			if id == 1 {
				return &model.Account{AccountID: 1, DocumentNumber: "12345678900"}, nil
			}
			return nil, errors.New("account not found")
		},
	}

	mockOperationTypeRepo := &mockOperationTypeRepository{
		findByIDFunc: func(id int) (*model.OperationType, error) {
			if id == 4 {
				return &model.OperationType{
					OperationTypeID: 4,
					Description:     "PAYMENT",
					IsNegative:      false,
				}, nil
			}
			return nil, errors.New("operation type not found")
		},
	}

	service := NewTransactionService(mockTransactionRepo, mockAccountRepo, mockOperationTypeRepo)

	transaction, err := service.CreateTransaction(1, 4, 200.00)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if transaction.Amount < 0 {
		t.Errorf("expected positive amount for payment, got %f", transaction.Amount)
	}

	if transaction.Amount != 200.00 {
		t.Errorf("expected amount 200.00, got %f", transaction.Amount)
	}
}

func TestCreateTransaction_AccountNotFound(t *testing.T) {
	mockTransactionRepo := &mockTransactionRepository{}

	mockAccountRepo := &mockAccountRepository{
		findByIDFunc: func(id int64) (*model.Account, error) {
			return nil, errors.New("account not found")
		},
	}

	mockOperationTypeRepo := &mockOperationTypeRepository{}

	service := NewTransactionService(mockTransactionRepo, mockAccountRepo, mockOperationTypeRepo)

	_, err := service.CreateTransaction(999, 1, 100.00)

	if err == nil {
		t.Fatal("expected error for non-existent account, got nil")
	}

	if err.Error() != "account not found" {
		t.Errorf("expected 'account not found' error, got '%s'", err.Error())
	}
}

func TestCreateTransaction_OperationTypeNotFound(t *testing.T) {
	mockTransactionRepo := &mockTransactionRepository{}

	mockAccountRepo := &mockAccountRepository{
		findByIDFunc: func(id int64) (*model.Account, error) {
			return &model.Account{AccountID: 1, DocumentNumber: "12345678900"}, nil
		},
	}

	mockOperationTypeRepo := &mockOperationTypeRepository{
		findByIDFunc: func(id int) (*model.OperationType, error) {
			return nil, errors.New("operation type not found")
		},
	}

	service := NewTransactionService(mockTransactionRepo, mockAccountRepo, mockOperationTypeRepo)

	_, err := service.CreateTransaction(1, 999, 100.00)

	if err == nil {
		t.Fatal("expected error for non-existent operation type, got nil")
	}

	if err.Error() != "operation type not found" {
		t.Errorf("expected 'operation type not found' error, got '%s'", err.Error())
	}
}

func TestCreateTransaction_InvalidAccountID(t *testing.T) {
	mockTransactionRepo := &mockTransactionRepository{}
	mockAccountRepo := &mockAccountRepository{}
	mockOperationTypeRepo := &mockOperationTypeRepository{}

	service := NewTransactionService(mockTransactionRepo, mockAccountRepo, mockOperationTypeRepo)

	_, err := service.CreateTransaction(0, 1, 100.00)

	if err == nil {
		t.Fatal("expected error for invalid account ID, got nil")
	}

	if err.Error() != "account ID is required" {
		t.Errorf("expected 'account ID is required' error, got '%s'", err.Error())
	}
}

func TestCreateTransaction_InvalidOperationTypeID(t *testing.T) {
	mockTransactionRepo := &mockTransactionRepository{}
	mockAccountRepo := &mockAccountRepository{}
	mockOperationTypeRepo := &mockOperationTypeRepository{}

	service := NewTransactionService(mockTransactionRepo, mockAccountRepo, mockOperationTypeRepo)

	_, err := service.CreateTransaction(1, 0, 100.00)

	if err == nil {
		t.Fatal("expected error for invalid operation type ID, got nil")
	}

	if err.Error() != "operation type ID is required" {
		t.Errorf("expected 'operation type ID is required' error, got '%s'", err.Error())
	}
}

func TestCreateTransaction_NegativeAmountConverted(t *testing.T) {
	mockTransactionRepo := &mockTransactionRepository{
		saveFunc: func(transaction *model.Transaction) (*model.Transaction, error) {
			transaction.TransactionID = 3
			transaction.EventDate = time.Now()
			return transaction, nil
		},
	}

	mockAccountRepo := &mockAccountRepository{
		findByIDFunc: func(id int64) (*model.Account, error) {
			return &model.Account{AccountID: 1, DocumentNumber: "12345678900"}, nil
		},
	}

	mockOperationTypeRepo := &mockOperationTypeRepository{
		findByIDFunc: func(id int) (*model.OperationType, error) {
			return &model.OperationType{
				OperationTypeID: 1,
				Description:     "PURCHASE",
				IsNegative:      true,
			}, nil
		},
	}

	service := NewTransactionService(mockTransactionRepo, mockAccountRepo, mockOperationTypeRepo)

	// Send negative amount in request
	transaction, err := service.CreateTransaction(1, 1, -50.00)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Should still be negative (abs(-50) = 50, then * -1 = -50)
	if transaction.Amount != -50.00 {
		t.Errorf("expected amount -50.00, got %f", transaction.Amount)
	}
}
