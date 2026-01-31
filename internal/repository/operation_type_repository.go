package repository

import (
	"database/sql"
	"fmt"
	"pismo/internal/model"
)

type OperationTypeRepository struct {
	db *sql.DB
}

func NewOperationTypeRepository(db *sql.DB) *OperationTypeRepository {
	return &OperationTypeRepository{db: db}
}

func (r *OperationTypeRepository) FindByID(id int) (*model.OperationType, error) {
	query := `
		SELECT operation_type_id, description, is_negative
		FROM operation_types
		WHERE operation_type_id = $1
	`

	opType := &model.OperationType{}
	err := r.db.QueryRow(query, id).Scan(
		&opType.OperationTypeID,
		&opType.Description,
		&opType.IsNegative,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("operation type not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find operation type: %w", err)
	}

	return opType, nil
}
