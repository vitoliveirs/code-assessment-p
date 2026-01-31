package repository

import "pismo/internal/model"

// AccountRepositoryInterface defines methods for account persistence
type AccountRepositoryInterface interface {
	Save(account *model.Account) (*model.Account, error)
	FindByID(id int64) (*model.Account, error)
}

// TransactionRepositoryInterface defines methods for transaction persistence
type TransactionRepositoryInterface interface {
	Save(transaction *model.Transaction) (*model.Transaction, error)
	FindByID(id int64) (*model.Transaction, error)
	FindByAccountID(accountID int64) ([]*model.Transaction, error)
}

// OperationTypeRepositoryInterface defines methods for operation type persistence
type OperationTypeRepositoryInterface interface {
	FindByID(id int) (*model.OperationType, error)
}
