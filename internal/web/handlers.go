package web

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"mime"
	"net/http"
	"strconv"

	"github.com/aloababa/gvbc/internal/calculator"
	"github.com/aloababa/gvbc/internal/video"
)

type handler struct {
	templates *template.Template
}

type option struct {
	Value string
	Label string
}

// page contains only the current request's values. Templates decide how to
// present them; no HTML or browser state belongs in the shared calculator.
type page struct {
	Input        calculator.Input
	DisplayPort  string
	HDMI         string
	Preset       string
	Errors       map[string]string
	Presets      []option
	ColorDepths  []option
	Timings      []option
	DisplayPorts []option
	HDMIs        []option
	Result       *results
}

type results struct {
	Bandwidth           string
	CompressedBandwidth string
	DisplayPortRows     []tableRow
	HDMIRows            []tableRow
}

type tableRow struct {
	Version, Mode, Maximum, Effective, Usage, HDR, Status, StatusClass string
}

func newPage() page {
	p := page{Errors: make(map[string]string)}
	for i, preset := range video.Presets() {
		p.Presets = append(p.Presets, option{strconv.Itoa(i), preset.Name})
	}
	for _, depth := range video.ColorDepths() {
		p.ColorDepths = append(p.ColorDepths, option{strconv.Itoa(int(depth)), depth.String()})
	}
	for _, timing := range video.Timings() {
		p.Timings = append(p.Timings, option{timing.String(), timing.String()})
	}
	p.DisplayPorts = []option{{"", "All"}}
	for _, version := range video.DisplayPortVersions() {
		p.DisplayPorts = append(p.DisplayPorts, option{version.Version, version.Version})
	}
	p.HDMIs = []option{{"", "All"}}
	for _, version := range video.HDMIVersions() {
		p.HDMIs = append(p.HDMIs, option{version.Version, version.Version})
	}
	return p
}

func (h *handler) index(w http.ResponseWriter, r *http.Request) {
	p := newPage()
	p.Input = calculator.DefaultInput()
	p.evaluate()
	h.render(w, p, "page")
}

func (h *handler) calculate(w http.ResponseWriter, r *http.Request) {
	p, ok := readPage(w, r)
	if !ok {
		return
	}
	p.evaluate()
	if r.Header.Get("HX-Request") == "true" {
		// Update compatibility and the sidebar's bandwidth together, retaining
		// the form so live edits keep focus and the caret.
		h.render(w, p, "results", "bandwidth-update", "field-errors")
		return
	}
	h.render(w, p, "page")
}

func (h *handler) preset(w http.ResponseWriter, r *http.Request) {
	p, ok := readPage(w, r)
	if !ok {
		return
	}
	if !hasOption(p.Presets, p.Preset) {
		p.Errors["preset"] = "Choose a preset to apply"
	} else {
		i, _ := strconv.Atoi(p.Preset) // Membership above guarantees a valid index.
		p.Input = calculator.InputFromDisplay(video.Presets()[i].Display)
	}
	p.evaluate()
	if r.Header.Get("HX-Request") == "true" {
		// A preset intentionally replaces both editable values and their results.
		// Submit through the same form as calculations so a pending input debounce
		// is canceled and both actions share one request synchronization scope.
		w.Header().Set("HX-Retarget", "#calculator")
		w.Header().Set("HX-Reswap", "outerHTML")
		h.render(w, p, "calculator")
		return
	}
	h.render(w, p, "page")
}

func readPage(w http.ResponseWriter, r *http.Request) (page, bool) {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/x-www-form-urlencoded" {
		http.Error(w, "Expected a URL-encoded form", http.StatusUnsupportedMediaType)
		return page{}, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := r.ParseForm(); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "Form is too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "Invalid form", http.StatusBadRequest)
		}
		return page{}, false
	}
	p := newPage()
	// Read only POST fields: URL parameters must not silently supply missing
	// inputs or override the configuration submitted by the browser.
	p.Input = calculator.Input{
		Width:       r.PostForm.Get("width"),
		Height:      r.PostForm.Get("height"),
		RefreshRate: r.PostForm.Get("refresh_rate"),
		ColorDepth:  r.PostForm.Get("color_depth"),
		Timing:      r.PostForm.Get("timing"),
	}
	p.DisplayPort = r.PostForm.Get("displayport")
	p.HDMI = r.PostForm.Get("hdmi")
	p.Preset = r.PostForm.Get("preset")
	return p, true
}

func (p *page) evaluate() {
	d, fields := calculator.Parse(p.Input)
	for key, message := range fields {
		p.Errors[key] = message
	}
	if !hasOption(p.DisplayPorts, p.DisplayPort) {
		p.Errors["displayport"] = "Choose a supported DisplayPort version"
	}
	if !hasOption(p.HDMIs, p.HDMI) {
		p.Errors["hdmi"] = "Choose a supported HDMI version"
	}
	if len(p.Errors) != 0 {
		return
	}
	p.Result = &results{
		Bandwidth:           d.Bandwidth().String(),
		CompressedBandwidth: d.DSC().String(),
		DisplayPortRows:     formatRows(calculator.DisplayPortRows(d, p.DisplayPort)),
		HDMIRows:            formatRows(calculator.HDMIRows(d, p.HDMI)),
	}
}

func hasOption(options []option, value string) bool {
	for _, option := range options {
		if option.Value == value {
			return true
		}
	}
	return false
}

func formatRows(rows []calculator.Row) []tableRow {
	formatted := make([]tableRow, 0, len(rows))
	for _, row := range rows {
		status, class := "", "fail"
		switch row.Status {
		case calculator.FitsUncompressed:
			status, class = "Compatible", "fit"
		case calculator.RequiresDSC:
			status, class = "DSC", "dsc"
		case calculator.InsufficientBandwidth:
			status = "Bandwidth"
		case calculator.UnsupportedDSC:
			status = "No DSC"
		case calculator.UnsupportedColorDepth:
			status = "Color depth"
		}
		hdr := "No"
		if row.HDR {
			hdr = "Yes"
		}
		formatted = append(formatted, tableRow{
			Version: row.Version, Mode: row.Mode,
			Maximum: row.Maximum.String(), Effective: row.Effective.String(),
			Usage: fmt.Sprintf("%.1f%%", row.Usage), HDR: hdr,
			Status: status, StatusClass: class,
		})
	}
	return formatted
}

func (h *handler) render(w http.ResponseWriter, p page, names ...string) {
	var output bytes.Buffer
	for _, name := range names {
		if err := h.templates.ExecuteTemplate(&output, name, p); err != nil {
			slog.Error("Render web UI", "template", name, "error", err)
			http.Error(w, "Unable to render the calculator", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Add("Vary", "HX-Request")
	// Validation is a successful form response so htmx also swaps error markup.
	// Invalid forms never include results from the previous valid calculation.
	_, _ = w.Write(output.Bytes())
}
