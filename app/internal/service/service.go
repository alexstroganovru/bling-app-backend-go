package service

import (
	"context"
	"errors"
)

var (
	ErrInternalServer = errors.New("internal server error")
)

type Transactor interface {
	NewTxContext(ctx context.Context) context.Context
	InTransaction(ctx context.Context, txFunc func(ctx context.Context) error) error
	RunTransaction(ctx context.Context) error
}

type Service struct{}

func NewService() *Service {
	return &Service{}
}
