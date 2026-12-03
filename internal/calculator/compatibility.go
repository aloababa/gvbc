package calculator

import (
	"cmp"
	"slices"

	"github.com/aloababa/gvbc/internal/video"
	"github.com/hekmon/cunits/v3"
)

// Status describes compatibility independently of terminal symbols or HTML.
type Status int

const (
	FitsUncompressed Status = iota
	RequiresDSC
	InsufficientBandwidth
	UnsupportedDSC
	UnsupportedColorDepth
)

// Row contains the modeled capacity and compatibility of one transmission mode.
// Usage compares uncompressed bandwidth to effective capacity, even with DSC.
type Row struct {
	Version   string
	Mode      string
	Maximum   cunits.Speed
	Effective cunits.Speed
	Usage     float64
	HDR       bool
	Status    Status
}

// DisplayPortRows returns one summary mode per version when version is empty,
// or all modes in descending capacity for a selected version. An unknown version
// returns no rows. The display must have passed Parse or be a valid preset.
func DisplayPortRows(d video.Display, version string) []Row {
	var rows []Row
	for _, dp := range video.DisplayPortVersions() {
		if version != "" && dp.Version != version {
			continue
		}
		for _, mode := range selectedModes(d, dp.Modes, version == "") {
			rows = append(rows, evaluate(d, dp.Version, mode, dp.DSC, dp.CanHDR(d.ColorDepth), true))
		}
	}
	return rows
}

// HDMIRows follows the same selection policy as DisplayPortRows and also checks
// whether the HDMI version supports the display's color depth.
func HDMIRows(d video.Display, version string) []Row {
	var rows []Row
	for _, hdmi := range video.HDMIVersions() {
		if version != "" && hdmi.Version != version {
			continue
		}
		for _, mode := range selectedModes(d, hdmi.Modes, version == "") {
			rows = append(rows, evaluate(d, hdmi.Version, mode, hdmi.DSC, hdmi.CanHDR(d.ColorDepth), hdmi.CanColorDepth(d.ColorDepth)))
		}
	}
	return rows
}

func selectedModes(d video.Display, modes []video.TransmissionMode, summary bool) []video.TransmissionMode {
	if summary {
		mode := summaryMode(d, modes)
		if mode == nil {
			return nil
		}
		return []video.TransmissionMode{mode}
	}
	// The version catalog is shared across requests. Sort a copy for display;
	// changing catalog order would race with other HTTP handlers.
	ordered := slices.Clone(modes)
	slices.SortStableFunc(ordered, func(a, b video.TransmissionMode) int {
		return cmp.Compare(b.EffectiveBandwidth().Bits, a.EffectiveBandwidth().Bits)
	})
	return ordered
}

// summaryMode preserves the existing policy: prefer the smallest mode that fits
// uncompressed; otherwise show the highest mode, even when DSC cannot make it fit.
// Selection never changes the shared catalog or relies on its ordering.
func summaryMode(d video.Display, modes []video.TransmissionMode) video.TransmissionMode {
	var highest, smallestFit video.TransmissionMode
	bandwidth := d.Bandwidth().Bits
	for _, mode := range modes {
		capacity := mode.EffectiveBandwidth().Bits
		if highest == nil || capacity > highest.EffectiveBandwidth().Bits {
			highest = mode
		}
		if capacity >= bandwidth && (smallestFit == nil || capacity < smallestFit.EffectiveBandwidth().Bits) {
			smallestFit = mode
		}
	}
	if smallestFit != nil {
		return smallestFit
	}
	return highest
}

func evaluate(d video.Display, version string, mode video.TransmissionMode, dsc, hdr, colorDepth bool) Row {
	bandwidth := d.Bandwidth()
	row := Row{
		Version: version, Mode: mode.GetName(),
		Maximum: mode.GetBandwidth(), Effective: mode.EffectiveBandwidth(),
		Usage: mode.Usage(bandwidth), HDR: hdr,
	}
	switch {
	case !colorDepth:
		row.Status = UnsupportedColorDepth
	case row.Effective.Bits >= bandwidth.Bits:
		row.Status = FitsUncompressed
	case !dsc:
		row.Status = UnsupportedDSC
	case mode.MaxCompressedBandwidth(d.ColorDepth).Bits >= bandwidth.Bits:
		row.Status = RequiresDSC
	default:
		row.Status = InsufficientBandwidth
	}
	if row.Status != FitsUncompressed && row.Status != RequiresDSC {
		row.HDR = false
	}
	return row
}
