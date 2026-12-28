# goblade-filters

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-filters/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-filters/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-filters) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-filters/) [![PHP parity: core](https://img.shields.io/badge/parity-core%20%C2%B7%20546%20fixtures-green?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`conedevelopment/blade-filters`](https://github.com/conedevelopment/blade-filters): pipe filters for goblade. Use chains such as `{{ name | trim | upper }}` in escaped echoes.

Community package, not affiliated with Laravel.

The conformance suite replays 546 PHP-generated cases. The package is in alpha.

## Quick start

```sh
go get github.com/bowerbird-si/goblade-filters
```

```go
package filters_test

import (
	"fmt"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-filters"
)

func Example() {
	engine := goblade.New(filters.Extensions()...)
	html, err := engine.RenderString("Hello, {{ name | trim | ucfirst }}!", map[string]any{"name": "  jane  "})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(html)
	// Output: Hello, Jane!
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [conedevelopment/blade-filters](https://github.com/conedevelopment/blade-filters) 1.2.0 (commit `bf544e8af440`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| core | 81 | 48 | 32 | 1 | 546 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/goblade-filters/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- Expressions use goblade’s Go-first syntax. Multiline echoes and component attribute interpolation support pipes. Raw echoes and bound component expressions retain goblade’s syntax.
- `reverse` reverses Unicode code points. `date` reads absolute calendar dates in UTC and uses the epoch for invalid or unsupported input.
- The `Str` fallback uses a fixed set of value-reading methods, accepts underscore aliases and requires UTF-8 from `fromBase64`. Register macros in Go and install Laravel support explicitly.

[Migration guide](docs/migrating-from-php.md) · [Exact PHP and Go expectations](testdata/differences.json)

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/goblade-filters/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-filters` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
13 tests · 546 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`goblade`](https://github.com/bowerbird-si/goblade) ([docs](https://oss.bowerbird.si/goblade/)): the Blade engine that renders pipe filters.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [conedevelopment/blade-filters](https://github.com/conedevelopment/blade-filters). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->
