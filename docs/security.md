# Security

Templates and custom filters are trusted application code. View values flow to filters at render time and regular filtered echoes apply goblade’s HTML escaping.

Keep the `gobladeFiltersPipe` and `gobladeFiltersEcho` bindings reserved in engine options, template locals and view data. Pass an explicit set of top-level view data keys when rendering request-derived maps. A conflicting binding can make a filtered echo fail.

The package lowers only source text. Filter names are static ASCII words. Data that contains pipes, braces or markup goes through the chain as values. The last stage returns plain text even when a custom filter returns `goblade.HTML`. Raw echoes retain goblade’s behavior. Use context-appropriate handling for JavaScript, CSS, URLs and HTML attribute values, and use goblade’s raw-HTML APIs only for markup you trust.

## Limits

The package permits up to 64 stages per echo and limits source and built-in filter text to 8 MiB. The date parser accepts up to 256 input bytes. goblade applies its own source, expression, work and output limits. `Str` helper calls run with goblade’s default budgets for a separate helper evaluation, so those calls do not share the outer render’s remaining work. Custom callbacks must bound their own allocations and safely handle concurrent use.

For context and evidence, see the [threat model](../design/threat-model.md). Follow the [security policy](../SECURITY.md) for private vulnerability reports.
