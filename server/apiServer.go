package server

import (
	"claude_server/jobs/handlers"
	"net/http"
)

type ApiServer struct {
	mux                *http.ServeMux
	CreateJobHandler   *handlers.CreateJobHandler
	RetrieveJobHandler *handlers.RetrieveJobHandler
}

func (api *ApiServer) Run(addr string) error {
	api.mux.HandleFunc("POST /jobs", api.CreateJobHandler.Handle)
	api.mux.HandleFunc("GET /jobs/{id}", api.RetrieveJobHandler.Handle)

	return http.ListenAndServe(addr, api.mux)
}

func NewApiServer(createJobHandler *handlers.CreateJobHandler, retrieveJobHandler *handlers.RetrieveJobHandler) *ApiServer {
	return &ApiServer{
		mux:                http.NewServeMux(),
		CreateJobHandler:   createJobHandler,
		RetrieveJobHandler: retrieveJobHandler,
	}
}
