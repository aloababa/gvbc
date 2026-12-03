package video

import (
	"strings"

	"github.com/hekmon/cunits/v3"
)

// HDMI describes modeled capabilities and transmission modes for a protocol
// version. These flags do not describe the capabilities of a connected device.
type HDMI struct {
	Version       string
	DSC           bool
	HDR           bool
	MaxColorDepth ColorDepth // Total bits per pixel, not bits per component.
	Modes         []TransmissionMode
}

// CanColorDepth checks whether the depth is within the version's modeled range.
// HDMI 1.0-1.2 are limited to 8 bpc; the later versions modeled here allow 16 bpc.
func (h HDMI) CanColorDepth(colorDepth ColorDepth) bool {
	return colorDepth >= colorDepth8bit && colorDepth <= h.MaxColorDepth
}

// CanHDR checks the version's HDR flag and a minimum depth of 10 bpc.
// It does not check color-depth limits, bandwidth, or endpoint support.
func (h HDMI) CanHDR(colorDepth ColorDepth) bool {
	if h.HDR {
		if colorDepth >= colorDepth10bit {
			return true
		}
	}
	return false
}

// HDMIVersions returns shared version data, newest first. The returned slice and
// its Modes slices are not copies; sorting them changes shared order.
func HDMIVersions() []HDMI {
	return hdmiVersions
}

var hdmiVersions = []HDMI{
	{
		Version:       "2.2",
		MaxColorDepth: colorDepth16bit,
		DSC:           true,
		HDR:           true,
		Modes: []TransmissionMode{
			frl9g, frl18g, frl24g, frl32g, frl40g, frl48g, frl64g, frl80g, frl96g,
		},
	},
	{
		Version:       "2.1",
		MaxColorDepth: colorDepth16bit,
		DSC:           true,
		HDR:           true,
		Modes: []TransmissionMode{
			frl9g, frl18g, frl24g, frl32g, frl40g, frl48g,
		},
	},
	{
		Version:       "2.0",
		MaxColorDepth: colorDepth16bit,
		DSC:           false,
		HDR:           true,
		Modes: []TransmissionMode{
			tmds165, tmds340, tmds600,
		},
	},
	{
		Version:       "1.4",
		MaxColorDepth: colorDepth16bit,
		DSC:           false,
		HDR:           false,
		Modes: []TransmissionMode{
			tmds165, tmds340,
		},
	},
	{
		Version:       "1.3",
		MaxColorDepth: colorDepth16bit,
		DSC:           false,
		HDR:           false,
		Modes: []TransmissionMode{
			tmds165, tmds340,
		},
	},
	{
		Version:       "1.2",
		MaxColorDepth: colorDepth8bit,
		DSC:           false,
		HDR:           false,
		Modes: []TransmissionMode{
			tmds165,
		},
	},
	{
		Version:       "1.1",
		MaxColorDepth: colorDepth8bit,
		DSC:           false,
		HDR:           false,
		Modes: []TransmissionMode{
			tmds165,
		},
	},
	{
		Version:       "1.0",
		MaxColorDepth: colorDepth8bit,
		DSC:           false,
		HDR:           false,
		Modes: []TransmissionMode{
			tmds165,
		},
	},
}

var _ TransmissionMode = HDMITransmissionMode{}

// HDMITransmissionMode describes aggregate TMDS or FRL link capacity.
// Name identifies FRL modes when selecting the effective-bandwidth estimate.
type HDMITransmissionMode struct {
	Name         string
	MaxBandwidth cunits.Speed // Raw capacity before encoding overhead.
}

// GetName returns the mode label used in compatibility tables.
func (m HDMITransmissionMode) GetName() string {
	return m.Name
}

// GetBandwidth returns raw link capacity in bits per second.
func (m HDMITransmissionMode) GetBandwidth() cunits.Speed {
	return m.MaxBandwidth
}

// EffectiveBandwidth applies the model's usable-capacity estimates: 88.8% for
// FRL modes and 80% for TMDS modes. It is not a negotiated hardware rate.
func (m HDMITransmissionMode) EffectiveBandwidth() cunits.Speed {
	if strings.Contains(m.Name, "FRL") {
		return cunits.Speed{Bits: cunits.Bits(float64(m.MaxBandwidth.Bits) * (88.8 / 100.0))}
	}
	return cunits.Speed{Bits: cunits.Bits(float64(m.MaxBandwidth.Bits) * (80.0 / 100.0))}
}

// MaxCompressedBandwidth returns the equivalent uncompressed rate that would
// fit at 8 compressed bits per pixel. It does not check the version's DSC flag.
func (m HDMITransmissionMode) MaxCompressedBandwidth(colorDepth ColorDepth) cunits.Speed {
	return cunits.Speed{Bits: cunits.Bits(float64(m.EffectiveBandwidth().Bits) * float64(colorDepth) / 8)}
}

// Usage returns the supplied rate as a percentage of effective link capacity.
// The UI supplies uncompressed bandwidth, so DSC-compatible rows can exceed 100%.
func (m HDMITransmissionMode) Usage(bandwidth cunits.Speed) float64 {
	return float64(bandwidth.Bits*100) / float64(m.EffectiveBandwidth().Bits)
}

var (
	tmds165 = HDMITransmissionMode{
		Name:         "TMDS (165 MHz)",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(4.95)},
	}
	tmds340 = HDMITransmissionMode{
		Name:         "TMDS (340 MHz)",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(10.20)},
	}
	tmds600 = HDMITransmissionMode{
		Name:         "TMDS (600 MHz)",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(18.00)},
	}
	frl9g = HDMITransmissionMode{
		Name:         "FRL 1",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(9.00)},
	}
	frl18g = HDMITransmissionMode{
		Name:         "FRL 2",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(18.00)},
	}
	frl24g = HDMITransmissionMode{
		Name:         "FRL 3",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(24.00)},
	}
	frl32g = HDMITransmissionMode{
		Name:         "FRL 4",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(32.00)},
	}
	frl40g = HDMITransmissionMode{
		Name:         "FRL 5",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(40.00)},
	}
	frl48g = HDMITransmissionMode{
		Name:         "FRL 6",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(48.00)},
	}
	frl64g = HDMITransmissionMode{
		Name:         "FRL 7",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(64.00)},
	}
	frl80g = HDMITransmissionMode{
		Name:         "FRL 8",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(80.00)},
	}
	frl96g = HDMITransmissionMode{
		Name:         "FRL 9",
		MaxBandwidth: cunits.Speed{Bits: cunits.ImportInGb(96.00)},
	}
)
