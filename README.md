# ReserveMonitor

A time management application built with Go, Gin, Templ, and Tailwind CSS.

## Prerequisites

- Go 1.21 or later
- Templ CLI (for development)

## Setup

1. Install the Templ CLI:
```bash
go install github.com/a-h/templ/cmd/templ@latest
```

2. Install dependencies:
```bash
go mod download
```

3. Generate Templ components:
```bash
templ generate
```

## Running the Application

1. Start the development server:
```bash
go run main.go
```

2. Visit http://localhost:8080 in your browser

## Development

When making changes to `.templ` files, run:
```bash
templ generate
```

## Project Structure

- `main.go` - Application entry point
- `components/` - Templ components
  - `layout.templ` - Base layout template
  - `index.templ` - Home page component
- `static/` - Static assets (CSS, images, etc.) 