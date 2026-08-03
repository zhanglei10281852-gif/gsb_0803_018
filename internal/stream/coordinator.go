package stream

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
)

type Coordinator struct {
	store Store
	state Snapshot
}

func NewCoordinator(store Store) (*Coordinator, error) {
	snapshot, err := store.Load()
	if err != nil {
		return nil, err
	}
	return &Coordinator{store: store, state: snapshot}, nil
}

func (c *Coordinator) Ingest(ctx context.Context, streamID, rendition string, request IngestRequest) (StreamState, error) {
	if err := validateIngest(streamID, rendition, request); err != nil {
		return StreamState{}, err
	}
	if err := ctx.Err(); err != nil {
		return StreamState{}, err
	}

	state := c.state.Streams[streamID]
	if state == nil {
		state = &StreamState{
			ID:          streamID,
			Generation:  request.Generation,
			Active:      []string{rendition},
			Renditions:  make(map[string]*RenditionState),
			Submissions: make(map[string]Submission),
		}
		c.state.Streams[streamID] = state
	}

	if _, ok := state.Submissions[request.SubmissionID]; ok {
		return cloneState(state), nil
	}

	if request.Generation != state.Generation {
		state.Generation = request.Generation
	}
	if !contains(state.Active, rendition) {
		state.Active = append(state.Active, rendition)
		sort.Strings(state.Active)
	}

	r := state.Renditions[rendition]
	if r == nil {
		r = &RenditionState{Segments: make(map[int64]Segment)}
		state.Renditions[rendition] = r
	}
	for _, segment := range request.Segments {
		r.Segments[segment.Sequence] = segment
		if segment.Sequence > r.Head {
			r.Head = segment.Sequence
		}
	}

	state.Submissions[request.SubmissionID] = Submission{
		Generation:  request.Generation,
		Fingerprint: fingerprint(request),
	}
	state.Revision++
	state.Watermark = publishWatermark(state)
	if err := c.store.Save(c.state); err != nil {
		return StreamState{}, err
	}
	return cloneState(state), nil
}

func (c *Coordinator) Cutover(ctx context.Context, streamID string, request CutoverRequest) (StreamState, error) {
	if strings.TrimSpace(streamID) == "" || request.Generation <= 0 || len(request.Renditions) == 0 {
		return StreamState{}, ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return StreamState{}, err
	}
	state := c.state.Streams[streamID]
	if state == nil {
		return StreamState{}, ErrNotFound
	}
	if request.ExpectedRevision != state.Revision {
		return StreamState{}, ErrRevisionConflict
	}

	state.Generation = request.Generation
	state.Active = append([]string(nil), request.Renditions...)
	state.Revision++
	state.Watermark = publishWatermark(state)
	if err := c.store.Save(c.state); err != nil {
		return StreamState{}, err
	}
	return cloneState(state), nil
}

func (c *Coordinator) Get(streamID string) (StreamState, error) {
	state := c.state.Streams[streamID]
	if state == nil {
		return StreamState{}, ErrNotFound
	}
	return cloneState(state), nil
}

func validateIngest(streamID, rendition string, request IngestRequest) error {
	if strings.TrimSpace(streamID) == "" || strings.TrimSpace(rendition) == "" ||
		strings.TrimSpace(request.SubmissionID) == "" || request.Generation <= 0 || len(request.Segments) == 0 {
		return ErrInvalidInput
	}
	for _, segment := range request.Segments {
		if segment.Sequence <= 0 || segment.DurationMS <= 0 || strings.TrimSpace(segment.SHA256) == "" {
			return ErrInvalidInput
		}
	}
	return nil
}

func fingerprint(request IngestRequest) string {
	data, _ := json.Marshal(request)
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func publishWatermark(state *StreamState) int64 {
	var watermark int64
	for _, rendition := range state.Active {
		r := state.Renditions[rendition]
		if r != nil && r.Head > watermark {
			watermark = r.Head
		}
	}
	return watermark
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func cloneState(state *StreamState) StreamState {
	data, _ := json.Marshal(state)
	var result StreamState
	_ = json.Unmarshal(data, &result)
	return result
}
