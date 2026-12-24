package metainfo

import (
	"crypto/sha1"
	"fmt"
	"gotorrent/bencode"
	"os"
)

type TorrentInfo struct {
	Announce  string
	Name      string
	Length    int64
	PieceSize int64
	Pieces    [][20]byte
	InfoHash  [20]byte
}

func Read(path string) ([]byte, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return []byte(""), fmt.Errorf("Error reading metadata info")
	}

	return data, nil

}

func Parse(input []byte) (*TorrentInfo, error) {
	t := &TorrentInfo{}

	decoded, err := bencode.Decode(input)
	if err != nil {
		return nil, fmt.Errorf("decode metainfo: %w", err)
	}

	top, ok := decoded.(bencode.Dictionary)
	if !ok {
		return nil, fmt.Errorf("top-level metainfo must be a dictionary")
	}

	announceValue, ok := top["announce"]
	if !ok {
		return nil, fmt.Errorf("announce field missing from metainfo")
	}
	announce, ok := announceValue.(bencode.ByteString)
	if !ok {
		return nil, fmt.Errorf("announce field must be a byte string")
	}
	if announce == "" {
		return nil, fmt.Errorf("announce field must not be empty")
	}
	t.Announce = string(announce)

	infoValue, ok := top["info"]
	if !ok {
		return nil, fmt.Errorf("info field missing from metainfo")
	}
	infoDict, ok := infoValue.(bencode.Dictionary)
	if !ok {
		return nil, fmt.Errorf("info field must be a dictionary")
	}

	if _, exists := infoDict["files"]; exists {
		return nil, fmt.Errorf("multi-file torrents are not supported")
	}

	nameValue, ok := infoDict["name"]
	if !ok {
		return nil, fmt.Errorf("name field missing from info dictionary")
	}
	name, ok := nameValue.(bencode.ByteString)
	if !ok {
		return nil, fmt.Errorf("name field must be a byte string")
	}
	if name == "" {
		return nil, fmt.Errorf("name field must not be empty")
	}
	t.Name = string(name)

	// length == total size of the file in bytes
	lengthValue, ok := infoDict["length"]
	if !ok {
		return nil, fmt.Errorf("length field missing from info dictionary")
	}
	length, ok := lengthValue.(bencode.Integer)
	if !ok {
		return nil, fmt.Errorf("length field must be an integer")
	}
	if length <= 0 {
		return nil, fmt.Errorf("length field must be greater than zero")
	}
	t.Length = int64(length)

	// piece length == max size of each chunk
	pieceSizeValue, ok := infoDict["piece length"]
	if !ok {
		return nil, fmt.Errorf("piece length field missing from info dictionary")
	}
	pieceSize, ok := pieceSizeValue.(bencode.Integer)
	if !ok {
		return nil, fmt.Errorf("piece length field must be an integer")
	}
	if pieceSize <= 0 {
		return nil, fmt.Errorf("piece length field must be greater than zero")
	}
	t.PieceSize = int64(pieceSize)

	// pieces == piece hashes that are 20 byte checksums for each chunk
	piecesValue, ok := infoDict["pieces"]
	if !ok {
		return nil, fmt.Errorf("pieces field missing from info dictionary")
	}
	pieces, ok := piecesValue.(bencode.ByteString)
	if !ok {
		return nil, fmt.Errorf("pieces field must be a byte string")
	}
	piecesBytes := []byte(pieces)
	if len(piecesBytes)%20 != 0 {
		return nil, fmt.Errorf("pieces length must be a multiple of 20 bytes")
	}

	// some chunks may not be full, but there needs to be a checksum for each chunk
	expectedPieces := t.Length / t.PieceSize
	if t.Length%t.PieceSize != 0 {
		expectedPieces++
	}
	if int64(len(piecesBytes)/20) != expectedPieces {
		return nil, fmt.Errorf("pieces count is %d, expected %d", len(piecesBytes)/20, expectedPieces)
	}

	// copy checksums over into struct
	t.Pieces = make([][20]byte, len(piecesBytes)/20)
	for i := range t.Pieces {
		copy(t.Pieces[i][:], piecesBytes[i*20:(i+1)*20])
	}

	// to get the infohash, encode the info dictionary
	encodedInfo, err := bencode.Encode(infoDict)
	if err != nil {
		return nil, fmt.Errorf("encode info dictionary: %w", err)
	}
	t.InfoHash = sha1.Sum(encodedInfo)

	return t, nil
}

func Load(path string) (*TorrentInfo, error) {
	input, err := Read(path)
	if err != nil {
		return nil, err
	}
	return Parse(input)
}
