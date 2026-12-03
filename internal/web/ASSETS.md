# Browser assets

Templates, CSS, JavaScript, and the SVG favicon are embedded in the Go binary. There is no frontend build step or runtime CDN dependency.

`static/favicon.svg` uses the header's GVBC logo and matches its light and dark purple accent colors.

`static/htmx.min.js` is the unmodified **htmx 2.0.11** distribution from:

https://cdn.jsdelivr.net/npm/htmx.org@2.0.11/dist/htmx.min.js

Its SHA-384 integrity value matches the upstream installation documentation:

```text
sha384-2OatzQy1H+Zd/IIrjr1TcuDGqLXeHhbooAyJY1KdQMKnr4LZ22k31GBLdYKHmVjg
```

The upstream Zero-Clause BSD license is preserved in `static/htmx.LICENSE`. When upgrading, replace the asset and license together, update this version and checksum, and verify live calculations, preset application, invalid-input recovery, and form submission without JavaScript.

`static/app.js` only handles accessible field errors and request-failure feedback. Calculation logic is shared with the TUI in `internal/calculator` and `internal/video`.
