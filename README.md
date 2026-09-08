# ascii-art-web

## Description

A web version of the `ascii-art` project. It runs an HTTP server with a small
Go standard-library backend and an HTML front end: type some text, pick a
banner (`standard`, `shadow`, or `thinkertoy`), and the server renders it as
ASCII art and displays the result on the same page.

## Authors

- Naser Alrayes (#nalrayes)
- Khalid Albuainain (#kalbuain)

## Usage

Requires only the Go standard library (Go 1.22+).

```bash
go run .
```

Then open **http://localhost:8080** in a browser.

- `GET /` — serves the home page (text field + banner selector).
- `POST /ascii-art` — receives `text` and `banner` from the form, renders the
  art, and re-displays the home page with the result filled in.

Status codes:

| Code | When |
|------|------|
| 200  | Request served successfully |
| 400  | Empty input, input over 50 characters, or a character outside the printable ASCII range the banner supports |
| 404  | Unknown route, or an unknown banner name |
| 500  | Unexpected server-side failure |

## Implementation details

- `banner.go` — `loadBanner` reads a banner file (e.g. `standard.txt`) into
  lines. Each printable ASCII character (`' '` through `'~'`) occupies a fixed
  9-line block in the file: 8 rows of art followed by a blank separator line.
  `artLine` maps a character and row number directly to the right line by
  index arithmetic, since the character's ASCII code determines its position
  in the file (`(char - ' ') * blockSize + 1 + row`).
- `banners.go` — loads all three banner files once at startup into an
  in-memory `map[string][]string`, keyed by the name used in the HTML form
  (`standard`, `shadow`, `thinkertoy`). This fails fast on startup if a
  banner file is missing, and means requests never touch the filesystem.
- `render.go` — `render` takes the raw input string and the loaded banner
  lines. Input is split on literal `\n` into segments (so a user can submit
  multi-line text); each non-empty segment is drawn row-by-row by looking up
  every character's art line and concatenating them horizontally, then the
  resulting blocks are joined with newlines between them.
- `main.go` — a `net/http.ServeMux` wires up the two routes. `GET /` renders
  the template with an empty result. `POST /ascii-art` parses the submitted
  form, validates the text length and banner name, calls `render`, and
  re-renders the same template with either the ASCII art or an error message
  filled in — so the result appears on the home page rather than a separate
  page, and the user's last input/selection stays in the form.
- `templates/index.html` — a single `html/template` page with a text input,
  radio buttons for the three banners, and a `<pre>` block for the result.
  Using `html/template` (not `text/template`) auto-escapes the input, so
  there's no HTML-injection risk from what the user typed.
