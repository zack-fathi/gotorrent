package bencode

import (
	"bytes"
	"fmt"
	"strconv"
)

const maxDecodeSize = 64 << 20

type parser struct {
	input []byte
	pos   int
}

func Decode(input []byte) (Value, error) {

	if len(input) == 0 {
		return nil, fmt.Errorf("cannot decode empty input")
	}
	if len(input) > maxDecodeSize {
		return nil, fmt.Errorf("bencode input exceeds maximum size of %d bytes", maxDecodeSize)
	}

	decodeParser := parser{
		input: input,
		pos:   0,
	}

	value, err := decodeParser.parseValue()
	if err != nil {
		return nil, err
	}
	if decodeParser.pos != len(input) {
		return nil, fmt.Errorf("unexpected trailing bytes at offset %d", decodeParser.pos)
	}
	return value, nil

}

func (p *parser) parseValue() (Value, error) {
	if p.pos >= len(p.input) {
		return nil, fmt.Errorf("unexpected end of input at offset %d", p.pos)
	}

	next := p.input[p.pos]
	switch {
	case next == 'i':
		value, err := p.parseInteger()
		return value, err
	case next >= '0' && next <= '9':
		value, err := p.parseByteString()
		return value, err
	case next == 'l':
		value, err := p.parseList()
		return value, err
	case next == 'd':
		value, err := p.parseDictionary()
		return value, err
	default:
		return nil, fmt.Errorf("unsupported bencode type at offset %d", p.pos)
	}

}

func (p *parser) parseInteger() (Integer, error) {
	end, found := p.findByte(p.pos+1, 'e')
	if !found {
		return 0, fmt.Errorf("unterminated integer at offset %d", p.pos)
	}

	text := p.input[p.pos+1 : end]
	if len(text) == 0 {
		return 0, fmt.Errorf("empty integer at offset %d", p.pos)
	}

	if len(text) == 2 && text[0] == '-' && text[1] == '0' {
		return 0, fmt.Errorf("negative zero at offset %d", p.pos)
	}

	start := 0
	if text[0] == '-' {
		start = 1
		if len(text) == 1 {
			return 0, fmt.Errorf("invalid integer at offset %d", p.pos)
		}
	}

	if len(text)-start > 1 && text[start] == '0' {
		return 0, fmt.Errorf("integer has leading zero at offset %d", p.pos)
	}

	for _, digit := range text[start:] {
		if digit < '0' || digit > '9' {
			return 0, fmt.Errorf("invalid integer at offset %d", p.pos)
		}
	}

	parsed, err := strconv.ParseInt(string(text), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("integer outside int64 range at offset %d", p.pos)
	}

	p.pos = end + 1
	return Integer(parsed), nil
}

func (p *parser) parseByteString() (ByteString, error) {

	end, found := p.findByte(p.pos, ':')
	if !found {
		return "", fmt.Errorf("unterminated byte string length at offset %d", p.pos)
	}

	lengthText := p.input[p.pos:end]
	if len(lengthText) > 1 && lengthText[0] == '0' {
		return "", fmt.Errorf("byte string length has leading zero at offset %d", p.pos)
	}

	length, err := strconv.ParseInt(string(lengthText), 10, 64)
	if err != nil {
		return "", fmt.Errorf("invalid byte string length at offset %d", p.pos)
	}

	if length < 0 {
		return "", fmt.Errorf("negative byte string length at offset %d", p.pos)
	}
	if length > maxDecodeSize {
		return "", fmt.Errorf("byte string length exceeds maximum size of %d bytes at offset %d", maxDecodeSize, p.pos)
	}

	payloadStart := end + 1
	payloadEnd := payloadStart + int(length)

	if payloadEnd > len(p.input) {
		return "", fmt.Errorf("truncated byte string at offset %d", p.pos)
	}

	decodedString := ByteString(p.input[payloadStart:payloadEnd])
	p.pos = payloadEnd

	return decodedString, nil

}

func (p *parser) parseList() (List, error) {

	p.pos++
	items := make(List, 0)

	for p.pos < len(p.input) {
		if p.input[p.pos] == 'e' {
			p.pos++
			return items, nil
		}

		item, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return nil, fmt.Errorf("unterminated list at offset %d", p.pos)
}

func (p *parser) parseDictionary() (Dictionary, error) {

	p.pos++
	items := make(Dictionary)
	previousKey := ""
	hasPreviousKey := false

	for p.pos < len(p.input) {
		if p.input[p.pos] == 'e' {
			p.pos++
			return items, nil
		}

		keyValue, err := p.parseByteString()
		if err != nil {
			return nil, fmt.Errorf("dictionary key: %w", err)
		}
		key := string(keyValue)

		if hasPreviousKey {
			if key == previousKey {
				return nil, fmt.Errorf("duplicate dictionary key %q", key)
			}
			if key < previousKey {
				return nil, fmt.Errorf("dictionary keys are not sorted: %q appears after %q", key, previousKey)
			}
		}
		previousKey = key
		hasPreviousKey = true

		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}

		items[key] = value
	}

	return nil, fmt.Errorf("unterminated dictionary at offset %d", p.pos)

}

func (p *parser) findByte(start int, delimiter byte) (int, bool) {

	if start < 0 || start >= len(p.input) {
		return -1, false
	}

	relative := bytes.IndexByte(p.input[start:], delimiter)
	if relative == -1 {
		return -1, false
	}
	return start + relative, true
}
