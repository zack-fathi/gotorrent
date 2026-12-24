package tracker

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"
)

type AnnounceRequest struct {
	URL        string
	InfoHash   [20]byte
	PeerID     [20]byte
	Port       uint16
	Uploaded   int64
	Downloaded int64
	Left       int64
	Compact    bool
}

type AnnounceResponse struct {
	Interval time.Duration
	Peers    []net.TCPAddr
}

func Announce(ctx context.Context, request AnnounceRequest) (AnnounceResponse, error) {
	client := http.DefaultClient

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, request.URL, nil)
	if err != nil {
		return AnnounceResponse{}, fmt.Errorf("create tracker request: %w", err)
	}

	q := req.URL.Query()
	q.Set("info_hash", string(request.InfoHash[:]))
	q.Set("peer_id", string(request.PeerID[:]))
	q.Set("port", strconv.FormatUint(uint64(request.Port), 10))
	q.Set("uploaded", strconv.FormatInt(request.Uploaded, 10))
	q.Set("downloaded", strconv.FormatInt(request.Downloaded, 10))
	q.Set("left", strconv.FormatInt(request.Left, 10))
	if request.Compact {
		q.Set("compact", "1")
	} else {
		q.Set("compact", "0")
	}
	req.URL.RawQuery = q.Encode()

	resp, err := client.Do(req)
	if err != nil {
		return AnnounceResponse{}, fmt.Errorf("send tracker request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return AnnounceResponse{}, fmt.Errorf("read tracker response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return AnnounceResponse{}, fmt.Errorf("tracker returned HTTP status %s: %s", resp.Status, body)
	}

	fmt.Printf("Final URL: %s\n", req.URL.String())
	fmt.Printf("Response: %s\n", string(body))


	return AnnounceResponse{}, nil
}
