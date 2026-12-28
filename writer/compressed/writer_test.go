package compressed

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/yeqown/go-qrcode/v2"
)

func TestNewOverwritesExistingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "qr.png")
	if err := os.WriteFile(filename, bytes.Repeat([]byte("x"), 1<<20), 0o644); err != nil {
		t.Fatal(err)
	}

	qrc, err := qrcode.New("hello")
	if err != nil {
		t.Fatal(err)
	}
	w, err := New(filename, &Option{Padding: 4, BlockSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := qrc.Save(w); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	// A PNG ends with the IEND chunk, type and CRC.
	if !bytes.HasSuffix(data, []byte("IEND\xae\x42\x60\x82")) {
		t.Errorf("old content left after the image, file is %d bytes", len(data))
	}
}
