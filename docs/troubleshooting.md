# Troubleshooting

Use syntax diagnostics and filter error sentinels to locate failures in pipe chains, argument conversions and application registration.

| Symptom | Cause and fix |
| --- | --- |
| Expected a filter name | A pipe needs an ASCII name. Check for a trailing pipe or a quoted or numeric name. |
| Expected filter arguments after the colon | Remove the colon or supply at least one positional argument. |
| `errors.Is(err, filters.ErrMissingFilter)` | Check the exact custom name or the list of fallback methods. Confirm the application installed the filters. |
| `errors.Is(err, filters.ErrArgument)` | The filter or its result could not be converted. Check argument positions and the expected value types. |
| `errors.Is(err, filters.ErrReservedFilter)` | Pick a macro name other than a built-in or `hasMacro`. |
| `errors.Is(err, goblade.ErrLimit)` | Reduce template size, chain length or a filter’s expansion size. |
| The date shows `1970-01-01` | Supply a supported absolute date, such as `2027-01-02`. |
| A component value displays literal entities | Interpolated attributes are escaped when goblade builds the attribute. An echo of that attribute in the component may apply goblade’s escaping again. |

Use `errors.Is` on errors returned by the renderer. goblade can attach a diagnostic with a source position and a render or syntax kind while retaining the filter error for matching. See [escaping and limits](security.md).
