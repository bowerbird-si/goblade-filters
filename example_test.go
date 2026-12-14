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

func ExampleFilters_Register() {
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
		fmt.Println(err)
		return
	}
	engine := goblade.New(filters.Extensions(filters.WithFilters(registry))...)
	for _, cents := range []int{1295, -12} {
		html, err := engine.RenderString("{{ cents | priceLabel | currency:'USD' }}", map[string]any{"cents": cents})
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(html)
	}
	// Output:
	// USD 12.95
	// USD -0.12
}
