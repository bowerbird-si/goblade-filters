# Laravel for Go

Register the filter provider once to enable regular echo pipes in loaded views, inline renders and interpolated component attributes.

```go
import (
	"github.com/bowerbird-si/goblade-filters"
	filterblade "github.com/bowerbird-si/goblade-filters/laravel"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
)

func viewPackage(views blade.Option, registry *filters.Filters) framework.Package {
	return filterblade.Package([]blade.Option{views}, filters.WithFilters(registry))
}
```

Add the returned package to `framework.Options.Packages`. Pass `blade.WithFS(views)` to use an embedded view filesystem, or pass nil options to `filterblade.Package` for goblade’s default view directory. If you already call `blade.Package`, include `filterblade.BladeOption(filters.WithFilters(registry))` among its options.

Pass source transforms as `filters.WithPrecompiler(fn)` when the application also rewrites view source. GoBlade v0.10.0 keeps a single adapter precompiler slot, so do not combine `blade.WithPrecompiler` with `filterblade.BladeOption` or `filterblade.Package` (the later option overwrites the earlier pass). The adapter runs `filters.WithPrecompiler` callbacks in argument order before the component attribute pass. For applications wiring the goblade options themselves, `filterblade.PrecompileWith` returns the callback for `blade.WithPrecompiler` and `filters.Extensions` supplies the engine extensions. With a custom tag namespace such as `ui`, also pass `filters.WithComponentNamespace("ui")` to the filter provider.

The [Laravel integration test](../laravel/package_test.go) exercises both installation entry points with a loaded component and an application precompiler.
