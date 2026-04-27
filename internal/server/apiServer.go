package server

import (
	handlers2 "claude_server/internal/jobs/handlers"
	"net/http"
)

type ApiServer struct {
	mux                    *http.ServeMux
	CreateJobHandler       *handlers2.CreateJobHandler
	RetrieveJobHandler     *handlers2.RetrieveJobHandler
	RetrieveAllJobsHandler *handlers2.RetrieveAllJobsHandler
	UpdateJobHandler       *handlers2.UpdateJobHandler
}

func (api *ApiServer) Run(addr string) error {
	api.mux.HandleFunc("POST /jobs", api.CreateJobHandler.Handle)
	api.mux.HandleFunc("GET /jobs", api.RetrieveAllJobsHandler.Handle)
	api.mux.HandleFunc("GET /jobs/{id}", api.RetrieveJobHandler.Handle)
	api.mux.HandleFunc("PUT /jobs/{id}", api.UpdateJobHandler.Handle)

	return http.ListenAndServe(addr, api.mux)
}

func NewApiServer(createJobHandler *handlers2.CreateJobHandler, retrieveJobHandler *handlers2.RetrieveJobHandler, retrieveAllHandler *handlers2.RetrieveAllJobsHandler, updateJobHandler *handlers2.UpdateJobHandler) *ApiServer {
	return &ApiServer{
		mux:                    http.NewServeMux(),
		CreateJobHandler:       createJobHandler,
		RetrieveJobHandler:     retrieveJobHandler,
		RetrieveAllJobsHandler: retrieveAllHandler,
		UpdateJobHandler:       updateJobHandler,
	}
}
