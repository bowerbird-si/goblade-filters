# Cookbook

Format product dates, prices and links in a view, or register a custom filter to apply an application’s amount format.

## Display a product

Use the engine from [Getting started](getting-started.md). In the handler, supply the title, a display price and an absolute UTC-compatible date:

```go
data := map[string]any{
	"title": " Birch desk ",
	"price": "249.00",
	"available": "2027-01-02T00:30:00+02:00",
}
html, err := engine.RenderString(
	`<a href="/products/{{ title | slug }}">{{ title | trim | ucfirst }}</a>
<p>{{ price | currency:'EUR',false }} · {{ available | date:'j F Y' }}</p>`, data)
```

The link is `/products/birch-desk`, the price is `249.00 EUR`, and the date is `1 January 2027` in UTC. Format or round the price before handing it to the template.

## Register a custom price label

Register a callback that accepts a signed count of cents and formats it with two places. Invalid input fails the render through the filter’s error. Import `fmt`, `goblade` and `filters` for this example.

```go
registry := filters.New()
err := registry.Register("priceLabel", func(value any, _ ...any) (any, error) {
	cents, err := filters.Integer(value)
	if err != nil {
		return nil, err
	}
	dollars, remainder := cents/100, cents%100
	if cents < 0 {
		return fmt.Sprintf("-%d.%02d", -dollars, -remainder), nil
	}
	return fmt.Sprintf("%d.%02d", dollars, remainder), nil
})
if err != nil {
	return err
}

engine := goblade.New(filters.Extensions(filters.WithFilters(registry))...)
html, err := engine.RenderString("{{ cents | priceLabel | currency:'USD' }}", map[string]any{"cents": 1295})
```

With `cents = 1295` the template prints `USD 12.95`. The [Go example](../example_test.go) checks the output and the negative sub-dollar case.
