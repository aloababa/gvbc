# Go Video Bandwidth Calculator

Go Video Bandwidth Calculator (`gvbc`) estimates video bandwidth from resolution, refresh rate, color depth, and timing. Its terminal interface compares the result with modeled DisplayPort and HDMI link capacities, including an estimated Display Stream Compression (DSC) requirement.

![Demo](./demo.gif)

## Installation

You need Go **1.26.0 or later** and a terminal at least **170 columns wide and 40 rows high**.

```bash
go install github.com/aloababa/gvbc@latest
gvbc
```

Ensure the Go binary installation directory (`GOBIN`, or `GOPATH/bin` by default) is on your `PATH`.

To run or build from a checkout:

```bash
go run .
go build -o gvbc .
./gvbc
```

Smaller terminal windows show a resize prompt. Form keys are ignored until the window is large enough; resizing back restores the current form or picker. Ctrl+C remains available.

## Usage

The initial configuration is **3840×2160 at 144 Hz, 10 bpc, CVT-RBv2**. Edit the numeric fields directly or use a preset for common 1080p, 1440p, 4K, and 8K configurations.

Width, height, and refresh rate must be positive integers. Width and height accept up to four digits; refresh rate accepts three. Empty, zero, negative, or non-integer values show a field-specific error and hide calculated results until corrected. Applying a preset also restores valid inputs.

| Context | Key | Action |
|---|---|---|
| Main form | Up / Down / Tab | Move between fields; Tab moves forward |
| Main form | Enter | Open the focused color-depth, timing, DisplayPort, or HDMI picker |
| Main form | `p` | Open presets |
| Any picker | Up / Down | Move through items |
| Regular picker | Enter / Escape | Close, keeping the highlighted selection |
| Presets | Enter | Apply the highlighted preset and return to the form |
| Presets | Escape / `p` | Close without applying a preset |
| Anywhere | Ctrl+C | Exit |

Regular picker changes take effect as you navigate; Escape does not undo them. Presets require Enter to apply. Only one picker can be open, `p` is ignored in other pickers, and list filtering is disabled.

### Command-line flags

```bash
gvbc -h
gvbc -fps 30
gvbc -debug -log-file debug.log
```

| Flag | Default | Meaning |
|---|---|---|
| `-fps` | `60` | Terminal renderer frame-rate limit; normal range 1–120 |
| `-debug` | `false` | Enable file logging |
| `-log-file` | `debug.log` | Log destination when debug logging is enabled |

`-fps` controls terminal redraws. The refresh-rate field inside the app controls the video bandwidth calculation.

## Reading the results

Each interface table shows its version, transmission mode, raw maximum link rate (`MAX`), estimated usable capacity (`EFFECTIVE`), bandwidth usage, HDR capability, and compatibility status.

`USAGE` is the **uncompressed bandwidth divided by effective link capacity**, expressed as a percentage. It can exceed 100% on a DSC-compatible row.

| Status | Meaning |
|---|---|
| ✅ | Uncompressed bandwidth fits and applicable color-depth checks pass |
| ❗ (DSC) | Fits under the DSC estimate, and the modeled version supports DSC |
| ❌ (Bandwidth) | Exceeds capacity even under the DSC estimate |
| ❌ (No DSC) | Uncompressed bandwidth exceeds capacity and the version lacks DSC |
| ❌ (Color depth) | The HDMI version does not support the selected depth |

Selecting **All** shows one mode per version. The summary prefers the lowest-capacity mode that fits uncompressed. When compression is required, it reports the highest-capacity mode; if nothing fits, it shows that highest mode with an incompatible status. Selecting an individual version shows all modes modeled for that version.

## Calculation model and limitations

- Color depths are 8, 10, 12, or 16 bits per channel, modeled as three full-resolution channels: 24, 30, 36, or 48 bits per pixel.
- Progressive CVT-RB and CVT-RBv2 timings include blanking, minimum porch/sync lengths, and horizontal granularity. Pixel clocks round down in 250 kHz steps for RB and 1 kHz steps for RBv2, following the [VESA CVT computation rules](https://glenwing.github.io/docs/VESA-CVT-1.2.pdf).
- Uncompressed bandwidth is the rounded pixel clock multiplied by bits per pixel. DSC assumes a fixed **8 bits per pixel** compressed stream.
- Effective capacities use fixed factors: 80% for conventional DisplayPort and HDMI TMDS, 96.7% for DisplayPort UHBR, and 88.8% for HDMI FRL.
- HDR is a version-and-color-depth capability estimate. HDMI 1.0–1.2 are limited to 8 bpc in this model.

The app does not read EDID, inspect connected hardware or cables, or negotiate DSC. It does not model chroma subsampling, fractional refresh rates, interlacing, or other timing families. Results describe the calculator's assumptions; actual device capabilities and negotiated settings may differ.

## Development

`main.go` handles flags, logging, and program startup. `internal/video` contains timing calculations, interface capabilities, and presets. `internal/tui` handles input, validation, picker state, layout, and result presentation.

```bash
go build ./...
go vet ./...
go test ./...
```

There are currently no committed automated tests; `go test ./...` checks that the packages compile. When changing calculations or TUI behavior, also verify representative inputs, picker navigation, invalid-input recovery, and terminal resizing interactively.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).
