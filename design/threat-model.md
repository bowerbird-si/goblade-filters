# Pipe filters threat model

This extension lowers the filter syntax in escaped goblade echoes and dispatches filters over render-time values. It follows [goblade’s threat model](https://github.com/bowerbird-si/goblade/blob/main/design/threat-model.md). Template source and callbacks are application code. View values may come from an untrusted request.

| Boundary | Invariant | Evidence |
| --- | --- | --- |
| Source and data | The scanner sees trusted template source. Each helper receives evaluated values, including strings with pipes, braces and NULs. | `TestEscaping`, `FuzzRenderFiltered` |
| Filter names | Names are ASCII identifiers and emitted as quoted literals. The resolver uses seven built-ins, registered macros and a fixed set of string functions. | `TestRegistry`, `TestConformance` |
| Escaping | The trailing helper returns a string for the original escaped echo. Raw and escaped-literal echoes keep their native behavior. | `TestEscaping`, `TestCompilerBoundaries` |
| Syntax | A forward lexical scan locates delimiters and pipe stages. Emitting helper calls grows by a fixed amount per stage. The source and stage count have hard limits. | `TestResourceLimits`, `FuzzPrecompile` |
| Str calls | A separate goblade engine evaluates the selected method with fixed helper names and evaluated arguments. View values are never used to construct that expression. Its default work and output limits apply per call. | `TestResourceLimits`, `TestConformance` |
| Registry | A mutex protects registration and lookup. The helper releases the lock before invoking application code. | `TestConcurrentRegistry` under the race detector |

Custom filter code can perform its own I/O or allocate memory. The application owns that code, cancellation behavior and any work limits beyond the package’s checks. Data with a key equal to a reserved helper name can shadow the engine binding and cause rendering to fail. Only trusted application code should supply callable bindings.

The extension provides HTML text escaping through goblade. It does not sanitize HTML or apply JavaScript, CSS or URL validation. See [Security](../docs/security.md) for application guidance.
