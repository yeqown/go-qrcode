package shapes

import (
	"bytes"
	"image/png"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"
)

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

func renderWithBlockShape(t *testing.T, drawBlock func(ctx *standard.DrawContext)) ([]byte, int) {
	t.Helper()

	qrc, err := qrcode.New("https://github.com/yeqown/go-qrcode")
	require.NoError(t, err)

	var buf bytes.Buffer
	w := standard.NewWithWriter(
		nopWriteCloser{&buf},
		standard.WithQRWidth(10),
		standard.WithBorderWidth(0),
		standard.WithBuiltinImageEncoder(standard.PNG_FORMAT),
		standard.WithCustomShape(Assemble(SquareFinder(), drawBlock)),
	)
	require.NoError(t, qrc.Save(w))

	img, err := png.Decode(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)

	bounds := img.Bounds()
	darkPixels := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r < 0x8000 && g < 0x8000 && b < 0x8000 {
				darkPixels++
			}
		}
	}

	return buf.Bytes(), darkPixels
}

func Test_HStripeBlock_RespectsStripeRatio(t *testing.T) {
	imgNarrow, darkNarrow := renderWithBlockShape(t, HStripeBlock(0.6))
	imgDefault, darkDefault := renderWithBlockShape(t, HStripeBlock(0.85))
	imgWide, darkWide := renderWithBlockShape(t, HStripeBlock(1.0))

	assert.NotEqual(t, imgNarrow, imgDefault, "stripeRatio 0.6 and 0.85 should produce different images")
	assert.NotEqual(t, imgDefault, imgWide, "stripeRatio 0.85 and 1.0 should produce different images")
	assert.Less(t, darkNarrow, darkDefault, "wider stripeRatio should render more dark pixels")
	assert.Less(t, darkDefault, darkWide, "wider stripeRatio should render more dark pixels")

	imgBelowMin, _ := renderWithBlockShape(t, HStripeBlock(0.2))
	imgAboveMax, _ := renderWithBlockShape(t, HStripeBlock(1.5))
	assert.Equal(t, imgDefault, imgBelowMin, "out-of-range low stripeRatio should fall back to 0.85")
	assert.Equal(t, imgDefault, imgAboveMax, "out-of-range high stripeRatio should fall back to 0.85")
}

func Test_VStripeBlock_RespectsStripeRatio(t *testing.T) {
	imgNarrow, darkNarrow := renderWithBlockShape(t, VStripeBlock(0.6))
	imgDefault, darkDefault := renderWithBlockShape(t, VStripeBlock(0.85))
	imgWide, darkWide := renderWithBlockShape(t, VStripeBlock(1.0))

	assert.Less(t, darkNarrow, darkDefault)
	assert.Less(t, darkDefault, darkWide)
	assert.NotEqual(t, imgNarrow, imgWide)

	imgBelowMin, _ := renderWithBlockShape(t, VStripeBlock(0.2))
	imgAboveMax, _ := renderWithBlockShape(t, VStripeBlock(1.5))
	assert.Equal(t, imgDefault, imgBelowMin)
	assert.Equal(t, imgDefault, imgAboveMax)
}
