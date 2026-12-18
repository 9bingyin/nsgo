package updateencoding

import (
	"bytes"
	"encoding/hex"
	"io"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
)

// "portable executable\n", compressed by brotli -q 11, zstd -19 and xz -9e.
var compressed = map[string]string{
	updatemanifest.EncodingBrotli: "8f0980706f727461626c652065786563757461626c650a03",
	updatemanifest.EncodingZstd:   "28b52ffd0468a10000706f727461626c652065786563757461626c650a945e404f",
	updatemanifest.EncodingXZ:     "fd377a585a000004e6d6b44604c0181421011c000000000000000000334b2be2010013706f727461626c652065786563757461626c650a0064c31fa257c53d9300013414a19276811fb6f37d010000000004595a",
}

func TestNewReaderDecodes(t *testing.T) {
	for encoding, h := range compressed {
		data, _ := hex.DecodeString(h)
		r, err := NewReader(encoding, bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", encoding, err)
		}
		got, err := io.ReadAll(r)
		r.Close()
		if err != nil || string(got) != "portable executable\n" {
			t.Errorf("%s decoded %q, %v", encoding, got, err)
		}
	}
	if _, err := NewReader("lz4", bytes.NewReader(nil)); err == nil {
		t.Error("decoded an unknown encoding")
	}
}
