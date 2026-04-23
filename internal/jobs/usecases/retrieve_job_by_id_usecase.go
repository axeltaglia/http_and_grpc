package usecases

import (
	"claude_server/internal/jobs/domain"
	"context"
)

type RetrieveJobByIdUsecase struct {
	repo domain.Repository
}

func (u *RetrieveJobByIdUsecase) Execute(ctx context.Context, id int) (domain.RetrieveJobByIdOutput, error) {
	job, err := u.repo.RetrieveByID(ctx, id)
	if err != nil {
		return domain.RetrieveJobByIdOutput{}, err
	}

	output := domain.RetrieveJobByIdOutput{
		JobFields: domain.JobFields{
			Id:        job.GetID(),
			Status:    job.GetStatus(),
			CreatedAt: job.GetCreatedAt(),
		},
	}

	return output, nil
}

func NewRetrieveJobByIdUsecase(r domain.Repository) domain.RetrieveJobByIdUsecase {
	return &RetrieveJobByIdUsecase{
		repo: r,
	}
}
