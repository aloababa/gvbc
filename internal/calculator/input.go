// Package calculator shares input validation and compatibility decisions between
// the terminal and web interfaces. Presentation belongs to the calling UI.
package calculator

import (
	"fmt"
	"strconv"

	"github.com/aloababa/gvbc/internal/video"
)

// The supported input bounds match the terminal's editable field sizes and keep
// the configured timing calculations within their numeric limits.
const (
	MaxDimension   = 9999
	MaxRefreshRate = 999
)

// Input retains raw field values so a UI can show incomplete or invalid edits.
// ColorDepth is total bits per pixel; Timing is one of video.Timings' names.
type Input struct {
	Width       string
	Height      string
	RefreshRate string
	ColorDepth  string
	Timing      string
}

// DefaultInput is the initial configuration in both interfaces.
func DefaultInput() Input {
	return Input{
		Width: "3840", Height: "2160", RefreshRate: "144",
		ColorDepth: "30", Timing: video.CVTRBv2().String(),
	}
}

// InputFromDisplay converts a configured display, such as a preset, into fields.
func InputFromDisplay(d video.Display) Input {
	input := Input{
		Width:       strconv.Itoa(d.Width),
		Height:      strconv.Itoa(d.Height),
		RefreshRate: strconv.Itoa(d.RefreshRate),
		ColorDepth:  strconv.Itoa(int(d.ColorDepth)),
	}
	if d.Timing != nil {
		input.Timing = d.Timing.String()
	}
	return input
}

// FieldErrors associates field names with user-facing validation messages.
// A successful Parse returns nil, not an empty map.
type FieldErrors map[string]string

// Error returns the first invalid field in form order for single-message UIs.
func (e FieldErrors) Error() string {
	for _, field := range []string{"width", "height", "refresh_rate", "color_depth", "timing"} {
		if message := e[field]; message != "" {
			return message
		}
	}
	return ""
}

// Parse validates every field before making a display available for calculation.
// Numeric bounds are enforced here because HTTP clients can bypass form limits.
func Parse(input Input) (video.Display, FieldErrors) {
	errors := make(FieldErrors)
	width := parseInteger(errors, "width", "Width", input.Width, MaxDimension)
	height := parseInteger(errors, "height", "Height", input.Height, MaxDimension)
	refreshRate := parseInteger(errors, "refresh_rate", "Refresh rate", input.RefreshRate, MaxRefreshRate)
	var depth video.ColorDepth
	for _, candidate := range video.ColorDepths() {
		if input.ColorDepth == strconv.Itoa(int(candidate)) {
			depth = candidate
			break
		}
	}
	if depth == 0 {
		errors["color_depth"] = "Choose a supported color depth"
	}
	var timing video.Timing
	for _, candidate := range video.Timings() {
		if input.Timing == candidate.String() {
			timing = candidate
			break
		}
	}
	if timing == nil {
		errors["timing"] = "Choose a supported timing"
	}
	if len(errors) != 0 {
		return video.Display{}, errors
	}
	return video.Display{
		Width: width, Height: height, RefreshRate: refreshRate,
		ColorDepth: depth, Timing: timing,
	}, nil
}

func parseInteger(errors FieldErrors, field, label, value string, maximum int) int {
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		errors[field] = fmt.Sprintf("%s must be a positive integer", label)
	} else if n > maximum {
		errors[field] = fmt.Sprintf("%s must be at most %d", label, maximum)
	}
	return n
}
