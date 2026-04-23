package handlers

import (
	domain2 "claude_server/internal/jobs/domain"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type RetrieveJobHandler struct {
	uc domain2.RetrieveJobByIdUsecase
}

type RetrieveJobResponse struct {
	Id        int       `json:"id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *RetrieveJobHandler) Handle(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	job, err := h.uc.Execute(r.Context(), id)
	if err != nil {
		fmt.Println(err)
		if errors.Is(err, domain2.ErrJobNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	response := RetrieveJobResponse{
		Id:        job.Id,
		Status:    job.Status.String(),
		CreatedAt: job.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
	return
}

func NewRetrieveJobHandler(uc domain2.RetrieveJobByIdUsecase) *RetrieveJobHandler {
	return &RetrieveJobHandler{
		uc: uc,
	}
}
