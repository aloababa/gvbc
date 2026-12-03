package video

import (
	"strings"

	"github.com/hekmon/cunits/v3"
)

// DisplayPort describes modeled capabilities and transmission modes for a
// protocol version, rather than the capabilities of a particular device.
type DisplayPort struct {
	Version string
	DSC     bool
	HDR     bool
	Modes   []TransmissionMode
}

// CanHDR checks the version's HDR flag and a minimum depth of 10 bpc.
// Bandwidth and endpoint support must be checked separately.
func (d DisplayPort) CanHDR(colorDepth ColorDepth) bool {
	if d.HDR {
		if colorDepth >= colorDepth10bit {
			return true
		}
	}
	return false
}

// DisplayPortVersions returns shared version data, newest first. The returned
// slice and its Modes slices are not copies; sorting them changes shared order.
func DisplayPortVersions() []DisplayPort {
	return displayPortVersions
}

var displayPortVersions = []DisplayPort{
	{
		Version: "2.x",
		DSC:     true,
		HDR:     true,
		Modes:   []TransmissionMode{uhbr20, uhbr135, uhbr10},
	},
	{
		Version: "1.4",
		DSC:     true,
		HDR:     true,
		Modes:   []TransmissionMode{hbr3},
	},
	{
		Version: "1.3",
		DSC:     false,
		HDR:     false,
		Modes:   []TransmissionMode{hbr3},
	},
	{
		Version: "1.2",
		DSC:     false,
		HDR:     false,
		Modes:   []TransmissionMode{hbr2},
	},
	{
		Version: "1.1",
		DSC:     false,
		HDR:     false,
		Modes:   []TransmissionMode{hbr},
	},
	{
		Version: "1.0",
		DSC:     false,
		HDR:     false,
		Modes:   []TransmissionMode{hbr, rbr},
	},
}

var _ TransmissionMode = DisplayPortTransmissionMode{}

// DisplayPortTransmissionMode describes aggregate capacity across four lanes.
// Name identifies UHBR modes when selecting the effective-bandwidth estimate.
type DisplayPortTransmissionMode struct {
	Name         string
	MaxBandwidth cunits.Speed // Raw capacity before encoding overhead.
}

// GetName returns the mode label used in compatibility tables.
func (m DisplayPortTransmissionMode) GetName() string {
	return m.Name
}

// GetBandwidth returns raw link capacity in bits per second.
func (m DisplayPortTransmissionMode) GetBandwidth() cunits.Speed {
	return m.MaxBandwidth
}

// EffectiveBandwidth applies the model's usable-capacity estimates: 96.7% for
// UHBR modes and 80% for RBR/HBR modes. It is not a negotiated hardware rate.
func (m DisplayPortTransmissionMode) EffectiveBandwidth() cunits.Speed {
	if strings.Contains(m.Name, "UHBR") {
		return cunits.Speed{Bits: cunits.Bits(float64(m.MaxBandwidth.Bits) * (96.7 / 100.0))}
	}
	return cunits.Speed{Bits: cunits.Bits(float64(m.MaxBandwidth.Bits) * (80.0 / 100.0))}
}

// MaxCompressedBandwidth returns the equivalent uncompressed rate that would
// fit at 8 compressed bits per pixel. It does not check the version's DSC flag.
func (m DisplayPortTransmissionMode) MaxCompressedBandwidth(colorDepth ColorDepth) cunits.Speed {
	return cunits.Speed{Bits: cunits.Bits(float64(m.EffectiveBandwidth().Bits) * float64(colorDepth) / 8)}
}

// Usage returns the supplied rate as a percentage of effective link capacity.
// The UI supplies uncompressed bandwidth, so DSC-compatible rows can exceed 100%.
func (m DisplayPortTransmissionMode) Usage(bandwidth cunits.Speed) float64 {
	return float64(bandwidth.Bits*100) / float64(m.EffectiveBandwidth().Bits)
}

var (
	rbr = DisplayPortTransmissionMode{
		Name:         "RBR",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(6.48)},
	}
	hbr = DisplayPortTransmissionMode{
		Name:         "HBR",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(10.8)},
	}
	hbr2 = DisplayPortTransmissionMode{
		Name:         "HBR2",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(21.6)},
	}
	hbr3 = DisplayPortTransmissionMode{
		Name:         "HBR3",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(32.4)},
	}
	uhbr10 = DisplayPortTransmissionMode{
		Name:         "UHBR10",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(40)},
	}
	uhbr135 = DisplayPortTransmissionMode{
		Name:         "UHBR13.5",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(54)},
	}
	uhbr20 = DisplayPortTransmissionMode{
		Name:         "UHBR20",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(80)},
	}
)
