package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/seed-gsb/live-segment-coordinator/internal/httpapi"
	streamsvc "github.com/seed-gsb/live-segment-coordinator/internal/stream"
)

func main() {
	address := flag.String("addr", "127.0.0.1:8080", "listen address")
	data := flag.String("data", "data/state.json", "snapshot path")
	flag.Parse()

	coordinator, err := streamsvc.NewCoordinator(streamsvc.FileStore{Path: *data})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("live segment coordinator listening on %s", *address)
	if err := http.ListenAndServe(*address, httpapi.New(coordinator)); err != nil {
		log.Fatal(err)
	}
}
