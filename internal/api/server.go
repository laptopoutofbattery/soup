package api

import (
	"net/http"
)


type Server struct {
	mux *http.ServeMux
	handler *Handlers
	addr string
}


func NewServer(addr string, srv Services) *Server {
	mux := http.NewServeMux()
	handler := NewHandler(srv)

	return &Server{
		mux: mux,
		handler: &handler,
		addr: addr,
	}
}


func (server *Server) SetUpRoute() {
	server.mux.HandleFunc("GET /health", func (w http.ResponseWriter, req *http.Request) {
		writeJson(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	server.mux.HandleFunc("POST /api/scan", server.handler.Scan)
	server.mux.HandleFunc("GET /api/tracks/{id}", server.handler.GetFile)
}


func (server *Server) ListenAndServe() (error) {
	if err:= http.ListenAndServe(server.addr, server.mux); err != http.ErrServerClosed {
		return err
	}
	return nil
}