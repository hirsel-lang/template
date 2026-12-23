# Hirsel template

`hirsel.ai/template@1.0.1` compiles and renders [Mustache](https://mustache.github.io/)
templates. It renders HTML with auto-escaping or plain text, and it passes
every case of the core `mustache/spec` suites. It depends only on toolchain
`std@1` and has no authority: no files, network, clock or environment.
Every compile and render is bounded, so an untrusted template or context
cannot run away with memory or time.

A dependent that names this package `template` calls the `template` module
directly and the other two through it:

```hirsel
fn greet(name: String) -> Result[String, String] {
    let t = template.compile("<p>Hello, {{name}}!</p>", template.compile_limits())
        ?=> |e| "syntax error at \(e.line):\(e.col)"
    let ctx = template.value.map_of([template.value.entry("name", template.value.text(name))])
    template.render_html(t, ctx, template.partials(), template.render_limits())
        ?=> |_| "render failed"
}
```

## API

### `value`

`Value = Null | Bool(bool) | Int(i64) | Float(f64) | Text(String) | List(List[Value]) | Map(List[(String, Value)])`.
Maps keep their entries in insertion order, and a lookup takes the first entry
with the key.

- Builders: `null()`, `bool(b)`, `int(n)`, `float(x)`, `text(s)`, `list(items)`,
  `map()`, `map_of(entries)`, `entry(key, v)`.
- `set(mut m, key, v)` replaces the first entry named `key` in place or
  appends one. `push(mut l, v)` appends to a list. Both return false when the
  target has the wrong shape. `get(v, key)` views a map entry.
- `from_json(s, max_bytes)` reads JSON through `std.json`. Integers that fit
  `i64` become `Int`, and every other number becomes `Float`. An object keeps
  the first position of a repeated key and its last value. Input over
  `max_bytes` is refused with `TooLarge`, and `std.json` caps nesting at 128
  containers.

### `template`

- `compile(source, limits)` parses once into a reusable `Template`.
  `compile_limits()` allows 1 MiB of source, 65 536 tags and 64 nested
  sections. A `CompileError` gives a `kind` and the 1-based `line`/`col`
  (columns count Unicode scalars) of the offending tag. The kinds are
  `TooLarge`, `TooManyTags`, `TooDeep`, `UnclosedTag`, `EmptyTag`,
  `InvalidName`, `InvalidDelimiters`, `UnclosedSection`, `UnexpectedClose` and
  `MismatchedClose(expected, found)`.
- `partials()`, `add_partial(mut p, name, t)` and `compile_partial(mut p, name,
  source, limits)` build the set that `{{> name}}` draws from. Partials are
  compiled on their own, so they never inherit the caller's delimiters.
- `render_html(t, ctx, partials, limits)` escapes `&`, `<`, `>`, `"` and `'`
  in `{{name}}`. `{{{name}}}` and `{{& name}}` insert the value unescaped.
  Escaping does not depend on where the tag stands: element content and quoted
  attribute values are safe, while script, style, URL and unquoted attribute
  positions are not.
- `render_text(t, ctx, partials, limits)` escapes nothing, for CLI output,
  configuration and code generation.
- `RenderLimits` holds `max_output_bytes`, `max_depth` (nested sections and
  partials), `max_partial_depth`, `max_steps` (one per node visited and one per
  list item) and `strict_missing`. `render_limits()` sets 1 MiB, 64, 16, one
  million and false. `strict_limits()` is the same with `strict_missing` set.
  Rendering recurses, so raising `max_depth` into the tens of thousands can
  exhaust the stack.
- A `RenderError` is one of `MissingKey(name, line, col)` and
  `MissingPartial(name, line, col)`, raised only with `strict_missing`;
  `NotScalar(name, line, col)` when a tag interpolates a list, a map or a
  non-finite float; or `OutputLimit`, `DepthLimit`, `PartialDepthLimit` and
  `StepLimit`, each carrying the limit it hit. The output never exceeds
  `max_output_bytes`. Recursive partials stop at `max_partial_depth`, and an
  exponential expansion that prints nothing still stops at `max_steps`.

### `escape`

- `html(s)` and `push_html(mut out, s)` apply the escaping that `{{name}}`
  uses. The result is safe in element content and in quoted attribute values.
- `html_attr(s)` and `push_html_attr(mut out, s)` follow the OWASP attribute
  rule: every ASCII byte except letters, digits, `,`, `.`, `-` and `_` becomes
  `&#xHH;`. The result is safe in unquoted attribute values too.

## Semantics

- Names resolve through the context stack from the innermost frame, which is
  the first frame that is a map holding the name's first dotted segment. The
  later segments must resolve inside that value, with no fallback to outer
  frames. `.` is the current frame.
- `Null`, `false` and the empty list are falsey. Everything else, including
  `0` and `""`, is truthy. A list section renders once per item, and any
  other truthy value renders once with that value pushed.
- Scalars interpolate as text: `Null` as empty, booleans as `true`/`false`,
  integers in decimal and floats in their shortest round-trip form
  (`1.21`, `1000.0`).
- Standalone lines follow the spec. A section, inverted, close, comment,
  partial or delimiter tag alone on a line removes that line. A standalone
  partial indents each line of its own template text by the tag's leading
  whitespace, and nested standalone partials add their indents together.
  Interpolated values are never re-indented. Lambdas, inheritance and dynamic
  names (the optional `~` spec modules) are not implemented.

## Verification

```bash
hirsel fmt --check .
hirsel check . --frozen
hirsel test . --all --frozen --rerun
hirsel audit . --frozen
```

CI also builds `examples/consumer` against the packed library with the
shared consumer check from `hirsel-lang/testing` (see
`.github/workflows/laws.yml`). The consumer renders through the archive as a
dependent with an empty authority ceiling, `hirsel audit` exits 2 if the
library reaches any authority, and the check tool verifies the receipt.

`laws/spec_cases.hirsel` holds the 136 cases of `interpolation`, `sections`,
`inverted`, `comments`, `delimiters` and `partials` from `mustache/spec`,
generated by `tools/spec_cases`: put a `mustache/spec` checkout in a directory `SPEC` under
the repository, then run `hirsel run . --frozen -- SPEC` in `tools/spec_cases` and
`hirsel fmt laws/spec_cases.hirsel`.
