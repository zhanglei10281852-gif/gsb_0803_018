package stream

import (
	"context"
	"path/filepath"
	"testing"
)

func TestIngestAndReadState(t *testing.T) {
	coordinator, err := NewCoordinator(NewMemoryStore())
	if err != nil {
		t.Fatal(err)
	}

	state, err := coordinator.Ingest(context.Background(), "concert-7", "1080p", IngestRequest{
		SubmissionID: "edge-a-1",
		Generation:   1,
		Segments:     []Segment{{Sequence: 1, DurationMS: 2000, SHA256: "digest-a"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if state.Revision != 1 || state.Watermark != 1 || state.Renditions["1080p"].Head != 1 {
		t.Fatalf("unexpected state: %#v", state)
	}

	read, err := coordinator.Get("concert-7")
	if err != nil {
		t.Fatal(err)
	}
	if read.ID != "concert-7" || read.Generation != 1 {
		t.Fatalf("unexpected read: %#v", read)
	}
}

func TestExactSubmissionRetryIsAccepted(t *testing.T) {
	coordinator, _ := NewCoordinator(NewMemoryStore())
	request := IngestRequest{
		SubmissionID: "edge-a-1",
		Generation:   1,
		Segments:     []Segment{{Sequence: 1, DurationMS: 2000, SHA256: "digest-a"}},
	}
	first, err := coordinator.Ingest(context.Background(), "concert-7", "720p", request)
	if err != nil {
		t.Fatal(err)
	}
	second, err := coordinator.Ingest(context.Background(), "concert-7", "720p", request)
	if err != nil {
		t.Fatal(err)
	}
	if first.Revision != second.Revision {
		t.Fatalf("retry advanced revision: first=%d second=%d", first.Revision, second.Revision)
	}
}

func TestFileStoreSurvivesNormalRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	first, err := NewCoordinator(FileStore{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	_, err = first.Ingest(context.Background(), "concert-7", "audio", IngestRequest{
		SubmissionID: "edge-a-1",
		Generation:   1,
		Segments:     []Segment{{Sequence: 1, DurationMS: 2000, SHA256: "digest-a"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	restarted, err := NewCoordinator(FileStore{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	state, err := restarted.Get("concert-7")
	if err != nil {
		t.Fatal(err)
	}
	if state.Revision != 1 || state.Watermark != 1 {
		t.Fatalf("restart lost state: %#v", state)
	}
}
