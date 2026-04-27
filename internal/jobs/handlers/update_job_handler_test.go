package handlers_test

import (
	domain2 "claude_server/internal/jobs/domain"
	"claude_server/internal/jobs/handlers"
	domain "claude_server/mockery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpdateJobUsecase_Handle_With_Invalid_ID(t *testing.T) {
	// arrange
	uc := domain.NewMockUpdateJobUsecase(t)
	hdl := handlers.NewUpdateJobHandler(uc)
	rec := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/jobs/badid", strings.NewReader("\t"))
	req.SetPathValue("id", "badid")

	// act
	hdl.Handle(rec, req)

	// assert
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUpdateJobUsecase_Handle_With_Invalid_Request(t *testing.T) {
	// arrange
	uc := domain.NewMockUpdateJobUsecase(t)
	hdl := handlers.NewUpdateJobHandler(uc)
	rec := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/jobs/2", strings.NewReader("\t"))
	req.SetPathValue("id", "2")

	// act
	hdl.Handle(rec, req)

	// assert
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUpdateJobUsecase_Handle_With_Usecase_job_invalid_status_error(t *testing.T) {
	// arrange
	uc := domain.NewMockUpdateJobUsecase(t)
	uc.EXPECT().Execute(mock.Anything, mock.Anything).Return(domain2.ErrInvalidStatus)
	hdl := handlers.NewUpdateJobHandler(uc)
	rec := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/jobs/2", strings.NewReader("{\"status\": \"failed\"}"))
	req.SetPathValue("id", "2")

	// act
	hdl.Handle(rec, req)

	// assert
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUpdateJobUsecase_Handle_With_Usecase_job_not_found_error(t *testing.T) {
	// arrange
	uc := domain.NewMockUpdateJobUsecase(t)
	uc.EXPECT().Execute(mock.Anything, mock.Anything).Return(domain2.ErrJobNotFound)
	hdl := handlers.NewUpdateJobHandler(uc)
	rec := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/jobs/2", strings.NewReader("{\"status\": \"failed\"}"))
	req.SetPathValue("id", "2")

	// act
	hdl.Handle(rec, req)

	// assert
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestUpdateJobUsecase_Handle_With_Usecase_error(t *testing.T) {
	// arrange
	uc := domain.NewMockUpdateJobUsecase(t)
	uc.EXPECT().Execute(mock.Anything, mock.Anything).Return(assert.AnError)
	hdl := handlers.NewUpdateJobHandler(uc)
	rec := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/jobs/2", strings.NewReader("{\"status\": \"failed\"}"))
	req.SetPathValue("id", "2")

	// act
	hdl.Handle(rec, req)

	// assert
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestUpdateJobUsecase_Handle_Success(t *testing.T) {
	// arrange
	uc := domain.NewMockUpdateJobUsecase(t)
	uc.EXPECT().Execute(mock.Anything, mock.Anything).Return(nil)
	hdl := handlers.NewUpdateJobHandler(uc)
	rec := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/jobs/2", strings.NewReader("{\"status\": \"failed\"}"))
	req.SetPathValue("id", "2")

	// act
	hdl.Handle(rec, req)

	// assert
	assert.Equal(t, http.StatusOK, rec.Code)
}
