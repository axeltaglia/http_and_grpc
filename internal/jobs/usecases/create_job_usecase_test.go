package usecases_test

import (
	domain2 "claude_server/internal/jobs/domain"
	"claude_server/internal/jobs/usecases"
	mocks "claude_server/mockery"
	"context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"testing"
	"time"
)

func TestCreateJobUsecase_Execute_WithJobInvalidData(t *testing.T) {
	// arrange
	r := mocks.NewMockRepository(t)
	uc := usecases.NewCreateJobUsecase(r)
	expected := domain2.CreateJobOutput{}

	// act
	output, err := uc.Execute(context.Background(), domain2.Status(100))

	// assert
	assert.NotNil(t, err)
	assert.ErrorIs(t, err, domain2.ErrJobInvalidData)
	assert.Equal(t, output, expected)
}

func TestCreateJobUsecase_Execute_WithRepositoryFailure(t *testing.T) {
	// arrange
	r := mocks.NewMockRepository(t)
	r.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, domain2.ErrRepositoryFailure)
	uc := usecases.NewCreateJobUsecase(r)
	// act
	output, err := uc.Execute(context.Background(), domain2.Status(1))

	// assert
	assert.NotNil(t, err)
	assert.ErrorIs(t, err, domain2.ErrRepositoryFailure)
	assert.Equal(t, output, domain2.CreateJobOutput{})
}

func TestCreateJobUsecase_Execute_Success(t *testing.T) {
	// arrange
	expectedCreateJobOutput := domain2.CreateJobOutput{
		JobFields: domain2.JobFields{
			Id:        1,
			Status:    domain2.Status(1),
			CreatedAt: time.Now(),
		},
	}

	expectedJob := domain2.Job{}
	expectedJob.SetCreatedAt(expectedCreateJobOutput.CreatedAt)
	expectedJob.SetStatus(expectedCreateJobOutput.Status)
	expectedJob.SetID(expectedCreateJobOutput.Id)

	r := mocks.NewMockRepository(t)
	r.EXPECT().Create(mock.Anything, mock.Anything).Return(&expectedJob, nil)
	uc := usecases.NewCreateJobUsecase(r)

	// act
	out, err := uc.Execute(context.Background(), domain2.Status(1))

	// assert
	assert.Nil(t, err)
	assert.Equal(t, out, expectedCreateJobOutput)
}
