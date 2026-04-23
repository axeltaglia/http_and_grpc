package usecases

import (
	"claude_server/internal/jobs/domain"
	"context"
)

type RetrieveAllJobsUsecase struct {
	repo domain.Repository
}

func (uc *RetrieveAllJobsUsecase) Execute(ctx context.Context) (*domain.RetrieveAllJobsOutput, error) {
	all, err := uc.repo.RetrieveAll(ctx)
	if err != nil {
		return nil, err
	}

	output := domain.RetrieveAllJobsOutput{
		Jobs: make([]domain.JobFields, 0, len(all)),
	}

	for _, job := range all {
		output.Jobs = append(output.Jobs, domain.JobFields{
			Id:        job.GetID(),
			Status:    job.GetStatus(),
			CreatedAt: job.GetCreatedAt(),
		})
	}

	return &output, nil
}

func NewRetrieveAllJobsUsecase(repo domain.Repository) *RetrieveAllJobsUsecase {
	return &RetrieveAllJobsUsecase{repo: repo}
}
