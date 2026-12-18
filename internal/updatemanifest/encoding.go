package updatemanifest

import "strings"

// The encodings a package may be compressed with (Package.Encoding).
const (
	// EncodingBrotli is RFC 7932.
	EncodingBrotli = "br"
	// EncodingZstd is RFC 8878.
	EncodingZstd = "zstd"
	// EncodingXZ is the xz container with LZMA2.
	EncodingXZ = "xz"
)

var encodedSuffixes = map[string]string{EncodingBrotli: ".br", EncodingZstd: ".zst", EncodingXZ: ".xz"}

// EncodedSuffix is the suffix the URL of a package compressed with encoding ends in, "" for an encoding this package does not know.
func EncodedSuffix(encoding string) string { return encodedSuffixes[encoding] }

// EncodingOf is the encoding the suffix of name gives, "" for none.
func EncodingOf(name string) string {
	for encoding, suffix := range encodedSuffixes {
		if strings.HasSuffix(name, suffix) {
			return encoding
		}
	}
	return ""
}
