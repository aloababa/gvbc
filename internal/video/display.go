package video

import (
	"fmt"

	"github.com/hekmon/cunits/v3"
)

type Display struct {
	Width       int
	Height      int
	RefreshRate int
	ColorDepth  ColorDepth
	Timing      Timing
}

func (d Display) String() string {
	return fmt.Sprintf("%dx%d@%dHz, color depth: %s, timing: %s",
		d.Width, d.Height, d.RefreshRate, d.ColorDepth, d.Timing.String())
}

func (d Display) FrameSize() int {
	return d.Width * d.Height
}

func (d Display) EffectiveFrameSize() int {
	timing := d.Timing.Calculate(d)
	return timing.HorizontalTotal * timing.VerticalTotal
}

func (d Display) EffectivePixelRate() uint64 {
	return d.Timing.Calculate(d).PixelClock
}

func (d Display) Bandwidth() cunits.Speed {
	return cunits.Speed{Bits: cunits.Bits(d.EffectivePixelRate() * uint64(d.ColorDepth))}
}

func (d Display) DSC() cunits.Speed {
	return cunits.Speed{Bits: cunits.Bits(float64(d.Bandwidth().Bits) / (float64(d.ColorDepth) / 8))}
}

type ColorDepth int

func (c ColorDepth) String() string {
	switch c {
	case colorDepth8bit:
		return "8 bpc (24 bit/px)"
	case colorDepth10bit:
		return "10 bpc (30 bit/px)"
	case colorDepth12bit:
		return "12 bpc (36 bit/px)"
	case colorDepth16bit:
		return "16 bpc (48 bit/px)"
	}
	return ""
}

func ColorDepths() []ColorDepth {
	return []ColorDepth{
		colorDepth8bit,
		colorDepth10bit,
		colorDepth12bit,
		colorDepth16bit,
	}
}

func ColorDepth8bit() ColorDepth {
	return colorDepth8bit
}

func ColorDepth10bit() ColorDepth {
	return colorDepth10bit
}

func ColorDepth12bit() ColorDepth {
	return colorDepth12bit
}

func ColorDepth16bit() ColorDepth {
	return colorDepth16bit
}

const (
	colorDepth8bit  ColorDepth = 24
	colorDepth10bit ColorDepth = 30
	colorDepth12bit ColorDepth = 36
	colorDepth16bit ColorDepth = 48
)

type Timing interface {
	Calculate(d Display) TimingParameters
	String() string
}

type TimingParameters struct {
	HorizontalTotal int
	VerticalTotal   int
	PixelClock      uint64 // Hz
}

func Timings() []Timing {
	return []Timing{cvtrb, cvtrbv2}
}

type CVTRBTiming struct {
	Name                  string
	MinVBlankMicroseconds uint64
	HBlank                int
	HGranularity          int
	MinVFrontPorch        int
	VSync                 int    // Zero selects the aspect-ratio-dependent RB sync width.
	ClockStep             uint64 // Hz
}

func (t CVTRBTiming) Calculate(d Display) TimingParameters {
	// VESA CVT 1.2, sections 5.2 and 5.4, for progressive timings without margins.
	width := d.Width / t.HGranularity * t.HGranularity
	vSync := t.VSync
	if vSync == 0 {
		vSync = cvtVSyncLines(width, d.Height)
	}

	// floor(VMin / HPeriod) + 1, expressed in integers to preserve exact
	// boundaries. HPeriod = (1,000,000 / refresh - VMin) / height, in microseconds.
	blankTimePerSecond := t.MinVBlankMicroseconds * uint64(d.RefreshRate)
	vBlank := int(uint64(d.Height)*blankTimePerSecond/(1_000_000-blankTimePerSecond)) + 1
	const minVBackPorch = 6
	vBlank = max(vBlank, t.MinVFrontPorch+vSync+minVBackPorch)

	timing := TimingParameters{
		HorizontalTotal: width + t.HBlank,
		VerticalTotal:   d.Height + vBlank,
	}
	pixelClock := uint64(timing.HorizontalTotal) * uint64(timing.VerticalTotal) * uint64(d.RefreshRate)
	timing.PixelClock = pixelClock / t.ClockStep * t.ClockStep
	return timing
}

func cvtVSyncLines(width, height int) int {
	// Match nominal aspect ratios after rounding to RB's eight-pixel cells.
	switch {
	case width == height*4/3/8*8:
		return 4
	case width == height*16/9/8*8:
		return 5
	case width == height*16/10/8*8:
		return 6
	case width == 1280 && (height == 1024 || height == 768):
		return 7
	default:
		return 10
	}
}

func (t CVTRBTiming) String() string {
	return t.Name
}

func CVTRB() Timing {
	return cvtrb
}

func CVTRBv2() Timing {
	return cvtrbv2
}

var (
	cvtrb = CVTRBTiming{
		Name:                  "CVT-RB",
		MinVBlankMicroseconds: 460,
		HBlank:                160,
		HGranularity:          8,
		MinVFrontPorch:        3,
		ClockStep:             250_000,
	}

	cvtrbv2 = CVTRBTiming{
		Name:                  "CVT-RBv2",
		MinVBlankMicroseconds: 460,
		HBlank:                80,
		HGranularity:          1,
		MinVFrontPorch:        1,
		VSync:                 8,
		ClockStep:             1_000,
	}
)

type TransmissionMode interface {
	GetName() string
	GetBandwidth() cunits.Speed
	EffectiveBandwidth() cunits.Speed
	MaxCompressedBandwidth(colorDepth ColorDepth) cunits.Speed
	Usage(bandwidth cunits.Speed) float64
}
