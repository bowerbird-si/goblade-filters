package laravel_test

import (
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-filters"
	filterblade "github.com/bowerbird-si/goblade-filters/laravel"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
)

func TestLaravelPackage(t *testing.T) {
	views := fstest.MapFS{
		"page.blade.html":            {Data: []byte(`[[greeting]]|<x-card title="{{ name | upper }}" />|{{ name | tag }}`)},
		"components/card.blade.html": {Data: []byte(`<b>{{ title }}</b>`)},
	}
	f := filters.New()
	if err := f.Register("tag", func(v any, _ ...any) (any, error) {
		s, err := filters.Text(v)
		return "<" + s + ">", err
	}); err != nil {
		t.Fatal(err)
	}
	composition := filters.WithPrecompiler(func(src goblade.Source) (string, error) {
		return strings.ReplaceAll(src.Text, "[[greeting]]", "{{ name | trim | ucfirst }}"), nil
	})
	for _, tc := range []struct {
		name string
		pkg  framework.Package
	}{
		{"provider", filterblade.Package([]blade.Option{blade.WithFS(views)}, filters.WithFilters(f), composition)},
		{"extension", blade.Package(blade.WithFS(views), filterblade.BladeOption(filters.WithFilters(f), composition))},
		{"plain Blade", blade.Package(blade.WithFS(views))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, err := framework.New(framework.Options{
				Env:      config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir()}),
				Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
				Packages: []framework.Package{tc.pkg},
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := app.Close(); err != nil {
					t.Error(err)
				}
			})
			ctx := app.Context(t.Context())
			e, err := blade.Environment(ctx)
			if err != nil {
				t.Fatal(err)
			}
			html, err := e.Render("page", map[string]any{"name": "jane"}, goblade.WithContext(ctx))
			if tc.name == "plain Blade" {
				if err == nil {
					t.Fatal("filter syntax worked with no installed provider")
				}
				return
			}
			if err != nil || html != "Jane|<b>JANE</b>|&lt;jane&gt;" {
				t.Fatalf("render = %q, %v", html, err)
			}
		})
	}
}
