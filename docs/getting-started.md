# Getting started

Install goblade-filters, attach it to a goblade engine and render an escaped echo with two filters.

## Install

Use Go 1.27 or later. This version targets goblade 0.9.

```sh
go get github.com/bowerbird-si/goblade-filters
```

## Render a template

```go
package main

import (
	"fmt"
	"log"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-filters"
)

func main() {
	engine := goblade.New(filters.Extensions()...)
	html, err := engine.RenderString("Hello, {{ name | trim | ucfirst }}!", map[string]any{"name": "  jane  "})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(html)
}
```

This prints `Hello, Jane!`. The same options cover loaded views when you pass a loader to `goblade.New`.

For application-wide registration, use [Laravel for Go](laravel.md). See the [filter reference](filters.md) for pipe syntax and custom registration.
