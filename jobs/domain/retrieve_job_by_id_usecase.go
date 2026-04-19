package domain

import (
	"context"
	"time"
)

type RetrieveJobByIdOutput struct {
	Id        int
	Status    Status
	CreatedAt time.Time
}

type RetrieveJobByIdUsecase interface {
	Execute(ctx context.Context, id int) (RetrieveJobByIdOutput, error)
}
