package video_test

import (
	"math"
	"testing"

	"github.com/aloababa/gvbc/internal/video"
	"github.com/hekmon/cunits/v3"
)

func TestTransmissionBandwidth(t *testing.T) {
	modes := make(map[string]video.TransmissionMode)
	for _, version := range video.DisplayPortVersions() {
		for _, mode := range version.Modes {
			modes[mode.GetName()] = mode
		}
	}
	for _, version := range video.HDMIVersions() {
		for _, mode := range version.Modes {
			modes[mode.GetName()] = mode
		}
	}
	// These fixed values express the documented capacity estimates, not
	// measured hardware throughput: 80%, 96.7%, and 88.8% respectively.
	tests := []struct {
		name                              string
		raw, effective, compressedAt10BPC uint64
	}{
		{"RBR", 6_480_000_000, 5_184_000_000, 19_440_000_000},
		{"HBR3", 32_400_000_000, 25_920_000_000, 97_200_000_000},
		{"UHBR13.5", 54_000_000_000, 52_218_000_000, 195_817_500_000},
		{"UHBR20", 80_000_000_000, 77_360_000_000, 290_100_000_000},
		{"TMDS (600 MHz)", 18_000_000_000, 14_400_000_000, 54_000_000_000},
		{"FRL 6", 48_000_000_000, 42_624_000_000, 159_840_000_000},
		{"FRL 9", 96_000_000_000, 85_248_000_000, 319_680_000_000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mode, ok := modes[tt.name]
			if !ok {
				t.Fatalf("mode %q missing from version catalogs", tt.name)
			}
			if got := uint64(mode.GetBandwidth().Bits); got != tt.raw {
				t.Errorf("GetBandwidth() = %d, want %d", got, tt.raw)
			}
			if got := uint64(mode.EffectiveBandwidth().Bits); got != tt.effective {
				t.Errorf("EffectiveBandwidth() = %d, want %d", got, tt.effective)
			}
			if got := uint64(mode.MaxCompressedBandwidth(video.ColorDepth10bit()).Bits); got != tt.compressedAt10BPC {
				t.Errorf("MaxCompressedBandwidth(10 bpc) = %d, want %d", got, tt.compressedAt10BPC)
			}
			for _, usage := range []struct {
				bits uint64
				want float64
			}{
				{0, 0},
				{tt.effective / 2, 50},
				{tt.effective, 100},
				{tt.compressedAt10BPC, 375},
			} {
				if got := mode.Usage(cunits.Speed{Bits: cunits.Bits(usage.bits)}); math.Abs(got-usage.want) > 1e-9 {
					t.Errorf("Usage(%d) = %v, want %v", usage.bits, got, usage.want)
				}
			}
		})
	}
}

func TestDisplayPortCapabilities(t *testing.T) {
	for _, dp := range video.DisplayPortVersions() {
		t.Run(dp.Version, func(t *testing.T) {
			wantHDR := dp.Version == "1.4" || dp.Version == "2.x"
			if dp.DSC != wantHDR {
				t.Errorf("DSC = %v, want %v", dp.DSC, wantHDR)
			}
			for _, depth := range video.ColorDepths() {
				want := wantHDR && depth >= video.ColorDepth10bit()
				if got := dp.CanHDR(depth); got != want {
					t.Errorf("CanHDR(%v) = %v, want %v", depth, got, want)
				}
			}
		})
	}
}

func TestHDMICapabilities(t *testing.T) {
	for _, hdmi := range video.HDMIVersions() {
		t.Run(hdmi.Version, func(t *testing.T) {
			wantDSC := hdmi.Version == "2.1" || hdmi.Version == "2.2"
			wantHDR := hdmi.Version == "2.0" || wantDSC
			legacyDepth := hdmi.Version == "1.0" || hdmi.Version == "1.1" || hdmi.Version == "1.2"
			if hdmi.DSC != wantDSC {
				t.Errorf("DSC = %v, want %v", hdmi.DSC, wantDSC)
			}
			for _, depth := range video.ColorDepths() {
				wantDepth := !legacyDepth || depth == video.ColorDepth8bit()
				if got := hdmi.CanColorDepth(depth); got != wantDepth {
					t.Errorf("CanColorDepth(%v) = %v, want %v", depth, got, wantDepth)
				}
				want := wantHDR && depth >= video.ColorDepth10bit()
				if got := hdmi.CanHDR(depth); got != want {
					t.Errorf("CanHDR(%v) = %v, want %v", depth, got, want)
				}
			}
			for _, depth := range []video.ColorDepth{0, 21, 51} {
				if hdmi.CanColorDepth(depth) {
					t.Errorf("CanColorDepth(%d) accepted depth outside supported bounds", depth)
				}
			}
		})
	}
}
