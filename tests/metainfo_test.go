package tests_test

import (
	"encoding/hex"
	"testing"

	"gotorrent/metainfo"
)

func TestParseValidSingleFileMetainfo(t *testing.T) {
	pieces := make([]byte, 80)
	for i := range pieces {
		pieces[i] = byte(i)
	}

	input := append([]byte("d8:announce9:localhost4:infod6:lengthi100e4:name10:sample.bin12:piece lengthi32e6:pieces80:"), pieces...)
	input = append(input, []byte("ee")...)

	parsed, err := metainfo.Parse(input)
	if err != nil {
		t.Fatalf("Parse() returned an unexpected error: %v", err)
	}

	if parsed.Announce != "localhost" {
		t.Errorf("Announce = %q, want %q", parsed.Announce, "localhost")
	}
	if parsed.Name != "sample.bin" {
		t.Errorf("Name = %q, want %q", parsed.Name, "sample.bin")
	}
	if parsed.Length != 100 {
		t.Errorf("Length = %d, want 100", parsed.Length)
	}
	if parsed.PieceSize != 32 {
		t.Errorf("PieceSize = %d, want 32", parsed.PieceSize)
	}
	if len(parsed.Pieces) != 4 {
		t.Fatalf("Pieces count = %d, want 4", len(parsed.Pieces))
	}

	for i, piece := range parsed.Pieces {
		want := [20]byte{}
		copy(want[:], pieces[i*20:(i+1)*20])
		if piece != want {
			t.Errorf("Pieces[%d] = %x, want %x", i, piece, want)
		}
	}
}

func TestDebianTorrentFile(t *testing.T) {
	parsed, err := metainfo.Load("test_torrent_files/debian-mac-13.8.0-amd64-netinst.iso.torrent")
	if err != nil {
		t.Fatalf("Load() returned an unexpected error: %v", err)
	}

	if parsed.Name == "" {
		t.Error("Name is empty")
	}
	if parsed.Length <= 0 {
		t.Errorf("Length = %d, want a positive value", parsed.Length)
	}
	if parsed.PieceSize <= 0 {
		t.Errorf("PieceSize = %d, want a positive value", parsed.PieceSize)
	}
	if len(parsed.Pieces) == 0 {
		t.Error("Pieces is empty")
	}

	wantHashBytes, err := hex.DecodeString("e65adb81c4598503c45376251b1d935757c3b21a")
	if err != nil {
		t.Fatalf("DecodeString() returned an unexpected error: %v", err)
	}

	var wantHash [20]byte
	copy(wantHash[:], wantHashBytes)

	if parsed.InfoHash != wantHash {
		t.Errorf("InfoHash = %x, want %x", parsed.InfoHash, wantHash)
	}

	t.Logf("Name: %s", parsed.Name)
	t.Logf("Length: %d", parsed.Length)
	t.Logf("PieceSize: %d", parsed.PieceSize)
	t.Logf("InfoHash: %x", parsed.InfoHash)
}
