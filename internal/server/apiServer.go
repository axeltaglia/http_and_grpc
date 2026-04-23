package server

import (
	handlers2 "claude_server/internal/jobs/handlers"
	"net/http"
)

type ApiServer struct {
	mux                *http.ServeMux
	CreateJobHandler   *handlers2.CreateJobHandler
	RetrieveJobHandler *handlers2.RetrieveJobHandler
}

func (api *ApiServer) Run(addr string) error {
	api.mux.HandleFunc("POST /jobs", api.CreateJobHandler.Handle)
	api.mux.HandleFunc("GET /jobs/{id}", api.RetrieveJobHandler.Handle)

	return http.ListenAndServe(addr, api.mux)
}

func NewApiServer(createJobHandler *handlers2.CreateJobHandler, retrieveJobHandler *handlers2.RetrieveJobHandler) *ApiServer {
	return &ApiServer{
		mux:                http.NewServeMux(),
		CreateJobHandler:   createJobHandler,
		RetrieveJobHandler: retrieveJobHandler,
	}
}
