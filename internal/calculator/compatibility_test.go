package calculator_test

import (
	"math"
	"reflect"
	"sync"
	"testing"

	"github.com/aloababa/gvbc/internal/calculator"
	"github.com/aloababa/gvbc/internal/video"
)

// A fixed clock isolates link compatibility from CVT clock rounding so the
// tests can exercise the exact capacity and the next pixel clock above it.
type fixedClock uint64

func (c fixedClock) Calculate(d video.Display) video.TimingParameters {
	return video.TimingParameters{HorizontalTotal: d.Width, VerticalTotal: d.Height, PixelClock: uint64(c)}
}

func (fixedClock) String() string { return "test clock" }

func TestCompatibilityBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		rows    func(video.Display, string) []calculator.Row
		version string
		mode    string
		clock   uint64
		depth   video.ColorDepth
		status  calculator.Status
		hdr     bool
	}{
		{"DP exact uncompressed", calculator.DisplayPortRows, "1.4", "HBR3", 864_000_000, video.ColorDepth10bit(), calculator.FitsUncompressed, true},
		{"DP above uncompressed", calculator.DisplayPortRows, "1.4", "HBR3", 864_000_001, video.ColorDepth10bit(), calculator.RequiresDSC, true},
		{"DP exact DSC", calculator.DisplayPortRows, "1.4", "HBR3", 3_240_000_000, video.ColorDepth10bit(), calculator.RequiresDSC, true},
		{"DP above DSC", calculator.DisplayPortRows, "1.4", "HBR3", 3_240_000_001, video.ColorDepth10bit(), calculator.InsufficientBandwidth, false},
		{"DP without DSC", calculator.DisplayPortRows, "1.3", "HBR3", 864_000_001, video.ColorDepth10bit(), calculator.UnsupportedDSC, false},
		{"DP version without HDR", calculator.DisplayPortRows, "1.3", "HBR3", 864_000_000, video.ColorDepth10bit(), calculator.FitsUncompressed, false},
		{"DP 8 bpc without HDR", calculator.DisplayPortRows, "1.4", "HBR3", 864_000_000, video.ColorDepth8bit(), calculator.FitsUncompressed, false},
		{"HDMI exact uncompressed", calculator.HDMIRows, "2.1", "FRL 6", 1_420_800_000, video.ColorDepth10bit(), calculator.FitsUncompressed, true},
		{"HDMI above uncompressed", calculator.HDMIRows, "2.1", "FRL 6", 1_420_800_001, video.ColorDepth10bit(), calculator.RequiresDSC, true},
		{"HDMI exact DSC", calculator.HDMIRows, "2.1", "FRL 6", 5_328_000_000, video.ColorDepth10bit(), calculator.RequiresDSC, true},
		{"HDMI above DSC", calculator.HDMIRows, "2.1", "FRL 6", 5_328_000_001, video.ColorDepth10bit(), calculator.InsufficientBandwidth, false},
		{"HDMI without DSC", calculator.HDMIRows, "2.0", "TMDS (600 MHz)", 480_000_001, video.ColorDepth10bit(), calculator.UnsupportedDSC, false},
		{"HDMI 8 bpc without HDR", calculator.HDMIRows, "2.1", "FRL 6", 1_420_800_000, video.ColorDepth8bit(), calculator.FitsUncompressed, false},
		{"HDMI unsupported depth despite spare capacity", calculator.HDMIRows, "1.2", "TMDS (165 MHz)", 100_000_000, video.ColorDepth10bit(), calculator.UnsupportedColorDepth, false},
		{"HDMI depth error before bandwidth error", calculator.HDMIRows, "1.2", "TMDS (165 MHz)", 1_000_000_000, video.ColorDepth10bit(), calculator.UnsupportedColorDepth, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := video.Display{Width: 1920, Height: 1080, RefreshRate: 60, ColorDepth: tt.depth, Timing: fixedClock(tt.clock)}
			row := findRow(t, tt.rows(d, tt.version), tt.version, tt.mode)
			if row.Status != tt.status || row.HDR != tt.hdr {
				t.Errorf("status/HDR = %v/%v, want %v/%v", row.Status, row.HDR, tt.status, tt.hdr)
			}
		})
	}
}

