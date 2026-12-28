package standard

import (
	"image"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yeqown/go-qrcode/v2"
)

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

type neighbourShape struct{ got map[image.Point]uint16 }

func (s neighbourShape) Draw(ctx *DrawContext) {
	x, y := ctx.UpperLeft()
	w, h := ctx.Edge()
	s.got[image.Pt(int(x)/w, int(y)/h)] = ctx.Neighbours()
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
	shape := neighbourShape{got: map[image.Point]uint16{}}
	w := NewWithWriter(nopWriteCloser{io.Discard},
		WithQRWidth(block), WithBorderWidth(0), WithCustomShape(shape),
		WithLogoImage(logo), WithLogoSafeZone())
	require.NoError(t, qrc.Save(w))

	underLogo := func(p image.Point) bool {
		return blockOverlapsLogo(p.X, p.Y, block, 0, 0, size*block, size*block,
			logo.Bounds().Dx(), logo.Bounds().Dy())
	}

	for p, n := range shape.got {
		for flag, d := range map[uint16]image.Point{
			NTop: {0, -1}, NBot: {0, 1}, NLeft: {-1, 0}, NRight: {1, 0},
		} {
			q := p.Add(d)
			if n&flag != 0 && underLogo(q) {
				t.Fatalf("block %v reports a set neighbour %v under the logo", p, q)
			}
			// A set neighbour outside the logo must still be reported.
			if m, ok := shape.got[q]; ok && !underLogo(q) && m&NSelf != 0 && n&flag == 0 {
				t.Fatalf("block %v misses its set neighbour %v", p, q)
			}
		}
	}
}
