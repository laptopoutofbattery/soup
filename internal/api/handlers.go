package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
)


type Handlers struct {
	srv Services
}


func NewHandler(srv Services) Handlers {
	return Handlers{srv: srv}
}


func (h *Handlers) Scan(w http.ResponseWriter, r *http.Request) {
	var req ScanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "malformed JSON body")
		return
	}
	log.Print(req)

	if err := h.srv.Scan(r.Context(), req); err != nil {
		writeServiceError(w, fmt.Errorf("scan error: %w", err))
		return
	}

	writeJson(w, http.StatusOK, nil)
}


func (h *Handlers) GetFile(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid track id")
		return
	}

	track, err := h.srv.Get(r.Context(), FileRequest{id: id})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJson(w, http.StatusOK, track)
}


func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}

}


func writeJson(w http.ResponseWriter, status int, v any) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(status)
	if body, err := json.Marshal(v); err != nil {
		log.Printf("%v", err)
	} else {
		if _, err = w.Write(body); err != nil {
			log.Printf("%v", err)
		}
	}
}


func writeError(w http.ResponseWriter, status int, msg string) {
	writeJson(w, status, map[string]string{"error": msg})
}