func TestCompatibilityRowReportsUncompressedUsage(t *testing.T) {
	// 97.2 Gbit/s is exactly the HBR3 DSC limit at 10 bpc (30/8 = 3.75),
	// so usage remains 375%, rather than reporting the compressed stream's 100%.
	d := video.Display{Width: 3840, Height: 2160, RefreshRate: 144, ColorDepth: video.ColorDepth10bit(), Timing: fixedClock(3_240_000_000)}
	row := findRow(t, calculator.DisplayPortRows(d, "1.4"), "1.4", "HBR3")
	if row.Maximum.Bits != 32_400_000_000 || row.Effective.Bits != 25_920_000_000 {
		t.Errorf("raw/effective capacity = %d/%d, want 32400000000/25920000000", row.Maximum.Bits, row.Effective.Bits)
	}
	if math.Abs(row.Usage-375) > 1e-9 {
		t.Errorf("uncompressed usage = %v, want 375%%", row.Usage)
	}
}

func TestSummaryModeSelection(t *testing.T) {
	tests := []struct {
		name        string
		display     video.Display
		dpVersion   string
		dpMode      string
		hdmiVersion string
		hdmiMode    string
		status      calculator.Status
	}{
		{
			name:      "lowest mode that fits",
			display:   video.Display{Width: 1920, Height: 1080, RefreshRate: 60, ColorDepth: video.ColorDepth8bit(), Timing: video.CVTRBv2()},
			dpVersion: "1.0", dpMode: "RBR", hdmiVersion: "2.0", hdmiMode: "TMDS (165 MHz)", status: calculator.FitsUncompressed,
		},
		{
			name:      "exact capacity still selects the lower mode",
			display:   video.Display{Width: 1920, Height: 1080, RefreshRate: 60, ColorDepth: video.ColorDepth8bit(), Timing: fixedClock(216_000_000)},
			dpVersion: "1.0", dpMode: "RBR", hdmiVersion: "2.0", hdmiMode: "TMDS (340 MHz)", status: calculator.FitsUncompressed,
		},
		{
			name:      "intermediate mode that fits",
			display:   video.Display{Width: 3840, Height: 2160, RefreshRate: 144, ColorDepth: video.ColorDepth10bit(), Timing: video.CVTRBv2()},
			dpVersion: "2.x", dpMode: "UHBR13.5", hdmiVersion: "2.2", hdmiMode: "FRL 6", status: calculator.FitsUncompressed,
		},
		{
			name:      "highest mode when DSC is required",
			display:   video.Display{Width: 7680, Height: 4320, RefreshRate: 120, ColorDepth: video.ColorDepth10bit(), Timing: video.CVTRBv2()},
			dpVersion: "2.x", dpMode: "UHBR20", hdmiVersion: "2.2", hdmiMode: "FRL 9", status: calculator.RequiresDSC,
		},
		{
			name:      "highest mode when nothing fits",
			display:   video.Display{Width: 9999, Height: 9999, RefreshRate: 999, ColorDepth: video.ColorDepth16bit(), Timing: video.CVTRBv2()},
			dpVersion: "2.x", dpMode: "UHBR20", hdmiVersion: "2.2", hdmiMode: "FRL 9", status: calculator.InsufficientBandwidth,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dpRows := calculator.DisplayPortRows(tt.display, "")
			hdmiRows := calculator.HDMIRows(tt.display, "")
			assertSummaryVersions(t, dpRows, []string{"2.x", "1.4", "1.3", "1.2", "1.1", "1.0"})
			assertSummaryVersions(t, hdmiRows, []string{"2.2", "2.1", "2.0", "1.4", "1.3", "1.2", "1.1", "1.0"})
			for _, row := range []calculator.Row{
				findRow(t, dpRows, tt.dpVersion, tt.dpMode),
				findRow(t, hdmiRows, tt.hdmiVersion, tt.hdmiMode),
			} {
				if row.Status != tt.status {
					t.Errorf("%s %s status = %v, want %v", row.Version, row.Mode, row.Status, tt.status)
				}
			}
		})
	}
}

