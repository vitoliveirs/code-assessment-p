package model

type OperationType struct {
	OperationTypeID int    `json:"operation_type_id"`
	Description     string `json:"description"`
	IsNegative      bool   `json:"-"`
}
