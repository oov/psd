package psd

import (
	"image"
	"image/png"
	"io/ioutil"
	"testing"
)

func TestLayerHasImage(t *testing.T) {
	for _, tt := range []struct {
		name    string
		rect    image.Rectangle
		divider int
		want    bool
	}{
		{"empty layer", image.Rectangle{}, 0, false},
		{"zero width", image.Rect(2, 1, 2, 4), 0, false},
		{"zero height", image.Rect(1, 2, 4, 2), 0, false},
		{"image", image.Rect(-1, -1, 1, 1), 0, true},
		{"folder", image.Rect(0, 0, 1, 1), 1, false},
	} {
		l := Layer{Rect: tt.rect, Picker: image.NewNRGBA(tt.rect)}
		l.SectionDividerSetting.Type = tt.divider
		if got := l.HasImage(); got != tt.want {
			t.Errorf("%s: HasImage() = %t, want %t", tt.name, got, tt.want)
		}
		if l.HasImage() {
			if err := png.Encode(ioutil.Discard, l.Picker); err != nil {
				t.Errorf("%s: %v", tt.name, err)
			}
		}
	}
}
