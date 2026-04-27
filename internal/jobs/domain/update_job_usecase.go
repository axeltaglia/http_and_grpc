package domain

import (
	"context"
)

type UpdateJobUsecaseInput struct {
	Id     int
	Status Status
}

type UpdateJobUsecase interface {
	Execute(ctx context.Context, input UpdateJobUsecaseInput) error
}
