package domain

import "context"

type Repository interface {
	Create(ctx context.Context, job *Job) (*Job, error)
	RetrieveByID(ctx context.Context, id int) (*Job, error)
	RetrieveAll(ctx context.Context) ([]*Job, error)
	Update(ctx context.Context, job *Job) (*Job, error)
}
