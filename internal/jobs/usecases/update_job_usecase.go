package usecases

import (
	"claude_server/internal/jobs/domain"
	"context"
)

type UpdateJobUsecase struct {
	repo domain.Repository
}

func (u *UpdateJobUsecase) Execute(ctx context.Context, input domain.UpdateJobUsecaseInput) error {
	job, dErr := domain.NewJob(input.Status)
	if dErr != nil {
		return dErr
	}

	job.SetID(input.Id)
	job, uErr := u.repo.Update(ctx, job)
	if uErr != nil {
		return uErr
	}

	return nil
}

func NewUpdateJobUsecase(repo domain.Repository) domain.UpdateJobUsecase {
	return &UpdateJobUsecase{repo: repo}
}
