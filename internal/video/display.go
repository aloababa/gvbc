// Package video estimates display bandwidth and interface capacity from video
// timings, color depth, and modeled HDMI and DisplayPort transmission modes.
// It does not inspect connected hardware or negotiate link settings.
package video

import (
	"fmt"

	"github.com/hekmon/cunits/v3"
)

// Display describes a progressive video signal with three full-resolution color
// components. Callers must supply positive dimensions and refresh rate, a
// supported ColorDepth, and a non-nil Timing before calculating bandwidth.
type Display struct {
	Width       int
	Height      int
	RefreshRate int // Nominal refresh rate in Hz; clock rounding can lower the actual rate.
	ColorDepth  ColorDepth
	Timing      Timing
}

// String describes the active resolution, nominal refresh rate, depth, and timing.
func (d Display) String() string {
	return fmt.Sprintf("%dx%d@%dHz, color depth: %s, timing: %s",
		d.Width, d.Height, d.RefreshRate, d.ColorDepth, d.Timing.String())
}

// FrameSize returns the number of active pixels per frame, excluding blanking.
func (d Display) FrameSize() int {
	return d.Width * d.Height
}

// EffectiveFrameSize returns the number of pixel clocks per frame, including
// blanking and any horizontal rounding required by the timing standard.
func (d Display) EffectiveFrameSize() int {
	timing := d.Timing.Calculate(d)
	return timing.HorizontalTotal * timing.VerticalTotal
}

// EffectivePixelRate returns the rounded timing pixel clock in Hz.
// It can differ from EffectiveFrameSize multiplied by the nominal refresh rate.
func (d Display) EffectivePixelRate() uint64 {
	return d.Timing.Calculate(d).PixelClock
}

// Bandwidth returns the uncompressed video rate in bits per second, including
// blanking. Link encoding overhead is accounted for by EffectiveBandwidth on
// transmission modes, rather than added here.
func (d Display) Bandwidth() cunits.Speed {
	return cunits.Speed{Bits: cunits.Bits(d.EffectivePixelRate() * uint64(d.ColorDepth))}
}

// DSC estimates the bandwidth at a fixed compressed depth of 8 bits per pixel.
// It does not check interface support or negotiate DSC parameters with a device.
func (d Display) DSC() cunits.Speed {
	// Preserve fractional compression ratios, such as 30/8 = 3.75 for 10 bpc.
	return cunits.Speed{Bits: cunits.Bits(float64(d.Bandwidth().Bits) / (float64(d.ColorDepth) / 8))}
}

// ColorDepth stores total uncompressed bits per pixel across three components.
// For example, 10 bits per component (bpc) is represented by the value 30.
type ColorDepth int

// String formats both bits per component and bits per pixel for known depths.
// Unrecognized values produce an empty string.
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

// ColorDepths returns the supported depths in ascending order.
func ColorDepths() []ColorDepth {
	return []ColorDepth{
		colorDepth8bit,
		colorDepth10bit,
		colorDepth12bit,
		colorDepth16bit,
	}
}

// ColorDepth8bit returns 8 bpc, or 24 bits per pixel.
func ColorDepth8bit() ColorDepth {
	return colorDepth8bit
}

// ColorDepth10bit returns 10 bpc, or 30 bits per pixel.
func ColorDepth10bit() ColorDepth {
	return colorDepth10bit
}

// ColorDepth12bit returns 12 bpc, or 36 bits per pixel.
func ColorDepth12bit() ColorDepth {
	return colorDepth12bit
}

// ColorDepth16bit returns 16 bpc, or 48 bits per pixel.
func ColorDepth16bit() ColorDepth {
	return colorDepth16bit
}

const (
	colorDepth8bit  ColorDepth = 24
	colorDepth10bit ColorDepth = 30
	colorDepth12bit ColorDepth = 36
	colorDepth16bit ColorDepth = 48
)

// Timing converts active display dimensions and nominal refresh rate into frame
// totals and a pixel clock. Implementations define their own valid input range.
type Timing interface {
	Calculate(d Display) TimingParameters
	String() string
}

// TimingParameters contains the frame totals and rounded transmission clock.
type TimingParameters struct {
	HorizontalTotal int    // Pixel clocks per line, including horizontal blanking.
	VerticalTotal   int    // Lines per frame, including vertical blanking.
	PixelClock      uint64 // Pixel clocks per second (Hz).
}

// Timings returns the available timing variants in UI display order.
func Timings() []Timing {
	return []Timing{cvtrb, cvtrbv2}
}

// CVTRBTiming holds the parameters for progressive CVT reduced-blanking timings
// without margins. CVTRB and CVTRBv2 provide the configured variants.
type CVTRBTiming struct {
	Name                  string
	MinVBlankMicroseconds uint64
	HBlank                int    // Horizontal blanking in pixel clocks.
	HGranularity          int    // Active width is rounded down to a multiple of this value.
	MinVFrontPorch        int    // Minimum vertical front porch in lines.
	VSync                 int    // Zero selects the aspect-ratio-dependent RB sync width.
	ClockStep             uint64 // Hz
}

// Calculate derives frame totals and a rounded pixel clock using CVT 1.2.
// Dimensions, refresh rate, HGranularity, and ClockStep must be positive, and
// MinVBlankMicroseconds * RefreshRate must be less than 1,000,000 so a frame has
// time for active video. The shared calculator's numeric limits satisfy these
// bounds for the configured CVTRB and CVTRBv2 variants.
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
	// Use the six-line back porch from the CVT computation constants. The time
	// requirement alone can leave too few lines for sync and porches at low rates.
	const minVBackPorch = 6
	vBlank = max(vBlank, t.MinVFrontPorch+vSync+minVBackPorch)

	timing := TimingParameters{
		HorizontalTotal: width + t.HBlank,
		VerticalTotal:   d.Height + vBlank,
	}
	// Widen each operand before multiplication so 32-bit builds retain the full
	// pixel rate, then round down in Hz using the variant's required clock step.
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

// String returns the timing variant's display name.
func (t CVTRBTiming) String() string {
	return t.Name
}

// CVTRB returns the original CVT reduced-blanking variant with 160 horizontal
// blanking clocks and 250 kHz pixel-clock steps.
func CVTRB() Timing {
	return cvtrb
}

// CVTRBv2 returns CVT reduced blanking v2 with 80 horizontal blanking clocks and
// 1 kHz pixel-clock steps.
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

// TransmissionMode exposes a link's modeled capacity. Bandwidths are expressed in
// bits per second. Version-specific color-depth, HDR, and DSC capabilities are
// modeled separately by HDMI and DisplayPort.
type TransmissionMode interface {
	GetName() string
	// GetBandwidth returns raw link capacity before encoding overhead.
	GetBandwidth() cunits.Speed
	// EffectiveBandwidth returns the estimated capacity available for video.
	EffectiveBandwidth() cunits.Speed
	// MaxCompressedBandwidth expresses capacity as an equivalent uncompressed
	// video rate, assuming DSC at 8 bits per pixel.
	MaxCompressedBandwidth(colorDepth ColorDepth) cunits.Speed
	// Usage reports the supplied rate as a percentage of effective capacity.
	Usage(bandwidth cunits.Speed) float64
}
