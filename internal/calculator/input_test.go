package calculator_test

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/aloababa/gvbc/internal/calculator"
	"github.com/aloababa/gvbc/internal/video"
)

func TestParseDefaultInput(t *testing.T) {
	d, errors := calculator.Parse(calculator.DefaultInput())
	if errors != nil {
		t.Fatalf("default input failed validation: %v", errors)
	}
	if d.Width != 3840 || d.Height != 2160 || d.RefreshRate != 144 ||
		d.ColorDepth != video.ColorDepth10bit() || d.Timing.String() != "CVT-RBv2" {
		t.Fatalf("unexpected default display: %+v", d)
	}
}

func TestParseNumericValidation(t *testing.T) {
	fields := []struct {
		name    string
		label   string
		maximum int
		set     func(*calculator.Input, string)
	}{
		{"width", "Width", calculator.MaxDimension, func(i *calculator.Input, v string) { i.Width = v }},
		{"height", "Height", calculator.MaxDimension, func(i *calculator.Input, v string) { i.Height = v }},
		{"refresh_rate", "Refresh rate", calculator.MaxRefreshRate, func(i *calculator.Input, v string) { i.RefreshRate = v }},
	}
	for _, field := range fields {
		t.Run(field.name, func(t *testing.T) {
			for _, value := range []string{"", "0", "-1", "1.5", "1e2", "abc", " 60", "60 ", "999999999999999999999999999999", strconv.Itoa(field.maximum + 1)} {
				t.Run("invalid_"+value, func(t *testing.T) {
					input := calculator.DefaultInput()
					field.set(&input, value)
					d, errors := calculator.Parse(input)
					if len(errors) != 1 || !strings.Contains(errors[field.name], field.label) {
						t.Fatalf("Parse(%q) errors = %v; want one error for %s", value, errors, field.name)
					}
					if !reflect.DeepEqual(d, video.Display{}) {
						t.Fatalf("invalid input returned a usable display: %+v", d)
					}
				})
			}
			for _, value := range []string{"1", strconv.Itoa(field.maximum)} {
				t.Run("boundary_"+value, func(t *testing.T) {
					input := calculator.DefaultInput()
					field.set(&input, value)
					d, errors := calculator.Parse(input)
					if errors != nil {
						t.Fatalf("inclusive boundary %q rejected: %v", value, errors)
					}
					if got := calculator.InputFromDisplay(d); got != input {
						t.Fatalf("boundary was changed: got %+v, want %+v", got, input)
					}
				})
			}
		})
	}
}

func TestParseSupportedSelections(t *testing.T) {
	for _, depth := range []string{"24", "30", "36", "48"} {
		for _, timing := range []string{"CVT-RB", "CVT-RBv2"} {
			t.Run(depth+"/"+timing, func(t *testing.T) {
				input := calculator.DefaultInput()
				input.ColorDepth, input.Timing = depth, timing
				d, errors := calculator.Parse(input)
				if errors != nil {
					t.Fatalf("supported selections rejected: %v", errors)
				}
				if got := calculator.InputFromDisplay(d); got != input {
					t.Fatalf("selections changed: got %+v, want %+v", got, input)
				}
			})
		}
	}
	for _, field := range []string{"color_depth", "timing"} {
		for _, value := range []string{"", "unknown", "10", "0"} {
			t.Run(field+"/invalid_"+value, func(t *testing.T) {
				input := calculator.DefaultInput()
				if field == "color_depth" {
					input.ColorDepth = value
				} else {
					input.Timing = value
				}
				d, errors := calculator.Parse(input)
				if len(errors) != 1 || errors[field] == "" {
					t.Fatalf("errors = %v; want one error for %s", errors, field)
				}
				if !reflect.DeepEqual(d, video.Display{}) {
					t.Fatalf("invalid selection returned a usable display: %+v", d)
				}
			})
		}
	}
}

func TestParseReportsAllErrorsInFormOrder(t *testing.T) {
	_, errors := calculator.Parse(calculator.Input{})
	fields := []string{"width", "height", "refresh_rate", "color_depth", "timing"}
	if len(errors) != len(fields) {
		t.Fatalf("empty input errors = %v; want errors for all five fields", errors)
	}
	for _, field := range fields {
		if errors[field] == "" {
			t.Fatalf("missing error for %s", field)
		}
		if got := errors.Error(); got != errors[field] {
			t.Fatalf("first error = %q; want %s error %q", got, field, errors[field])
		}
		delete(errors, field)
	}
	if got := errors.Error(); got != "" {
		t.Fatalf("empty errors.Error() = %q", got)
	}
	if got := (calculator.FieldErrors)(nil).Error(); got != "" {
		t.Fatalf("nil errors.Error() = %q", got)
	}
}

func TestPresetInputRoundTrip(t *testing.T) {
	presets := video.Presets()
	if len(presets) == 0 {
		t.Fatal("preset catalog is empty")
	}
	for _, preset := range presets {
		t.Run(preset.Name, func(t *testing.T) {
			d, errors := calculator.Parse(calculator.InputFromDisplay(preset.Display))
			if errors != nil {
				t.Fatalf("preset rejected: %v", errors)
			}
			if !reflect.DeepEqual(d, preset.Display) {
				t.Fatalf("preset changed during round trip: got %+v, want %+v", d, preset.Display)
			}
		})
	}
}

func TestInputFromDisplayMissingTiming(t *testing.T) {
	d, errors := calculator.Parse(calculator.DefaultInput())
	if errors != nil {
		t.Fatal(errors)
	}
	d.Timing = nil
	input := calculator.InputFromDisplay(d)
	if input.Timing != "" {
		t.Fatalf("nil timing converted to %q", input.Timing)
	}
	if _, errors := calculator.Parse(input); len(errors) != 1 || errors["timing"] == "" {
		t.Fatalf("missing timing errors = %v; want only a timing error", errors)
	}
}
