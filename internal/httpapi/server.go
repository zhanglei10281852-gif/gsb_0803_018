package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	streamsvc "github.com/seed-gsb/live-segment-coordinator/internal/stream"
)

type Server struct {
	coordinator *streamsvc.Coordinator
}

func New(coordinator *streamsvc.Coordinator) http.Handler {
	server := &Server{coordinator: coordinator}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", server.health)
	mux.HandleFunc("GET /v1/streams/{stream}/state", server.getState)
	mux.HandleFunc("POST /v1/streams/{stream}/renditions/{rendition}/segments", server.ingest)
	mux.HandleFunc("POST /v1/streams/{stream}/cutover", server.cutover)
	return mux
}

func (s *Server) health(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) getState(response http.ResponseWriter, request *http.Request) {
	state, err := s.coordinator.Get(request.PathValue("stream"))
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, state)
}

func (s *Server) ingest(response http.ResponseWriter, request *http.Request) {
	var input streamsvc.IngestRequest
	if err := decodeJSON(request, &input); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"error": "invalid_json"})
		return
	}
	state, err := s.coordinator.Ingest(request.Context(), request.PathValue("stream"), request.PathValue("rendition"), input)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, state)
}

func (s *Server) cutover(response http.ResponseWriter, request *http.Request) {
	var input streamsvc.CutoverRequest
	if err := decodeJSON(request, &input); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"error": "invalid_json"})
		return
	}
	state, err := s.coordinator.Cutover(request.Context(), request.PathValue("stream"), input)
	if err != nil {
		writeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, state)
}

func decodeJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return nil
}

func writeError(response http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, streamsvc.ErrNotFound):
		writeJSON(response, http.StatusNotFound, map[string]any{"error": "stream_not_found"})
	case errors.Is(err, streamsvc.ErrRevisionConflict):
		writeJSON(response, http.StatusConflict, map[string]any{"error": "revision_conflict"})
	case errors.Is(err, streamsvc.ErrGenerationConflict):
		writeJSON(response, http.StatusConflict, map[string]any{"error": "generation_conflict"})
	case errors.Is(err, streamsvc.ErrInvalidInput), strings.Contains(err.Error(), "context"):
		writeJSON(response, http.StatusBadRequest, map[string]any{"error": "invalid_request"})
	default:
		writeJSON(response, http.StatusInternalServerError, map[string]any{"error": "internal_error"})
	}
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
