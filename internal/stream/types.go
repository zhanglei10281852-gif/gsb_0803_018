package stream

import "errors"

var (
	ErrNotFound           = errors.New("stream not found")
	ErrInvalidInput       = errors.New("invalid input")
	ErrRevisionConflict   = errors.New("revision conflict")
	ErrGenerationConflict = errors.New("generation conflict")
)

type Segment struct {
	Sequence   int64  `json:"sequence"`
	DurationMS int64  `json:"durationMs"`
	SHA256     string `json:"sha256"`
}

type IngestRequest struct {
	SubmissionID string    `json:"submissionId"`
	Generation   int64     `json:"generation"`
	Segments     []Segment `json:"segments"`
}

type CutoverRequest struct {
	ExpectedRevision int64    `json:"expectedRevision"`
	Generation       int64    `json:"generation"`
	Renditions       []string `json:"renditions"`
}

type Submission struct {
	Generation  int64  `json:"generation"`
	Fingerprint string `json:"fingerprint"`
}

type RenditionState struct {
	Head     int64             `json:"head"`
	Segments map[int64]Segment `json:"segments"`
}

type StreamState struct {
	ID          string                     `json:"id"`
	Generation  int64                      `json:"generation"`
	Revision    int64                      `json:"revision"`
	Watermark   int64                      `json:"watermark"`
	Active      []string                   `json:"active"`
	Renditions  map[string]*RenditionState `json:"renditions"`
	Submissions map[string]Submission      `json:"submissions"`
}

type Snapshot struct {
	Streams map[string]*StreamState `json:"streams"`
}

func EmptySnapshot() Snapshot {
	return Snapshot{Streams: make(map[string]*StreamState)}
}