func TestVersionFilteringAndModeOrder(t *testing.T) {
	d, fields := calculator.Parse(calculator.DefaultInput())
	if fields != nil {
		t.Fatal(fields)
	}
	for _, tt := range []struct {
		name    string
		rows    func(video.Display, string) []calculator.Row
		version string
		modes   []string
	}{
		{"DisplayPort 2.x", calculator.DisplayPortRows, "2.x", []string{"UHBR20", "UHBR13.5", "UHBR10"}},
		{"HDMI 2.2", calculator.HDMIRows, "2.2", []string{"FRL 9", "FRL 8", "FRL 7", "FRL 6", "FRL 5", "FRL 4", "FRL 3", "FRL 2", "FRL 1"}},
		{"HDMI 2.0", calculator.HDMIRows, "2.0", []string{"TMDS (600 MHz)", "TMDS (340 MHz)", "TMDS (165 MHz)"}},
		{"unknown DisplayPort", calculator.DisplayPortRows, "unknown", nil},
		{"unknown HDMI", calculator.HDMIRows, "unknown", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rows := tt.rows(d, tt.version)
			var modes []string
			for i, row := range rows {
				modes = append(modes, row.Mode)
				if row.Version != tt.version {
					t.Errorf("row version = %q, want %q", row.Version, tt.version)
				}
				if i > 0 && rows[i-1].Effective.Bits < row.Effective.Bits {
					t.Errorf("capacity increased between rows %d and %d", i-1, i)
				}
			}
			if !reflect.DeepEqual(modes, tt.modes) {
				t.Errorf("modes = %v, want %v", modes, tt.modes)
			}
		})
	}
}

// Capture the original order before any test can invoke a sorted detail view.
var originalCatalogModeOrder = catalogModeOrder()

func TestCompatibilityDoesNotMutateSharedCatalogs(t *testing.T) {
	d, fields := calculator.Parse(calculator.DefaultInput())
	if fields != nil {
		t.Fatal(fields)
	}
	// These calls mix summaries with sorted detail views, as concurrent browser
	// requests do. Under -race they also catch writes to shared catalog slices.
	queries := []struct {
		rows    func(video.Display, string) []calculator.Row
		version string
	}{
		{calculator.DisplayPortRows, ""}, {calculator.DisplayPortRows, "2.x"},
		{calculator.HDMIRows, ""}, {calculator.HDMIRows, "2.2"},
	}
	wants := make([][]calculator.Row, len(queries))
	for i, query := range queries {
		wants[i] = query.rows(d, query.version)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				for i, query := range queries {
					if got := query.rows(d, query.version); !reflect.DeepEqual(got, wants[i]) {
						t.Errorf("concurrent query %d returned inconsistent rows", i)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	if after := catalogModeOrder(); !reflect.DeepEqual(after, originalCatalogModeOrder) {
		t.Errorf("catalog order changed: got %v, want %v", after, originalCatalogModeOrder)
	}
}

func catalogModeOrder() [][]string {
	var result [][]string
	for _, version := range video.DisplayPortVersions() {
		modes := []string{"DisplayPort", version.Version}
		for _, mode := range version.Modes {
			modes = append(modes, mode.GetName())
		}
		result = append(result, modes)
	}
	for _, version := range video.HDMIVersions() {
		modes := []string{"HDMI", version.Version}
		for _, mode := range version.Modes {
			modes = append(modes, mode.GetName())
		}
		result = append(result, modes)
	}
	return result
}

func assertSummaryVersions(t *testing.T, rows []calculator.Row, want []string) {
	t.Helper()
	versions := make([]string, len(rows))
	for i, row := range rows {
		versions[i] = row.Version
	}
	if !reflect.DeepEqual(versions, want) {
		t.Errorf("summary versions = %v, want %v (one row per version)", versions, want)
	}
}

func findRow(t *testing.T, rows []calculator.Row, version, mode string) calculator.Row {
	t.Helper()
	for _, row := range rows {
		if row.Version == version && row.Mode == mode {
			return row
		}
	}
	t.Fatalf("no row for version %q, mode %q in %v", version, mode, rows)
	return calculator.Row{}
}
