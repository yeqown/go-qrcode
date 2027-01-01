package standard

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yeqown/go-qrcode/v2"
)

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

// neighbourShape records each block's neighbour bits and whether it is dark.
type neighbourShape struct {
	got  map[image.Point]uint16
	dark map[image.Point]bool
}

func (s neighbourShape) Draw(ctx *DrawContext) {
	x, y := ctx.UpperLeft()
	w, h := ctx.Edge()
	p := image.Pt(int(x)/w, int(y)/h)
	s.got[p] = ctx.Neighbours()
	// Taken from the matrix, not from the bitmap the neighbour bits come from.
	r, g, b, _ := ctx.Color().RGBA()
	s.dark[p] = r == 0 && g == 0 && b == 0
}

func (s neighbourShape) DrawFinder(ctx *DrawContext) { s.Draw(ctx) }

// With a logo safe zone, the cleared cells must be the ones under the logo,
// also when the logo is not square.
func Test_LogoSafeZone_Neighbours(t *testing.T) {
	const block = 10

	qrc, err := qrcode.NewWith("https://github.com/yeqown/go-qrcode",
		qrcode.WithErrorCorrectionLevel(qrcode.ErrorCorrectionHighest))
	require.NoError(t, err)

	size := qrc.Dimension()
	logo := image.NewRGBA(image.Rect(0, 0, size*block/5, block*2))
	shape := neighbourShape{got: map[image.Point]uint16{}, dark: map[image.Point]bool{}}
	w := NewWithWriter(nopWriteCloser{io.Discard},
		WithQRWidth(block), WithBorderWidth(0), WithCustomShape(shape),
		WithLogoImage(logo), WithLogoSafeZone())
	require.NoError(t, qrc.Save(w))

	start := (image.Pt(size*block, size*block).Sub(logo.Bounds().Size())).Div(2)
	underLogo := func(p image.Point) bool {
		return blockOverlapsLogo(p.X, p.Y, block, logo.Bounds().Add(start))
	}

	for p, n := range shape.got {
		for flag, d := range map[uint16]image.Point{
			NTop: {0, -1}, NBot: {0, 1}, NLeft: {-1, 0}, NRight: {1, 0},
		} {
			q := p.Add(d)
			if n&flag != 0 && underLogo(q) {
				t.Fatalf("block %v reports a set neighbour %v under the logo", p, q)
			}
			// A dark neighbour outside the logo must still be reported.
			if shape.dark[q] && !underLogo(q) && n&flag == 0 {
				t.Fatalf("block %v misses its dark neighbour %v", p, q)
			}
		}
	}
}

func TestLogoPlacement(t *testing.T) {
	const block = 10
	qr, err := qrcode.New("Go!")
	require.NoError(t, err)
	size := qr.Dimension() * block
	red := color.RGBA{R: 255, A: 255}

	// Leave most of the logo transparent so a misplaced safe zone is visible.
	render := func(origin image.Point, top, right, bottom, left int) image.Image {
		t.Helper()
		logo := image.NewRGBA(image.Rect(0, 0, 30, 20).Add(origin))
		logo.Set(origin.X, origin.Y, red)
		var buf bytes.Buffer
		w := NewWithWriter(nopWriteCloser{&buf}, WithBuiltinImageEncoder(PNG_FORMAT),
			WithQRWidth(block), WithBorderWidth(top, right, bottom, left),
			WithLogoImage(logo), WithLogoSafeZone())
		require.NoError(t, qr.Save(w))
		img, err := png.Decode(&buf)
		require.NoError(t, err)
		return img
	}

	want := render(image.Point{}, 0, 0, 0, 0)
	require.Equal(t, red, want.At((size-30)/2, (size-20)/2))
	for _, origin := range []image.Point{{}, {64, 32}} {
		got := render(origin, 10, 20, 50, 80)
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				if got.At(x+80, y+10) != want.At(x, y) {
					t.Fatalf("logo origin %v: QR pixel (%d, %d) changed after padding", origin, x, y)
				}
			}
		}
	}
}
