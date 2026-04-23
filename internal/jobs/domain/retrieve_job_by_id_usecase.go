package domain

import (
	"context"
)

type RetrieveJobByIdUsecase interface {
	Execute(ctx context.Context, id int) (RetrieveJobByIdOutput, error)
}
