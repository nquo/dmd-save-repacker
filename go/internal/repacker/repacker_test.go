package repacker

import (
	"bytes"
	"compress/flate"
	"io"
	"testing"
)

func TestUnpackUTF8BOM(t *testing.T) {
	const want = `{"Gold":9007199254740993,"Nested":"{\"a\":1}"}`
	for _, prefix := range []string{"", "\xef\xbb\xbf"} {
		var compressed bytes.Buffer
		writer, err := flate.NewWriter(&compressed, flate.DefaultCompression)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write([]byte(prefix + want)); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		got, err := Unpack(compressed.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Fatalf("unexpected JSON: %s", got)
		}
		packed, err := Pack(got, compressed.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		reader := flate.NewReader(bytes.NewReader(packed))
		decoded, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		if string(decoded) != prefix+want {
			t.Fatalf("unexpected repacked JSON: %s", decoded)
		}
	}
}
