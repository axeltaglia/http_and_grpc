package usecases_test

import (
	"claude_server/internal/jobs/domain"
	"claude_server/internal/jobs/usecases"
	domain2 "claude_server/mockery"
	"context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"testing"
	"time"
)

func TestUpdateJobUsecase_Execute_With_Wrong_Status(t *testing.T) {
	// arrange
	r := domain2.NewMockRepository(t)
	uc := usecases.NewUpdateJobUsecase(r)
	in := domain.UpdateJobUsecaseInput{
		Id:     1,
		Status: 10,
	}

	// act
	err := uc.Execute(context.Background(), in)

	// assert
	assert.ErrorIs(t, err, domain.ErrInvalidStatus)
}

func TestUpdateJobUsecase_Execute_With_Wrong_Id(t *testing.T) {
	// arrange
	repo := domain2.NewMockRepository(t)
	job, _ := domain.NewJob(domain.Status(0))
	job.SetID(1)
	repo.EXPECT().Update(mock.Anything, job).Return(nil, domain.ErrJobNotFound)
	uc := usecases.NewUpdateJobUsecase(repo)
	in := domain.UpdateJobUsecaseInput{
		Id:     1,
		Status: 0,
	}

	// act
	err := uc.Execute(context.Background(), in)

	// assert
	assert.ErrorIs(t, err, domain.ErrJobNotFound)
}

func TestUpdateJobUsecase_Execute_Success(t *testing.T) {
	// arrange
	now := time.Now()
	repo := domain2.NewMockRepository(t)
	jobIn, _ := domain.NewJob(domain.Status(0))
	jobIn.SetID(1)
	jobOut, _ := domain.NewJob(domain.Status(0))
	jobOut.SetID(1)
	jobOut.SetCreatedAt(now)
	repo.EXPECT().Update(mock.Anything, jobIn).Return(jobOut, nil)
	uc := usecases.NewUpdateJobUsecase(repo)
	in := domain.UpdateJobUsecaseInput{
		Id:     1,
		Status: 0,
	}

	// act
	err := uc.Execute(context.Background(), in)

	// assert
	assert.Nil(t, err)
	assert.Equal(t, jobIn.GetID(), jobOut.GetID())
	assert.Equal(t, jobIn.GetStatus(), jobOut.GetStatus())
	assert.Equal(t, now, jobOut.GetCreatedAt())
}
