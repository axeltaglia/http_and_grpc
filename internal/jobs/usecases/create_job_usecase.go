package usecases

import (
	domain "claude_server/internal/jobs/domain"
	"context"
	"fmt"
)

type CreateJobUsecase struct {
	repository domain.Repository
}

func (u *CreateJobUsecase) Execute(ctx context.Context, status domain.Status) (domain.CreateJobOutput, error) {
	job, err := domain.NewJob(status)
	if err != nil {
		return domain.CreateJobOutput{}, fmt.Errorf("%w: %w", domain.ErrJobInvalidData, err)
	}

	job, rErr := u.repository.Create(ctx, job)
	if rErr != nil {
		return domain.CreateJobOutput{}, rErr
	}

	return domain.CreateJobOutput{
		JobFields: domain.JobFields{
			Id:        job.GetID(),
			Status:    job.GetStatus(),
			CreatedAt: job.GetCreatedAt(),
		},
	}, rErr
}

func NewCreateJobUsecase(repository domain.Repository) *CreateJobUsecase {
	return &CreateJobUsecase{
		repository: repository,
	}
}
