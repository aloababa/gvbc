# Go Video Bandwidth Calculator

Go Video Bandwidth Calculator (`gvbc`) estimates video bandwidth from resolution, refresh rate, color depth, and timing. Its terminal and web interfaces compare the result with modeled DisplayPort and HDMI link capacities, including an estimated Display Stream Compression (DSC) requirement. Both interfaces use the same calculation and compatibility logic.

![Demo](./demo.gif)

## Installation

You need Go **1.26.0 or later**. The terminal interface requires at least **170 columns and 40 rows**; the web interface adapts to smaller browser windows.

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

Running `gvbc` without a subcommand starts the terminal interface. To start the web interface, run `gvbc web` and open [http://127.0.0.1:8080](http://127.0.0.1:8080) in your browser. The binary includes its templates, CSS, and a pinned htmx asset, so the web interface works without an internet connection.

## Usage

The initial configuration is **3840×2160 at 144 Hz, 10 bpc, CVT-RBv2**. Edit the numeric fields directly or use a preset for common 1080p, 1440p, 4K, and 8K configurations.

Width and height must be integers from **1 to 9999**, and refresh rate must be an integer from **1 to 999 Hz**. Empty, zero, negative, non-integer, or out-of-range values show a field-specific error and hide calculated results until corrected. Applying a preset also restores valid inputs.

### Terminal interface

Smaller terminal windows show a resize prompt. Form keys are ignored until the window is large enough; resizing back restores the current form or picker. Ctrl+C remains available.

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

### Terminal command-line flags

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

### Web interface

```bash
gvbc web
gvbc web --addr 127.0.0.1:9090
gvbc web -h
```

`--addr` sets the HTTP listening address and defaults to `127.0.0.1:8080`, accessible from the same computer. Use another address when you want the server to listen on a different interface or port. Ctrl+C gracefully stops the server.

Edit the display fields to update results after a short typing delay. Color-depth, timing, and interface-version selections update results immediately. Select a preset and press **Apply** to fill the display fields. The **Calculate** button also submits the form, including when JavaScript is disabled.

Each request includes the current form values, and the server validates numeric limits and supported selections before calculating. Browser tabs keep independent configurations. The layout stacks on narrow screens, and wide result tables can be scrolled horizontally.

The web interface follows the TUI's three-panel layout: display settings with Bandwidth and DSC on the left, and equal-height DisplayPort and HDMI tables on the right. It uses the same purple highlights, thin rounded borders, and monospace typography. Its light and dark colors follow your browser's color-scheme preference.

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

`main.go` handles command selection, flags, logging, and program startup. `internal/video` contains timing calculations, interface capabilities, and presets. `internal/calculator` provides shared input validation and compatibility results. `internal/tui` handles terminal input, picker state, layout, and presentation. `internal/web` serves HTML templates and static assets with Go's `net/http` and `html/template`; htmx updates the displayed results.

There is no frontend build step. See [browser assets](internal/web/ASSETS.md) for the bundled htmx version, license, and upgrade procedure. Rebuild or restart `go run . web` after changing embedded templates or assets.

```bash
go build ./...
go vet ./...
go test ./...

# Run either interface from a checkout.
go run .
go run . web --addr 127.0.0.1:8080
```

Automated tests cover video timings, bandwidth and DSC estimates, interface capacities, input validation, and compatibility decisions. Run `go test -race ./internal/video ./internal/calculator` to also check concurrent compatibility calculations. The TUI and web interface still require interactive checks: verify picker navigation, invalid-input recovery, and terminal resizing in the TUI; check live updates, preset application, interface filters, narrow layouts, and ordinary form submission with JavaScript disabled in the web interface. Compare equivalent configurations in both interfaces.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).
