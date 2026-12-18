// Package updateencoding decodes update packages compressed with the encodings release manifests name (updatemanifest.EncodingBrotli, EncodingZstd, EncodingXZ), for the updater's download and nsgo sign updates. A package of its own, so reading a manifest links no decoder.
package updateencoding

import (
	"fmt"
	"io"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"

	"github.com/nsgo-dev/nsgo/internal/brotli"
	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
)

// maxWindow bounds the memory a zstd frame may ask for, which zstd --long=27 stays within.
const maxWindow = 1 << 27

// NewReader reads what r holds compressed with encoding.
func NewReader(encoding string, r io.Reader) (io.ReadCloser, error) {
	switch encoding {
	case updatemanifest.EncodingBrotli:
		return io.NopCloser(brotli.NewReader(r)), nil
	case updatemanifest.EncodingZstd:
		d, err := zstd.NewReader(r, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(maxWindow))
		if err != nil {
			return nil, err
		}
		return d.IOReadCloser(), nil
	case updatemanifest.EncodingXZ:
		x, err := xz.NewReader(r)
		if err != nil {
			return nil, err
		}
		return io.NopCloser(x), nil
	}
	return nil, fmt.Errorf("encoding %q", encoding)
}
