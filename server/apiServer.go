package server

import (
	"claude_server/jobs/handlers"
	"net/http"
)

type ApiServer struct {
	mux              *http.ServeMux
	CreateJobHandler *handlers.CreateJobHandler
}

func (api *ApiServer) Run(addr string) error {
	api.mux.HandleFunc("POST /jobs", api.CreateJobHandler.Handle)
	return http.ListenAndServe(addr, api.mux)
}

func NewApiServer(createJobHandler *handlers.CreateJobHandler) *ApiServer {
	return &ApiServer{
		mux:              http.NewServeMux(),
		CreateJobHandler: createJobHandler,
	}
}
