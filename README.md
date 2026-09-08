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
| 405  | Wrong HTTP method for the route (e.g. `POST /` or `GET /ascii-art`) |
| 500  | Unexpected server-side failure |

## Implementation details

Each banner file (`standard.txt`, `shadow.txt`, `thinkertoy.txt`) stores every
printable ASCII character as a fixed 9-line block: 8 rows of art plus a blank
separator. Since characters are stored in ASCII order, we can jump straight
to any character's art with simple index math instead of searching — that's
what `banner.go` does. `banners.go` loads all three files into memory once at
startup, so a bad or missing file fails immediately instead of breaking a
random request later.

`render.go` takes user input and the loaded banner, splits the input on
newlines (so multi-line text works), and draws each line's art row by row,
character by character.

`main.go` wires up the two routes with `net/http.ServeMux`. The POST handler
validates the input, calls `render`, and re-renders the same page with either
the result or an error — so nothing redirects and the user's last input stays
in the form. `templates/index.html` uses `html/template`, which auto-escapes
user input and closes off any HTML-injection risk.
