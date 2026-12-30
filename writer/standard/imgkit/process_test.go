package imgkit_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/yeqown/go-qrcode/writer/standard/imgkit"
)

func Test_Gray(t *testing.T) {
	t.Skipf("need human to check")

	img, err := imgkit.Read("testdata/test.png")
	assert.NoError(t, err)

	out := imgkit.Gray(img)
	assert.Equal(t, out.Bounds(), img.Bounds())
	imgkit.Save(out, "testdata/test_gray.png")
}

func TestBinaryzation(t *testing.T) {
	t.Skipf("need human to check")

	img, err := imgkit.Read("testdata/test.png")
	assert.NoError(t, err)

	out := imgkit.Binaryzation(img, 60)
	assert.Equal(t, out.Bounds(), img.Bounds())
	err = imgkit.Save(out, "testdata/test_binaryzation.png")
	assert.NoError(t, err)
}

func TestScale(t *testing.T) {
	t.Skipf("need human to check")

	img, err := imgkit.Read("testdata/test_binaryzation.png")
	assert.NoError(t, err)

	out := imgkit.Scale(img, image.Rect(0, 0, 100, 100), nil)
	assert.Equal(t, out.Bounds(), image.Rect(0, 0, 100, 100))
	err = imgkit.Save(out, "testdata/test_binaryzation_scale.png")
	assert.NoError(t, err)
}

func TestGrayAndBinaryzationNonZeroOrigin(t *testing.T) {
	// A sub-image (e.g. from cropping) has bounds that do not start at (0,0).
	src := image.NewRGBA(image.Rect(10, 20, 12, 22))
	src.Set(10, 20, color.Gray{Y: 129})
	src.Set(11, 20, color.Gray{Y: 128})
	src.Set(10, 21, color.Black)
	src.Set(11, 21, color.White)

	gray := imgkit.Gray(src)
	assert.Equal(t, src.Bounds(), gray.Bounds())
	assert.Equal(t, uint8(129), gray.GrayAt(10, 20).Y)
	assert.Equal(t, uint8(128), gray.GrayAt(11, 20).Y)
	assert.Equal(t, uint8(0), gray.GrayAt(10, 21).Y)
	assert.Equal(t, uint8(255), gray.GrayAt(11, 21).Y)

	bin := imgkit.Binaryzation(src, 128)
	assert.Equal(t, src.Bounds(), bin.Bounds())
	assert.Equal(t, color.Gray{Y: 255}, bin.At(10, 20))
	assert.Equal(t, color.Gray{Y: 0}, bin.At(11, 20))
	assert.Equal(t, color.Gray{Y: 0}, bin.At(10, 21))
	assert.Equal(t, color.Gray{Y: 255}, bin.At(11, 21))
}
