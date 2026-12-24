package tests_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"gotorrent/tracker"
)

func TestAnnounceSendsRequiredQueryParameters(t *testing.T) {
	infoHash := [20]byte{0x00, 0x25, 0x26, 0x2f, 0xff, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	peerID := [20]byte{'-', 'G', 'T', '0', '0', '0', '1', '-', 0x00, 0x25, 0x26, 0x2f, 0xff, 1, 2, 3, 4, 5, 6, 7}

	requestSeen := make(chan error, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		checks := []struct {
			name string
			got  string
			want string
		}{
			{name: "info_hash", got: query.Get("info_hash"), want: string(infoHash[:])},
			{name: "peer_id", got: query.Get("peer_id"), want: string(peerID[:])},
			{name: "port", got: query.Get("port"), want: "6881"},
			{name: "uploaded", got: query.Get("uploaded"), want: "0"},
			{name: "downloaded", got: query.Get("downloaded"), want: "1234"},
			{name: "left", got: query.Get("left"), want: "5678"},
			{name: "compact", got: query.Get("compact"), want: "1"},
		}
		for _, check := range checks {
			if check.got != check.want {
				requestSeen <- fmt.Errorf("query parameter %s = %q, want %q", check.name, check.got, check.want)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		requestSeen <- nil
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("d8:intervali1800e5:peers0:e"))
	}))
	defer server.Close()

	_, err := tracker.Announce(context.Background(), tracker.AnnounceRequest{
		URL:        server.URL,
		InfoHash:   infoHash,
		PeerID:     peerID,
		Port:       6881,
		Uploaded:   0,
		Downloaded: 1234,
		Left:       5678,
		Compact:    true,
	})
	if err != nil {
		t.Fatalf("Announce() returned an unexpected error: %v", err)
	}
	if err := <-requestSeen; err != nil {
		t.Fatal(err)
	}
}
