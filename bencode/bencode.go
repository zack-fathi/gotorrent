package bencode

import (
	"fmt"
	"slices"
	"strconv"
)

type Value any

type ByteString string
type Integer int64
type List []Value
type Dictionary map[string]Value

func Encode(value Value) ([]byte, error) {
	switch val := value.(type) {
	case ByteString:
		return encodeByteString(val), nil
	case Integer:
		return encodeInteger(val), nil
	case List:
		return encodeList(val)
	case Dictionary:
		return encodeDictionary(val)
	default:
		return nil, fmt.Errorf("unsupported bencode value type %T", value)
	}
}

func encodeByteString(value ByteString) []byte {
	return []byte(strconv.Itoa(len(value)) + ":" + string(value))
}

func encodeInteger(value Integer) []byte {
	return []byte("i" + strconv.FormatInt(int64(value), 10) + "e")
}

func encodeList(value List) ([]byte, error) {
	encodedList := []byte("l")
	for index, element := range value {
		encodedElement, err := Encode(element)
		if err != nil {
			return nil, fmt.Errorf("encode list element %d: %w", index, err)
		}
		encodedList = append(encodedList, encodedElement...)
	}

	return append(encodedList, 'e'), nil
}

func encodeDictionary(values Dictionary) ([]byte, error) {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	encodedDict := []byte("d")

	for _, key := range keys {
		encodedDict = append(encodedDict, encodeByteString(ByteString(key))...)

		encodedElement, err := Encode(values[key])
		if err != nil {
			return nil, fmt.Errorf("encode dictionary key %q: %w", key, err)
		}
		encodedDict = append(encodedDict, encodedElement...)
	}

	return append(encodedDict, 'e'), nil
}
