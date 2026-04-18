package handlers

import (
	"claude_server/jobs/domain"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type CreateJobHandler struct {
	uc domain.CreateJobUsecase
}

type JobRequest struct {
	Status domain.Status `json:"status"`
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
		if errors.Is(err, domain.ErrJobInvalidData) {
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

func NewCreateJobHandler(uc domain.CreateJobUsecase) *CreateJobHandler {
	return &CreateJobHandler{
		uc: uc,
	}
}
