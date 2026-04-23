package handlers

import (
	"claude_server/internal/jobs/domain"
	"encoding/json"
	"net/http"
)

type RetrieveAllJobsHandler struct {
	uc domain.RetrieveAllJobsUsecase
}

type RetrieveAllJobsResponse struct {
	Jobs []domain.JobFields
}

func (h *RetrieveAllJobsHandler) Handle(w http.ResponseWriter, r *http.Request) {
	ucResponse, err := h.uc.Execute(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	output := RetrieveAllJobsResponse{Jobs: ucResponse.Jobs}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(output)
}

func NewRetrieveAllJobsHandler(uc domain.RetrieveAllJobsUsecase) *RetrieveAllJobsHandler {
	return &RetrieveAllJobsHandler{uc}
}
