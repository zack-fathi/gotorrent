package main

import (
	"context"
	"crypto/rand"

	// "fmt"
	"log"
	"time"

	"gotorrent/metainfo"
	"gotorrent/tracker"
)

func main() {
	torrent, err := metainfo.Load("tests/test_torrent_files/debian-mac-13.8.0-amd64-netinst.iso.torrent")
	if err != nil {
		log.Fatal(err)
	}

	var peerID [20]byte
	if _, err := rand.Read(peerID[:]); err != nil {
		log.Fatal(err)
	}
	copy(peerID[:8], "-GT0001-")

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	_, err = tracker.Announce(ctx, tracker.AnnounceRequest{
		URL:        "http://tracker.opentrackr.org:1337/announce",
		InfoHash:   torrent.InfoHash,
		PeerID:     peerID,
		Port:       6881,
		Uploaded:   0,
		Downloaded: 0,
		Left:       torrent.Length,
		Compact:    true,
	})
	if err != nil {
		log.Fatal(err)
	}
}
