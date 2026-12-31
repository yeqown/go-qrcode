package standard

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yeqown/go-qrcode/v2"
)

// matrixWriter keeps the matrix of a QR code.
type matrixWriter struct{ mat qrcode.Matrix }

func (w *matrixWriter) Write(mat qrcode.Matrix) error { w.mat = mat; return nil }
func (w *matrixWriter) Close() error                  { return nil }

// A black halftone image must fill each data block around its center,
// also when the block width is not a multiple of 3.
func Test_Halftone_LeavesNoGaps(t *testing.T) {
	qrc, err := qrcode.New("https://github.com/yeqown/go-qrcode")
	require.NoError(t, err)
	mw := &matrixWriter{}
	require.NoError(t, qrc.Save(mw))

	black := image.NewGray(image.Rect(0, 0, 9, 9))

	for _, width := range []int{4, 5, 8, 20, 21} {
		t.Run(fmt.Sprintf("width %d", width), func(t *testing.T) {
			opt := defaultOutputImageOption()
			for _, o := range []ImageOption{WithQRWidth(uint8(width)), WithBorderWidth(0), WithHalftoneImage(black)} {
				o.apply(opt)
			}
			img := draw(mw.mat, opt)

			gaps := 0
			mw.mat.Iterate(qrcode.IterDirection_ROW, func(x, y int, v qrcode.QRValue) {
				if v.Type() != qrcode.QRType_DATA {
					return
				}

				block := image.Rect(x*width, y*width, (x+1)*width, (y+1)*width)
				center := block.Inset(width / 3)
				for py := block.Min.Y; py < block.Max.Y; py++ {
					for px := block.Min.X; px < block.Max.X; px++ {
						want := color_BLACK
						if image.Pt(px, py).In(center) && !v.IsSet() {
							want = color_WHITE
						}
						if color.RGBAModel.Convert(img.At(px, py)) != want {
							gaps++
						}
					}
				}
			})
			assert.Zero(t, gaps, "pixels with the wrong color")
		})
	}
}
