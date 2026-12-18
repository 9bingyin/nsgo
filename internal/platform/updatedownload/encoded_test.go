package updatedownload

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// brotliPackage is "portable executable\n" compressed with Brotli, and brotliZeros 4096 zero bytes.
var (
	brotliPackage = mustHex("8f0980706f727461626c652065786563757461626c650a03")
	brotliZeros   = mustHex("1fff0ff82700e2b14020f70000")
)

func mustHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

// encodedFixture is an update whose package, decoded, is body, served as encoded.
func encodedFixture(t *testing.T, encoded, body []byte) driver.Update {
	t.Helper()
	u := updateFixture(t, "https://example.com/hello-2.0.exe.br", body)
	sum := sha256.Sum256(encoded)
	u.Encoding, u.EncodedSize, u.EncodedSHA256 = "br", int64(len(encoded)), fmt.Sprintf("%x", sum)
	return u
}

func serve(body []byte) {
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		return &imageload.Response{Status: 200, Body: body}, nil
	}
}

func TestDownloadDecodesBrotliPackage(t *testing.T) {
	saveHTTPGlobals(t)
	body := []byte("portable executable\n")
	u := encodedFixture(t, brotliPackage, body)
	serve(brotliPackage)
	var inspected []string
	VerifyPackage = func(f *os.File, _ driver.Update) error {
		b, err := io.ReadAll(f)
		inspected = append(inspected, string(b))
		return err
	}
	dir := privateStagingDir(t)
	path, err := Download(context.Background(), u, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != string(body) {
		t.Fatalf("staged %q, %v", got, err)
	}
	if !strings.HasSuffix(path, ".exe") {
		t.Errorf("staged %s keeps no .exe suffix", filepath.Base(path))
	}
	if v, ok := LookupVerified(path); !ok || v.SHA256 != u.SHA256 || v.Size != u.Size {
		t.Errorf("LookupVerified = %+v, %v", v, ok)
	}
	if len(inspected) != 1 || inspected[0] != string(body) {
		t.Errorf("VerifyPackage read %q, want the decoded package alone", inspected)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("staging dir holds %v, want the decoded package alone", entries)
	}
}

func TestDownloadRejectsBrotliPackages(t *testing.T) {
	body := []byte("portable executable\n")
	for name, tc := range map[string]struct {
		served []byte
		update driver.Update
		want   string
	}{
		"other compressed bytes": {brotliZeros, encodedFixture(t, brotliPackage, body), "size"},
		// The signed compressed file decodes to more than the package: decoding stops past its size.
		"decodes to more":        {brotliZeros, encodedFixture(t, brotliZeros, body), "size"},
		"decodes to other bytes": {brotliPackage, encodedFixture(t, brotliPackage, []byte("portable executablE\n")), "SHA-256"},
		"unknown encoding": {brotliPackage, func() driver.Update {
			u := encodedFixture(t, brotliPackage, body)
			u.Encoding = "zstd"
			return u
		}(), "encoding"},
	} {
		t.Run(name, func(t *testing.T) {
			saveHTTPGlobals(t)
			serve(tc.served)
			dir := privateStagingDir(t)
			if _, err := Download(context.Background(), tc.update, dir, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want an error about %s", err, tc.want)
			}
			if entries, _ := os.ReadDir(dir); len(entries) != 0 {
				t.Errorf("left %v", entries)
			}
		})
	}
}
