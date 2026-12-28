# Migrating from PHP

Keep Blade’s pipe notation and migrate expressions and provider configuration to Go. The PHP oracle covers v1.2.0 of conedevelopment/blade-filters.

```blade
{{-- PHP Blade --}}
{{ $name | trim | upper | limit:20 }}
```

```blade
{{-- goblade --}}
{{ name | trim | upper | limit:20 }}
```

| PHP | Go |
| --- | --- |
| `BladeFilters::macro` | `registry.Register(name, fn)` |
| `BladeFilters::mixin` | `registry.Extend(other, replace)` |
| `BladeFilters::hasMacro` | `registry.Contains(name)` or the `hasMacro` filter |
| `BladeFilters::flushMacros` | `registry.Clear()` in application code |
| `BladeFiltersCompiler::compile` | `filters.Precompile(goblade.Source{Text: template})` |
| Composer provider discovery | `filterblade.Package` or `filterblade.BladeOption` |
| `MissingBladeFilterException` | `errors.Is(err, filters.ErrMissingFilter)` |

## Template differences

- Write Go-first expressions. Use `+` for concatenation, `||` for logical OR, `func(x) => expr` for closures and `condition ? yes : no` for a ternary. Compute bitwise operations in Go before rendering. An undefined view key follows goblade’s missing-key policy.
- Each filter pipe needs an ASCII name. Write argument expressions after a colon and separate them with commas. A quoted pipe or closing brace stays in its string. Multiline pipes work and directive arguments keep goblade’s expression syntax.
- Use `{{ ... }}` for a filtered echo, including a quoted or unquoted interpolated component attribute. Raw echoes and bound component expressions keep their usual engine behavior. With goblade v0.10, a single at sign escapes an echo and two at signs allow the echo to evaluate.
- `reverse` reverses Unicode code points. For `date`, compute relative dates in Go and pass an absolute value. Invalid calendar dates resolve to the UTC epoch.
- Register custom filters in Go, including former `Str` macros. `hasMacro` recognizes these registrations and answers false for other input types. `Filters.Apply` is the public name dispatcher.
- The `Str` fallback accepts underscores in names and exposes the methods listed in the [filter reference](filters.md#resolution-and-str-methods). Keep generator methods and registry mutations in Go. Convert invalid UTF-8 from base64 before using it as template text.

The [coverage matrix](../parity.toml) lists the upstream abilities. [The divergence file](../testdata/differences.json) pins both outcomes whenever the Go compiler, renderer or registry differs from a recorded PHP result.
