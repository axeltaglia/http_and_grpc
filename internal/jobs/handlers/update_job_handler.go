package handlers

import (
	"claude_server/internal/jobs/domain"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type UpdateJobHandler struct {
	uc domain.UpdateJobUsecase
}

type UpdateJobRequest struct {
	Status domain.Status `json:"status"`
}

func (h *UpdateJobHandler) Handle(w http.ResponseWriter, r *http.Request) {
	jobIdStr := r.PathValue("id")
	jobId, err := strconv.Atoi(jobIdStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	req := UpdateJobRequest{}
	dErr := json.NewDecoder(r.Body).Decode(&req)
	if dErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	ucErr := h.uc.Execute(r.Context(), domain.UpdateJobUsecaseInput{
		Id:     jobId,
		Status: req.Status,
	})

	if ucErr != nil {
		if errors.Is(ucErr, domain.ErrInvalidStatus) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if errors.Is(ucErr, domain.ErrJobNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func NewUpdateJobHandler(u domain.UpdateJobUsecase) *UpdateJobHandler {
	return &UpdateJobHandler{u}
}
