package tests_test

import (
	"bytes"
	"testing"

	"gotorrent/bencode"
)

func TestDecodeNestedDictionary(t *testing.T) {
	input := []byte("d1:ali1ei-2ee1:b3:a\x00b1:ci7ee")

	value, err := bencode.Decode(input)
	if err != nil {
		t.Fatalf("Decode() returned an unexpected error: %v", err)
	}

	dictionary, ok := value.(bencode.Dictionary)
	if !ok {
		t.Fatalf("top-level value has type %T, want bencode.Dictionary", value)
	}

	a, ok := dictionary["a"]
	if !ok {
		t.Fatal("dictionary is missing key a")
	}
	list, ok := a.(bencode.List)
	if !ok {
		t.Fatalf("key a has type %T, want bencode.List", a)
	}
	if len(list) != 2 {
		t.Fatalf("key a has %d items, want 2", len(list))
	}
	if list[0] != bencode.Integer(1) {
		t.Fatalf("key a item 0 = %#v, want bencode.Integer(1)", list[0])
	}
	if list[1] != bencode.Integer(-2) {
		t.Fatalf("key a item 1 = %#v, want bencode.Integer(-2)", list[1])
	}

	b, ok := dictionary["b"]
	if !ok {
		t.Fatal("dictionary is missing key b")
	}
	byteString, ok := b.(bencode.ByteString)
	if !ok {
		t.Fatalf("key b has type %T, want bencode.ByteString", b)
	}
	if byteString != bencode.ByteString("a\x00b") {
		t.Fatalf("key b = %q, want %q", byteString, bencode.ByteString("a\x00b"))
	}

	c, ok := dictionary["c"]
	if !ok {
		t.Fatal("dictionary is missing key c")
	}
	if c != bencode.Integer(7) {
		t.Fatalf("key c = %#v, want bencode.Integer(7)", c)
	}
}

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

func TestDecodeRejectsInvalidIntegers(t *testing.T) {
	tests := []string{
		"i03e",
		"i-0e",
		"i9223372036854775808e",
		"i7",
		"ie",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := bencode.Decode([]byte(input)); err == nil {
				t.Fatalf("Decode(%q) returned no error", input)
			}
		})
	}
}

func TestDecodeRejectsInvalidByteStrings(t *testing.T) {
	tests := []string{
		"03:cat",
		"x:cat",
		"5:cat",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := bencode.Decode([]byte(input)); err == nil {
				t.Fatalf("Decode(%q) returned no error", input)
			}
		})
	}
}

func TestDecodeRejectsMalformedContainers(t *testing.T) {
	tests := []string{
		"l",
		"l3:cat",
		"d",
		"d1:ai1e",
		"d1:ai1e1:bi2e",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := bencode.Decode([]byte(input)); err == nil {
				t.Fatalf("Decode(%q) returned no error", input)
			}
		})
	}
}

func TestDecodeRejectsTrailingBytes(t *testing.T) {
	if _, err := bencode.Decode([]byte("i7ex")); err == nil {
		t.Fatal("Decode() accepted unexpected trailing bytes")
	}
}

func TestDecodeRejectsUnsortedAndDuplicateDictionaryKeys(t *testing.T) {
	tests := []string{
		"d1:bi1e1:ai2ee",
		"d1:ai1e1:ai2ee",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := bencode.Decode([]byte(input)); err == nil {
				t.Fatalf("Decode(%q) returned no error", input)
			}
		})
	}
}

func TestDecodeRejectsOversizedInput(t *testing.T) {
	input := bytes.Repeat([]byte{' '}, (64<<20)+1)
	if _, err := bencode.Decode(input); err == nil {
		t.Fatal("Decode() accepted input larger than 64 MiB")
	}
}

func TestEncodeRejectsUnsupportedTypes(t *testing.T) {
	tests := []bencode.Value{
		"plain string",
		int64(7),
	}

	for _, value := range tests {
		if _, err := bencode.Encode(value); err == nil {
			t.Errorf("Encode(%T) returned no error", value)
		}
	}
}

func TestEncodeNestedDictionaryIsCanonical(t *testing.T) {
	value := bencode.Dictionary{
		"c": bencode.Integer(7),
		"b": bencode.ByteString("a\x00b"),
		"a": bencode.List{
			bencode.Integer(-2),
			bencode.Integer(1),
		},
	}

	want := []byte("d1:ali-2ei1ee1:b3:a\x00b1:ci7ee")
	encoded, err := bencode.Encode(value)
	if err != nil {
		t.Fatalf("Encode() returned an unexpected error: %v", err)
	}
	if !bytes.Equal(encoded, want) {
		t.Fatalf("Encode() = %q, want %q", encoded, want)
	}
}
