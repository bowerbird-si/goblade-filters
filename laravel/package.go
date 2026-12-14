// Package laravel installs the PHP BladeFilters service provider's equivalent
// in a Laravel for Go application.
package laravel

import (
	"slices"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-filters"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
)

// PrecompileWith composes application precompiler passes with BladeFilters,
// for example PrecompileWith(filters.WithPrecompiler(expandAliases)).
func PrecompileWith(opts ...filters.Option) func(goblade.Source) (string, error) {
	return filters.PrecompileWith(opts...)
}

// BladeOption installs the BladeFilters provider on an existing Blade
// package, for example blade.Package(BladeOption(filters.WithFilters(registry))).
// GoBlade v0.8.0 keeps a single adapter precompiler slot, so do not also pass
// blade.WithPrecompiler; supply application precompiler passes with
// filters.WithPrecompiler instead.
func BladeOption(opts ...filters.Option) blade.Option {
	return compose(
		blade.WithExtensions(filters.Extensions(opts...)...),
		blade.WithPrecompiler(PrecompileWith(opts...)),
	)
}

// Package installs goblade with BladeFilters, for example
// Package([]blade.Option{blade.WithFS(views)}, filters.WithFilters(registry)).
// Do not pass blade.WithPrecompiler inside bladeOpts; pass application
// precompiler passes with filters.WithPrecompiler instead.
func Package(bladeOpts []blade.Option, opts ...filters.Option) framework.Package {
	return blade.Package(append(slices.Clone(bladeOpts), BladeOption(opts...))...)
}

func compose[S any, O ~func(*S)](opts ...O) O {
	return func(s *S) {
		for _, opt := range opts {
			opt(s)
		}
	}
}
