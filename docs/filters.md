# Pipe filters

Use pipe filters in regular Blade echoes and interpolated component attributes. Each stage receives the previous stage’s result and its own positional arguments.

```blade
{{ value | first | second:argument, another }}
<a href="/articles/{{ title | slug }}">Read</a>
<x-card title="{{ name | trim | ucfirst }}" />
```

The value and each argument use goblade expressions. A bar inside a quoted string, a bracketed expression or a comment stays inside that operand. Write logical OR as `||`. Filter names start with an ASCII letter or underscore and can also contain digits. A colon introduces a nonempty argument list. Write named-looking text as a quoted string.

## Built-ins

| Filter | Example | Output |
| --- | --- | --- |
| `currency` | `{{ '17.99' \| currency:'CHF' }}` | `CHF 17.99` |
| `currency` | `{{ '17.99' \| currency:'€',false }}` | `17.99 €` |
| `date` | `{{ '1999/12/31' \| date:'F j, Y' }}` | `December 31, 1999` |
| `trim` | `{{ '  a  ' \| trim }}` | `a` |
| `substr` | `{{ 'abcdef' \| substr:1,-2 }}` | `bcd` |
| `ucfirst` | `{{ 'ßtraße' \| ucfirst }}` | `SStraße` |
| `lcfirst` | `{{ 'John' \| lcfirst }}` | `john` |
| `reverse` | `{{ 'ábc' \| reverse }}` | `cbá` |

`currency` prefixes `$ ` by default. It appends the specified symbol after a space when the third argument is false in PHP terms. It preserves the input number’s text representation without rounding it. `trim` removes PHP’s default whitespace and NUL at both ends. `substr` counts Unicode code points. A negative start counts from the end, a negative length leaves that many code points off the end, and an omitted or nil length runs to the end.

`date` defaults to the PHP format `Y-m-d`. It reads `1999-12-31`, `1999/12/31`, `31-12-1999`, `31.12.1999`, `12/31/1999`, `31 December 1999`, `December 31, 1999` and `19991231`. Append a time such as `23:59:59+02:00` and the formatter converts it to UTC. Invalid or unsupported dates, including date text longer than 256 bytes after trimming, format as the Unix epoch.

## Resolution and Str methods

Names resolve to the built-ins first, then an exact custom name, then a case-insensitive `Str` name. `afterLast`, `AFTERLAST` and `after_last` select the same fallback. `ltrim` and `rtrim` are fallback methods.

| Purpose | Fallback names |
| --- | --- |
| Case and naming | `apa`, `camel`, `convertCase`, `headline`, `initials`, `kebab`, `lower`, `pascal`, `snake`, `studly`, `title`, `ucsplit`, `ucwords`, `upper` |
| Search and boundaries | `after`, `afterLast`, `before`, `beforeLast`, `between`, `betweenFirst`, `charAt`, `chopEnd`, `chopStart`, `contains`, `containsAll`, `doesntContain`, `doesntEndWith`, `doesntStartWith`, `endsWith`, `finish`, `is`, `length`, `position`, `start`, `startsWith`, `substrCount` |
| Text editing | `deduplicate`, `excerpt`, `limit`, `ltrim`, `mask`, `padBoth`, `padLeft`, `padRight`, `remove`, `repeat`, `replace`, `replaceArray`, `replaceEnd`, `replaceFirst`, `replaceLast`, `replaceStart`, `rtrim`, `squish`, `substrReplace`, `swap`, `take`, `unwrap`, `wordCount`, `wordWrap`, `words`, `wrap` |
| Formatting and conversion | `ascii`, `fromBase64`, `inlineMarkdown`, `markdown`, `numbers`, `plural`, `pluralPascal`, `pluralStudly`, `singular`, `slug`, `toBase64`, `transliterate` |
| Matching and checks | `isASCII`, `isJSON`, `isMatch`, `isULID`, `isURL`, `isUUID`, `match`, `matchAll`, `replaceMatches` |

The incoming value stays in PHP’s first argument position. For `match` and `replace` that position is the pattern and search term respectively. For example, `{{ 'b' | replace:'X','abc' }}` prints `aXc`. Keep goblade’s default formatting helpers enabled when using the fallback.

A chain preserves types between filters. In its final position, nil and false echo as empty text, true echoes as `1`, and numbers become PHP-style text. A collection such as the result of `matchAll` requires a subsequent filter that converts it to text. Markdown and trusted HTML values are escaped when they are the final result.

## Custom filters

Use [the registration recipe](cookbook.md#register-a-custom-price-label) to install a function on a registry. `Text` reads scalar text in PHP terms, and `Integer` truncates a float or converts an entire numeric string. Unsupported values return `ErrArgument`. A registry’s `Apply` method also works without a template.

`Register` replaces an existing macro of the same name. Built-in names and `hasMacro` are reserved. `Extend(other, false)` preserves names already registered and `Clear` removes custom entries. In a template, `{{ 'priceLabel' | hasMacro }}` reports whether the exact name is registered. Custom callbacks can run concurrently.
