package domain

import (
	"context"
	"time"
)

type CreateJobOutput struct {
	Id        int
	Status    Status
	CreatedAt time.Time
}

type CreateJobUsecase interface {
	Execute(ctx context.Context, status Status) (CreateJobOutput, error)
}
