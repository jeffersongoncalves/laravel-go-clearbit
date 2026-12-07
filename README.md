![Laravel Go Clearbit](banners/laravel-go-clearbit.png)

# Laravel Go Clearbit

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-clearbit?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-clearbit/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-clearbit/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-clearbit/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-clearbit?style=flat-square)](LICENSE.md)

Clearbit API client for [Laravel for Go](https://go.laravel.com): person, company and combined enrichment, Reveal (IP to company), Name to Domain and Prospector.

Go port of [jeffersongoncalves/laravel-clearbit](https://github.com/jeffersongoncalves/laravel-clearbit). A refused call is a `*clearbit.APIError` (the body's `error.message`, `error.type` or `message`, the status and the whole body) instead of a `null`; an empty argument is a `*clearbit.ArgumentError` and sends nothing.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-clearbit
```

```go
import "github.com/jeffersongoncalves/laravel-go-clearbit"

laravel.Options{
	Packages: []laravel.Package{clearbit.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `CLEARBIT_API_KEY` | | Secret key, sent as the basic-auth user |

## Usage

```go
c := clearbit.From(r)

person, err := c.Person(r, "ann@acme.com")
company, err := c.Company(r, "acme.com")
both, err := c.Combined(r, "ann@acme.com")
visitor, err := c.Reveal(r, "203.0.113.7")
domain, err := c.NameToDomain(r, "Acme Inc")
people, err := c.Prospector(r, "acme.com", clearbit.ProspectorSearch{Role: "engineering", PageSize: 10})
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
