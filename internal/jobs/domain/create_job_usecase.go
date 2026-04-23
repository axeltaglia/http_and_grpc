package domain

import (
	"context"
)

type CreateJobUsecase interface {
	Execute(ctx context.Context, status Status) (CreateJobOutput, error)
}
