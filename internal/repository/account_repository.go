package repository

import (
	"database/sql"
	"fmt"
	"pismo/internal/model"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Save(account *model.Account) (*model.Account, error) {
	query := `
		INSERT INTO accounts (document_number)
		VALUES ($1)
		RETURNING account_id, document_number, created_at
	`

	err := r.db.QueryRow(query, account.DocumentNumber).Scan(
		&account.AccountID,
		&account.DocumentNumber,
		new(interface{}), 
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save account: %w", err)
	}

	return account, nil
}

func (r *AccountRepository) FindByID(id int64) (*model.Account, error) {
	query := `
		SELECT account_id, document_number
		FROM accounts
		WHERE account_id = $1
	`

	account := &model.Account{}
	err := r.db.QueryRow(query, id).Scan(
		&account.AccountID,
		&account.DocumentNumber,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("account not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find account: %w", err)
	}

	return account, nil
}
