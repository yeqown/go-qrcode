package standard

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/yeqown/go-qrcode/v2"
)

func Test_stateRGBA(t *testing.T) {
	oo := defaultOutputImageOption()

	type args struct {
		v qrcode.QRValue
	}
	tests := []struct {
		name string
		args args
		want color.RGBA
	}{
		{
			name: "case 1",
			args: args{v: qrcode.QRValue_DATA_V0},
			want: oo.bgColor,
		},
		{
			name: "case 2",
			args: args{v: qrcode.QRValue_INIT_V0},
			want: oo.bgColor,
		},
		{
			name: "case 3",
			args: args{v: qrcode.QRValue_DATA_V1},
			want: oo.qrColor,
		},
		{
			name: "case 4",
			args: args{v: qrcode.QRValue_FORMAT_V1},
			want: oo.qrColor,
		},
		{
			name: "case 5",
			args: args{v: qrcode.QRValue_VERSION_V1},
			want: oo.qrColor,
		},
		{
			name: "case 6",
			args: args{v: qrcode.QRValue(0x0f)},
			want: oo.qrColor,
		},
		{
			name: "case 7",
			args: args{v: qrcode.QRValue_FINDER_V1},
			want: oo.qrColor,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := oo.translateToRGBA(tt.args.v); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("translateToRGBA() = %v, want %v", got, tt.want)
			}
		})
	}

}

func Test_hexToRGBA(t *testing.T) {
	type args struct {
		s string
	}
	tests := []struct {
		name string
		args args
		want color.RGBA
	}{
		{
			name: "case 1",
			args: args{s: "#112233"},
			want: color.RGBA{R: 17, G: 34, B: 51, A: 255},
		},
		{
			name: "case 2",
			args: args{s: "#112"},
			want: color.RGBA{R: 17, G: 17, B: 34, A: 255},
		},
		//{
		//	name: "case 3",
		//	args: args{s: "#1122331"},
		//	want: color.RGBA{},
		//}, // panic
		//{
		//	name: "case 4",
		//	args: args{s: "#11"},
		//	want: color.RGBA{},
		//}, // panic
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseFromHex(tt.args.s); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseFromHex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_parseFromColor(t *testing.T) {
	type args struct {
		c color.Color
	}
	tests := []struct {
		name string
		args args
		want color.RGBA
	}{
		{
			name: "case 0",
			args: args{
				c: color.RGBA{R: 17, G: 34, B: 51, A: 255},
			},
			want: color.RGBA{R: 17, G: 34, B: 51, A: 255},
		},
		{
			name: "case 1: Gray16 uses high 8 bits",
			args: args{
				c: color.Gray16{Y: 0x1111},
			},
			want: color.RGBA{R: 17, G: 17, B: 17, A: 255},
		},
		{
			name: "case 2: Gray16 50% gray",
			args: args{
				c: color.Gray16{Y: 0x8000},
			},
			want: color.RGBA{R: 128, G: 128, B: 128, A: 255},
		},
		{
			name: "case 3: RGBA64",
			args: args{
				c: color.RGBA64{R: 0xff00, G: 0x8000, B: 0x0000, A: 0xffff},
			},
			want: color.RGBA{R: 255, G: 128, B: 0, A: 255},
		},
		{
			name: "case 4: NRGBA premultiplied conversion",
			args: args{
				c: color.NRGBA{R: 200, G: 100, B: 50, A: 128},
			},
			want: color.RGBA{R: 100, G: 50, B: 25, A: 128},
		},
		{
			name: "case 5: CMYK",
			args: args{
				c: color.CMYK{C: 100, M: 200, Y: 50, K: 100},
			},
			want: color.RGBA{R: 94, G: 33, B: 125, A: 255},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseFromColor(tt.args.c); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseFromColor() = %v, want %v", got, tt.want)
			}
		})
	}
}
