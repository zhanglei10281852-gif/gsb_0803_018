# Live Segment Coordinator

Live Segment Coordinator is a small Go backend used by a live media pipeline to
record segment announcements from multiple renditions and expose a stream-wide
publish watermark. The service has no frontend and uses only the Go standard
library.

## Run

```powershell
go test ./...
go run ./cmd/server -addr 127.0.0.1:8080 -data .\data\state.json
```

`GET /health` reports service health. The API accepts segment announcements at
`POST /v1/streams/{stream}/renditions/{rendition}/segments`, reads current state
at `GET /v1/streams/{stream}/state`, and changes the active producer generation
at `POST /v1/streams/{stream}/cutover`.

An announcement looks like this:

```json
{
  "submissionId": "ingest-a-1042",
  "generation": 1,
  "segments": [
    {"sequence": 1, "durationMs": 2000, "sha256": "sha256-a"}
  ]
}
```

The repository includes basic service and HTTP tests plus a real HTTP smoke
entrypoint. It deliberately keeps storage and coordination code separate so
that operational consistency work does not have to move into route handlers.
