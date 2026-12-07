# ascii-art-web

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![Reboot01](https://img.shields.io/badge/Reboot01-Go%20track-111111)

A small website in Go that turns text into ASCII art. Type some text, pick a banner font, and the server returns the art on the page.

It is the web version of [ascii-art](https://github.com/NaserAlrayes/ascii-art), built with Go's standard library only (`net/http` and `html/template`).

## Run it

```bash
go run .
```

Then open http://localhost:8080

## Features

- Three banner fonts: **standard**, **shadow** and **thinkertoy**
- Text up to 50 characters, with multi-line input
- Errors (empty text, unsupported characters, too long) are shown on the page instead of a blank error
- Responsive layout that also works on phones

## Routes

| Route | Method | What it does |
|---|---|---|
| `/` | GET | Main page with the form |
| `/ascii-art` | POST | Turns the form text into ASCII art |
| `/style/` | GET | CSS files |

### HTTP status codes

| Code | When |
|---|---|
| 200 OK | The page or the art was made |
| 400 Bad Request | Bad input, such as an unknown banner or unsupported characters |
| 404 Not Found | Unknown page |
| 405 Method Not Allowed | Wrong HTTP method on a route |
| 500 Internal Server Error | Something failed on the server |

## Project structure

```
ascii-art-web/
├── main.go             starts the server and registers the routes
├── handlers.go         page and form handlers, error pages
├── functions/          loads banners and builds the ASCII art
├── art/                banner font files
├── templates/          HTML page
└── style/              CSS
```

## Authors

- **Naser Alrayes** (nalrayes)
- **Khalid Albuainain** (kalbuain)

Built at [Reboot01](https://reboot01.com) in Bahrain, part of the 01 Edu curriculum.

Related: [ascii-art-web-stylize](https://github.com/NaserAlrayes/ascii-art-web-stylize), [ascii-art-web-docker](https://github.com/NaserAlrayes/ascii-art-web-docker).
