package handlers

import (
	domain2 "claude_server/internal/jobs/domain"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type CreateJobHandler struct {
	uc domain2.CreateJobUsecase
}

type JobRequest struct {
	Status domain2.Status `json:"status"`
}

type JobResponse struct {
	ID        int       `json:"id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *CreateJobHandler) Handle(w http.ResponseWriter, r *http.Request) {
	var req JobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	j, err := h.uc.Execute(r.Context(), req.Status)

	if err != nil {
		if errors.Is(err, domain2.ErrJobInvalidData) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	response := JobResponse{
		ID:        j.Id,
		Status:    j.Status.String(),
		CreatedAt: j.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func NewCreateJobHandler(uc domain2.CreateJobUsecase) *CreateJobHandler {
	return &CreateJobHandler{
		uc: uc,
	}
}
