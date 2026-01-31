package repository

import (
	"database/sql"
	"fmt"
	"pismo/internal/model"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Save(transaction *model.Transaction) (*model.Transaction, error) {
	query := `
		INSERT INTO transactions (account_id, operation_type_id, amount, event_date)
		VALUES ($1, $2, $3, $4)
		RETURNING transaction_id, account_id, operation_type_id, amount, event_date
	`

	err := r.db.QueryRow(
		query,
		transaction.AccountID,
		transaction.OperationTypeID,
		transaction.Amount,
		transaction.EventDate,
	).Scan(
		&transaction.TransactionID,
		&transaction.AccountID,
		&transaction.OperationTypeID,
		&transaction.Amount,
		&transaction.EventDate,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save transaction: %w", err)
	}

	return transaction, nil
}

func (r *TransactionRepository) FindByID(id int64) (*model.Transaction, error) {
	query := `
		SELECT transaction_id, account_id, operation_type_id, amount, event_date
		FROM transactions
		WHERE transaction_id = $1
	`

	transaction := &model.Transaction{}
	err := r.db.QueryRow(query, id).Scan(
		&transaction.TransactionID,
		&transaction.AccountID,
		&transaction.OperationTypeID,
		&transaction.Amount,
		&transaction.EventDate,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("transaction not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find transaction: %w", err)
	}

	return transaction, nil
}

func (r *TransactionRepository) FindByAccountID(accountID int64) ([]*model.Transaction, error) {
	query := `
		SELECT transaction_id, account_id, operation_type_id, amount, event_date
		FROM transactions
		WHERE account_id = $1
		ORDER BY event_date ASC
	`

	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to find transactions: %w", err)
	}
	defer rows.Close()

	var transactions []*model.Transaction
	for rows.Next() {
		t := &model.Transaction{}
		if err := rows.Scan(
			&t.TransactionID,
			&t.AccountID,
			&t.OperationTypeID,
			&t.Amount,
			&t.EventDate,
		); err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}
