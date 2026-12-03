package video_test

import (
	"testing"

	"github.com/aloababa/gvbc/internal/video"
)

func TestCVTTimingReferenceValues(t *testing.T) {
	// Independently calculated from VESA CVT 1.2, sections 5.2/5.4 and
	// tables 3-2/5-4, for progressive video without margins:
	// https://glenwing.github.io/docs/VESA-CVT-1.2.pdf
	// Keep literal expectations so changes to the calculation cannot change
	// the reference values along with the implementation.
	tests := []struct {
		name                   string
		timing                 video.Timing
		width, height, refresh int
		want                   video.TimingParameters
	}{
		{"1080p60 RB", video.CVTRB(), 1920, 1080, 60, video.TimingParameters{HorizontalTotal: 2080, VerticalTotal: 1111, PixelClock: 138_500_000}},
		{"1080p60 RBv2", video.CVTRBv2(), 1920, 1080, 60, video.TimingParameters{HorizontalTotal: 2000, VerticalTotal: 1111, PixelClock: 133_320_000}},
		{"4K144 RBv2", video.CVTRBv2(), 3840, 2160, 144, video.TimingParameters{HorizontalTotal: 3920, VerticalTotal: 2314, PixelClock: 1_306_206_000}},
		{"RB rounds width down to eight pixels", video.CVTRB(), 1919, 1080, 60, video.TimingParameters{HorizontalTotal: 2072, VerticalTotal: 1111, PixelClock: 138_000_000}},
		{"RBv2 retains single pixels", video.CVTRBv2(), 1919, 1080, 60, video.TimingParameters{HorizontalTotal: 1999, VerticalTotal: 1111, PixelClock: 133_253_000}},
		// At this boundary VMin/HPeriod is exactly 23; blanking must still
		// add a line, rather than merely rounding the quotient upward.
		{"exact vertical blanking boundary", video.CVTRBv2(), 848, 477, 100, video.TimingParameters{HorizontalTotal: 928, VerticalTotal: 501, PixelClock: 46_492_000}},
		// At low refresh rates, the porch/sync minima determine blanking.
		{"RB minimum 4:3", video.CVTRB(), 800, 600, 1, video.TimingParameters{HorizontalTotal: 960, VerticalTotal: 613, PixelClock: 500_000}},
		{"RB minimum 16:9", video.CVTRB(), 1920, 1080, 1, video.TimingParameters{HorizontalTotal: 2080, VerticalTotal: 1094, PixelClock: 2_250_000}},
		{"RB minimum 16:10", video.CVTRB(), 1920, 1200, 1, video.TimingParameters{HorizontalTotal: 2080, VerticalTotal: 1215, PixelClock: 2_500_000}},
		{"RB minimum 1280x1024", video.CVTRB(), 1280, 1024, 1, video.TimingParameters{HorizontalTotal: 1440, VerticalTotal: 1040, PixelClock: 1_250_000}},
		{"RB minimum 1280x768", video.CVTRB(), 1280, 768, 1, video.TimingParameters{HorizontalTotal: 1440, VerticalTotal: 784, PixelClock: 1_000_000}},
		{"RB minimum other aspect ratio", video.CVTRB(), 1000, 1000, 1, video.TimingParameters{HorizontalTotal: 1160, VerticalTotal: 1019, PixelClock: 1_000_000}},
		{"RBv2 minimum porches", video.CVTRBv2(), 1920, 1080, 1, video.TimingParameters{HorizontalTotal: 2000, VerticalTotal: 1095, PixelClock: 2_190_000}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := video.Display{Width: tt.width, Height: tt.height, RefreshRate: tt.refresh, Timing: tt.timing}
			if got := tt.timing.Calculate(d); got != tt.want {
				t.Errorf("Calculate() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDisplayBandwidthUsesRoundedClock(t *testing.T) {
	// 1080p60 RB has 2,310,880 clocks per frame, but rounds the nominal
	// 138,652,800 Hz clock down to 138,500,000 Hz before calculating bandwidth.
	d := video.Display{Width: 1920, Height: 1080, RefreshRate: 60, Timing: video.CVTRB()}
	if got := d.FrameSize(); got != 2_073_600 {
		t.Errorf("FrameSize() = %d, want 2073600", got)
	}
	if got := d.EffectiveFrameSize(); got != 2_310_880 {
		t.Errorf("EffectiveFrameSize() = %d, want 2310880", got)
	}
	if got := d.EffectivePixelRate(); got != 138_500_000 {
		t.Errorf("EffectivePixelRate() = %d, want 138500000", got)
	}
	tests := []struct {
		depth video.ColorDepth
		want  uint64
	}{
		{video.ColorDepth8bit(), 3_324_000_000},
		{video.ColorDepth10bit(), 4_155_000_000},
		{video.ColorDepth12bit(), 4_986_000_000},
		{video.ColorDepth16bit(), 6_648_000_000},
	}
	for _, tt := range tests {
		t.Run(tt.depth.String(), func(t *testing.T) {
			d.ColorDepth = tt.depth
			if got := uint64(d.Bandwidth().Bits); got != tt.want {
				t.Errorf("Bandwidth() = %d, want %d", got, tt.want)
			}
			// DSC is fixed at 8 bits per pixel for every input depth, including
			// fractional compression ratios (30/8 and 36/8).
			if got := uint64(d.DSC().Bits); got != 1_108_000_000 {
				t.Errorf("DSC() = %d, want 1108000000", got)
			}
		})
	}
}

func TestDisplayMaximumSupportedInput(t *testing.T) {
	// These are the shared calculator's upper bounds. The pixel clock exceeds
	// 32 bits, so multiplication must widen before calculating it.
	tests := []struct {
		timing    video.Timing
		wantClock uint64
		wantBits  uint64
	}{
		{video.CVTRB(), 187_634_250_000, 9_006_444_000_000},
		{video.CVTRBv2(), 186_285_107_000, 8_941_685_136_000},
	}
	for _, tt := range tests {
		t.Run(tt.timing.String(), func(t *testing.T) {
			d := video.Display{Width: 9999, Height: 9999, RefreshRate: 999, ColorDepth: video.ColorDepth16bit(), Timing: tt.timing}
			if got := d.EffectivePixelRate(); got != tt.wantClock {
				t.Errorf("EffectivePixelRate() = %d, want %d", got, tt.wantClock)
			}
			if got := uint64(d.Bandwidth().Bits); got != tt.wantBits {
				t.Errorf("Bandwidth() = %d, want %d", got, tt.wantBits)
			}
		})
	}
}
