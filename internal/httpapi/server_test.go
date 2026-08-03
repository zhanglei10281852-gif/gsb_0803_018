package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	streamsvc "github.com/seed-gsb/live-segment-coordinator/internal/stream"
)

func TestHealthAndIngest(t *testing.T) {
	coordinator, _ := streamsvc.NewCoordinator(streamsvc.NewMemoryStore())
	server := httptest.NewServer(New(coordinator))
	defer server.Close()

	response, err := http.Get(server.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("health status=%d", response.StatusCode)
	}

	payload := map[string]any{
		"submissionId": "origin-a-1",
		"generation":   1,
		"segments":     []map[string]any{{"sequence": 1, "durationMs": 2000, "sha256": "digest-a"}},
	}
	body, _ := json.Marshal(payload)
	ingest, err := http.Post(server.URL+"/v1/streams/live-1/renditions/1080p/segments", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer ingest.Body.Close()
	if ingest.StatusCode != http.StatusOK {
		t.Fatalf("ingest status=%d", ingest.StatusCode)
	}
}
