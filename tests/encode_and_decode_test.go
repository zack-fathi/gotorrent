package bencode_test

import (
	"testing"

	"gotorrent/bencode"
)

// func TestDecodeNestedDictionary(t *testing.T) {
// 	input := []byte("d1:ali1ei-2ee1:b3:a\x00be1:ci7ee")

// 	value, err := bencode.Decode(input)
// 	if err != nil {
// 		t.Fatalf("Decode() returned an unexpected error: %v", err)
// 	}

// 	dictionary, ok := value.(bencode.Dictionary)
// 	if !ok {
// 		t.Fatalf("top-level value has type %T, want bencode.Dictionary", value)
// 	}

// 	a, ok := dictionary["a"]
// 	if !ok {
// 		t.Fatal("dictionary is missing key a")
// 	}
// 	list, ok := a.(bencode.List)
// 	if !ok {
// 		t.Fatalf("key a has type %T, want bencode.List", a)
// 	}
// 	if len(list) != 2 {
// 		t.Fatalf("key a has %d items, want 2", len(list))
// 	}
// 	if list[0] != bencode.Integer(1) {
// 		t.Fatalf("key a item 0 = %#v, want bencode.Integer(1)", list[0])
// 	}
// 	if list[1] != bencode.Integer(-2) {
// 		t.Fatalf("key a item 1 = %#v, want bencode.Integer(-2)", list[1])
// 	}

// 	b, ok := dictionary["b"]
// 	if !ok {
// 		t.Fatal("dictionary is missing key b")
// 	}
// 	byteString, ok := b.(bencode.ByteString)
// 	if !ok {
// 		t.Fatalf("key b has type %T, want bencode.ByteString", b)
// 	}
// 	if byteString != bencode.ByteString("a\x00b") {
// 		t.Fatalf("key b = %q, want %q", byteString, bencode.ByteString("a\x00b"))
// 	}

// 	c, ok := dictionary["c"]
// 	if !ok {
// 		t.Fatal("dictionary is missing key c")
// 	}
// 	if c != bencode.Integer(7) {
// 		t.Fatalf("key c = %#v, want bencode.Integer(7)", c)
// 	}
// }

func TestEncodeNestedDictionary(t *testing.T) {
	value := bencode.Dictionary{
		"a": bencode.List{
			bencode.Integer(1),
			bencode.Integer(-2),
		},
		"b": bencode.ByteString("a\x00b"),
		"c": bencode.Integer(7),
	}
	want := []byte("d1:ali1ei-2ee1:b3:a\x00b1:ci7ee")

	encoded, err := bencode.Encode(value)
	if err != nil {
		t.Fatalf("Encode() returned an unexpected error: %v", err)
	}
	if string(encoded) != string(want) {
		t.Fatalf("Encode() = %q, want %q", encoded, want)
	}
}
