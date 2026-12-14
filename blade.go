package filters

import (
	"context"
	"fmt"
	"maps"

	"github.com/bowerbird-si/goblade"
)

// Option configures the equivalent of PHP's BladeFilters service provider.
type Option func(*settings)

type settings struct {
	registry   *Filters
	namespaces map[string]string
	passes     []func(goblade.Source) (string, error)
}

// WithFilters supplies the application's BladeFilters registry, for example
// Extensions(WithFilters(registry)).
func WithFilters(f *Filters) Option { return func(s *settings) { s.registry = f } }

// WithPrecompiler runs a trusted source pass before the filter compiler.
// For example, Extensions(WithPrecompiler(expandAliases)).
func WithPrecompiler(fn func(goblade.Source) (string, error)) Option {
	return func(s *settings) {
		if fn != nil {
			s.passes = append(s.passes, fn)
		}
	}
}

// WithComponentNamespace records an additional component tag namespace for
// PrecompileWith. Register the same namespace with goblade, for example use
// WithComponentNamespace("ui") with a goblade registration for <ui:card>.
func WithComponentNamespace(name string) Option {
	return func(s *settings) {
		if s.namespaces == nil {
			s.namespaces = make(map[string]string)
		}
		s.namespaces[name] = ""
	}
}

func configure(opts []Option) settings {
	var s settings
	for _, opt := range opts {
		if opt != nil {
			opt(&s)
		}
	}
	if s.registry == nil {
		s.registry = New()
	}
	return s
}

// Extensions installs the BladeFilters helpers and compiler extension, for
// example goblade.New(filters.Extensions(filters.WithFilters(registry))...).
func Extensions(opts ...Option) []goblade.Option {
	s := configure(opts)
	f := s.registry
	return []goblade.Option{
		goblade.WithShare(pipeHelper, f.pipe),
		goblade.WithShare(echoHelper, f.echo),
		goblade.WithEchoSourceTransform(rewritePreservingLines),
		goblade.WithPrecompilerContext(func(src goblade.Source, ctx goblade.PrecompilerContext) (string, error) {
			namespaces := ctx.TagNamespaces()
			if namespaces == nil {
				namespaces = make(map[string]string)
			}
			maps.Copy(namespaces, s.namespaces)
			return s.precompile(src, namespaces)
		}),
	}
}

func (f *Filters) pipe(ctx context.Context, value any, name string, args ...any) (any, error) {
	return f.apply(ctx, name, value, args)
}

func (f *Filters) echo(ctx context.Context, nameValue any, name string, args ...any) (any, error) {
	out, err := f.apply(ctx, name, nameValue, args)
	if err != nil {
		return nil, err
	}
	// Always hand a plain string to goblade's regular HTML-escaping echo.
	// In particular, a custom filter returning HTML cannot bypass the echo.
	s, err := boundedText(out)
	if err != nil {
		return nil, fmt.Errorf("filter %q result: %w", name, err)
	}
	return s, nil
}

// Precompile is the BladeFiltersCompiler source pass for a full template.
// For example, Precompile(goblade.Source{Text: "{{ name | trim }}"}).
func Precompile(src goblade.Source) (string, error) {
	return compileTemplate(src.Text, nil, true)
}

// PrecompileWith composes application passes with the component-attribute
// part of BladeFiltersCompiler. Install Extensions alongside it for ordinary
// echoes. Use both when an adapter replaces goblade's precompiler pipeline.
func PrecompileWith(opts ...Option) func(goblade.Source) (string, error) {
	s := configure(opts)
	return func(src goblade.Source) (string, error) {
		return s.precompile(src, s.namespaces)
	}
}

func (s settings) precompile(src goblade.Source, namespaces map[string]string) (string, error) {
	for _, pass := range s.passes {
		text, err := pass(src)
		if err != nil {
			return "", err
		}
		if len(text) > maxFilterBytes {
			return "", goblade.ErrLimit
		}
		src.Text = text
	}
	return compileTemplate(src.Text, namespaces, false)
}
