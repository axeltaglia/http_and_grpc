package handlers_test

import (
	"bytes"
	domain2 "claude_server/internal/jobs/domain"
	"claude_server/internal/jobs/handlers"
	mocks "claude_server/mockery"
	"context"
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCreateJobHandler_Handle_WithBadStatusResponse(t *testing.T) {
	// arrange
	uc := mocks.NewMockCreateJobUsecase(t)
	c := handlers.NewCreateJobHandler(uc)

	// act
	b := bytes.NewBuffer([]byte{'\t'})
	req := httptest.NewRequest(http.MethodPost, "/jobs", b)
	rec := httptest.NewRecorder()
	c.Handle(rec, req)

	// assert
	assert.Equal(t, rec.Code, http.StatusBadRequest)
}

func TestCreateJobHandler_Handler_WithUsecaseFailureInvalidStatus(t *testing.T) {
	// arrange
	uc := mocks.NewMockCreateJobUsecase(t)
	uc.EXPECT().Execute(context.Background(), mock.Anything).Return(domain2.CreateJobOutput{}, domain2.ErrJobInvalidData)
	c := handlers.NewCreateJobHandler(uc)

	// act
	b := strings.NewReader(`{"status": "pending"}`)
	req := httptest.NewRequest(http.MethodPost, "/jobs", b)
	rec := httptest.NewRecorder()
	c.Handle(rec, req)

	// assert
	assert.Equal(t, rec.Code, http.StatusBadRequest)
}

func TestCreateJobHandler_Handler_WithUsecaseFailure(t *testing.T) {
	// arrange
	uc := mocks.NewMockCreateJobUsecase(t)
	uc.EXPECT().Execute(context.Background(), mock.Anything).Return(domain2.CreateJobOutput{}, assert.AnError)
	c := handlers.NewCreateJobHandler(uc)

	// act
	b := strings.NewReader(`{"status": "pending"}`)
	req := httptest.NewRequest(http.MethodPost, "/jobs", b)
	rec := httptest.NewRecorder()
	c.Handle(rec, req)

	// assert
	assert.Equal(t, rec.Code, http.StatusInternalServerError)
}

func TestCreateJobHandler_Handler_Success(t *testing.T) {
	// arrange
	uc := mocks.NewMockCreateJobUsecase(t)
	uc.EXPECT().Execute(context.Background(), mock.Anything).Return(domain2.CreateJobOutput{
		JobFields: domain2.JobFields{
			Id:        1,
			Status:    0,
			CreatedAt: time.Now(),
		},
	}, nil)
	c := handlers.NewCreateJobHandler(uc)

	// act
	b := strings.NewReader(`{"status": "pending"}`)
	req := httptest.NewRequest(http.MethodPost, "/jobs", b)
	rec := httptest.NewRecorder()
	c.Handle(rec, req)

	// assert
	resp := handlers.JobResponse{}
	err := json.Unmarshal(rec.Body.Bytes(), &resp)

	assert.NoError(t, err)
	assert.Equal(t, rec.Code, http.StatusCreated)
	assert.Equal(t, resp.ID, 1)
	assert.Equal(t, resp.Status, "pending")
}
