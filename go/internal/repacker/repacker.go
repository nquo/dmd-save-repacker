package repacker

import (
	"bytes"
	"compress/flate"
	"encoding/json"
	"errors"
	"io"
)

const MaxSaveSize = 16 << 20
const MaxJSONSize = 64 << 20

var utf8BOM = []byte{0xef, 0xbb, 0xbf}

// Unpack decodes the raw DEFLATE stream used by the Rust utility.
func Unpack(data []byte) ([]byte, error) {
	reader := flate.NewReader(bytes.NewReader(data))
	defer reader.Close()

	raw, err := io.ReadAll(io.LimitReader(reader, MaxJSONSize+1))
	if err != nil {
		return nil, errors.New("invalid DEFLATE save")
	}
	if len(raw) > MaxJSONSize {
		return nil, errors.New("unpacked save is too large")
	}
	// Unity saves can contain a UTF-8 byte order mark before the JSON.
	raw = bytes.TrimPrefix(raw, utf8BOM)
	if !json.Valid(raw) {
		return nil, errors.New("save does not contain valid JSON")
	}
	return raw, nil
}

// Pack writes raw DEFLATE, retaining the original save's UTF-8 BOM if present.
func Pack(raw, original []byte) ([]byte, error) {
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return nil, err
	}
	reader := flate.NewReader(bytes.NewReader(original))
	var prefix [3]byte
	_, _ = io.ReadFull(reader, prefix[:])
	reader.Close()

	var output bytes.Buffer
	writer, err := flate.NewWriter(&output, flate.DefaultCompression)
	if err != nil {
		return nil, err
	}
	if bytes.Equal(prefix[:], utf8BOM) {
		if _, err := writer.Write(utf8BOM); err != nil {
			writer.Close()
			return nil, err
		}
	}
	if _, err := writer.Write(compact.Bytes()); err != nil {
		writer.Close()
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

// Pretty formats JSON without changing number literals or embedded strings.
func Pretty(raw []byte) ([]byte, error) {
	var result bytes.Buffer
	if err := json.Indent(&result, raw, "", "  "); err != nil {
		return nil, err
	}
	return result.Bytes(), nil
}
