package service

import (
	"errors"
	"pismo/internal/model"
	"pismo/internal/repository"
	"strings"
)

type AccountService struct {
	repo repository.AccountRepositoryInterface
}

func NewAccountService(repo repository.AccountRepositoryInterface) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) CreateAccount(documentNumber string) (*model.Account, error) {
	if strings.TrimSpace(documentNumber) == "" {
		return nil, errors.New("document number is required")
	}

	account := &model.Account{
		DocumentNumber: documentNumber,
	}

	return s.repo.Save(account)
}

func (s *AccountService) GetAccount(id int64) (*model.Account, error) {
	if id == 0 {
		return nil, errors.New("account ID is required")
	}

	account, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("account not found")
	}
	return account, nil
}
