package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/seed-gsb/live-segment-coordinator/internal/httpapi"
	streamsvc "github.com/seed-gsb/live-segment-coordinator/internal/stream"
)

func main() {
	coordinator, err := streamsvc.NewCoordinator(streamsvc.NewMemoryStore())
	if err != nil {
		fail(err)
	}
	server := httptest.NewServer(httpapi.New(coordinator))
	defer server.Close()

	payload := map[string]any{
		"submissionId": "smoke-1",
		"generation":   1,
		"segments":     []map[string]any{{"sequence": 1, "durationMs": 2000, "sha256": "digest-smoke"}},
	}
	body, _ := json.Marshal(payload)
	response, err := http.Post(server.URL+"/v1/streams/smoke/renditions/1080p/segments", "application/json", bytes.NewReader(body))
	if err != nil {
		fail(err)
	}
	defer response.Body.Close()
	responseBody, _ := io.ReadAll(response.Body)
	if response.StatusCode != http.StatusOK {
		fail(fmt.Errorf("ingest status %d: %s", response.StatusCode, responseBody))
	}
	fmt.Println("smoke ok: real HTTP ingest returned 200")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
