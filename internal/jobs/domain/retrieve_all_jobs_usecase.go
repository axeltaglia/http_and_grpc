package domain

import (
	"context"
)

type RetrieveAllJobsUsecase interface {
	Execute(ctx context.Context) (*RetrieveAllJobsOutput, error)
}
