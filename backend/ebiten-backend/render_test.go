package ebitenbackend

import (
	"image"
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"
)

func TestDrawClipBounds(t *testing.T) {
	bounds := image.Rect(10, 20, 110, 120)
	for _, tt := range []struct {
		name string
		clip imgui.Vec4
		want image.Rectangle
	}{
		{"full target", imgui.Vec4{X: 0, Y: 0, Z: 200, W: 200}, bounds},
		{"fractional clip", imgui.Vec4{X: 12.5, Y: 23.5, Z: 80.5, W: 90.5}, image.Rect(12, 23, 80, 90)},
		{"partial overlap", imgui.Vec4{X: 0, Y: 30, Z: 80, W: 150}, image.Rect(10, 30, 80, 120)},
		{"outside target", imgui.Vec4{X: 0, Y: 0, Z: 10, W: 20}, image.Rectangle{}},
		{"inverted clip", imgui.Vec4{X: 80, Y: 30, Z: 40, W: 100}, image.Rectangle{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := drawClipBounds(tt.clip, bounds); got != tt.want {
				t.Fatalf("drawClipBounds = %v, want %v", got, tt.want)
			}
		})
	}
}
