package service

import (
	"errors"
	"pismo/internal/model"
	"testing"
)

// Mock AccountRepository
type mockAccountRepository struct {
	findByIDFunc func(id int64) (*model.Account, error)
	saveFunc     func(account *model.Account) (*model.Account, error)
}

func (m *mockAccountRepository) FindByID(id int64) (*model.Account, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(id)
	}
	return nil, errors.New("not implemented")
}

func (m *mockAccountRepository) Save(account *model.Account) (*model.Account, error) {
	if m.saveFunc != nil {
		return m.saveFunc(account)
	}
	return nil, errors.New("not implemented")
}

func TestCreateAccount_Success(t *testing.T) {
	mockRepo := &mockAccountRepository{
		saveFunc: func(account *model.Account) (*model.Account, error) {
			account.AccountID = 1
			return account, nil
		},
	}

	service := NewAccountService(mockRepo)

	account, err := service.CreateAccount("12345678900")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if account.AccountID != 1 {
		t.Errorf("expected account_id 1, got %d", account.AccountID)
	}

	if account.DocumentNumber != "12345678900" {
		t.Errorf("expected document_number 12345678900, got %s", account.DocumentNumber)
	}
}

func TestCreateAccount_EmptyDocumentNumber(t *testing.T) {
	mockRepo := &mockAccountRepository{}
	service := NewAccountService(mockRepo)

	_, err := service.CreateAccount("")

	if err == nil {
		t.Fatal("expected error for empty document number, got nil")
	}

	if err.Error() != "document number is required" {
		t.Errorf("expected 'document number is required' error, got '%s'", err.Error())
	}
}

func TestGetAccount_Success(t *testing.T) {
	expectedAccount := &model.Account{
		AccountID:      1,
		DocumentNumber: "12345678900",
	}

	mockRepo := &mockAccountRepository{
		findByIDFunc: func(id int64) (*model.Account, error) {
			if id == 1 {
				return expectedAccount, nil
			}
			return nil, errors.New("account not found")
		},
	}

	service := NewAccountService(mockRepo)

	account, err := service.GetAccount(1)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if account.AccountID != expectedAccount.AccountID {
		t.Errorf("expected account_id %d, got %d", expectedAccount.AccountID, account.AccountID)
	}

	if account.DocumentNumber != expectedAccount.DocumentNumber {
		t.Errorf("expected document_number %s, got %s", expectedAccount.DocumentNumber, account.DocumentNumber)
	}
}

func TestGetAccount_NotFound(t *testing.T) {
	mockRepo := &mockAccountRepository{
		findByIDFunc: func(id int64) (*model.Account, error) {
			return nil, errors.New("account not found")
		},
	}

	service := NewAccountService(mockRepo)

	_, err := service.GetAccount(999)

	if err == nil {
		t.Fatal("expected error for non-existent account, got nil")
	}
}

func TestGetAccount_InvalidID(t *testing.T) {
	mockRepo := &mockAccountRepository{}
	service := NewAccountService(mockRepo)

	_, err := service.GetAccount(0)

	if err == nil {
		t.Fatal("expected error for invalid account ID, got nil")
	}

	if err.Error() != "account ID is required" {
		t.Errorf("expected 'account ID is required' error, got '%s'", err.Error())
	}
}
