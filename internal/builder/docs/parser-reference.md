## Builder core (builder.go)

```go
type Builder struct {
    tokens  []lexer.Token
    pos     int
    errors  []*Error
    options *Options
}
type Options struct { Tolerant, Loc, Range bool } // builder.go:32
type Error   struct { Message string; Line, Column int } // builder.go:13
```

- `New(input string, opts *Options) *Builder` (builder.go:39) — tokenizes immediately.
- `(*Builder) Build() (*ast.SourceUnit, error)` (builder.go:56) — top loop over `parseSourceUnitElement`.
- `(*Builder) Errors() []*Error` (builder.go:89) — recovered errors (surfaced to callers via [[parser-index]] `ParseWithErrors`).

**Dispatch tables (the map of "keyword → parse function"):**
- `parseSourceUnitElement` (builder.go:93) — pragma / import / contract|interface|library|abstract / struct / enum / function / event / error / using / type / file-level const.
- `parseContractBodyElement` (builder.go:309) — function / constructor / modifier / fallback / receive / struct / enum / event / error / using / type / state-variable.

## Files (by construct)

| File | Lines | Parses |
|------|------:|--------|
| builder.go | ~574 | entry, dispatch, contract/function/modifier/constructor/fallback/receive, pragma, import, inheritance |
| expressions.go | ~692 | the precedence ladder + primary expressions, calls, literals |
| statements.go | ~848 | blocks, if/for/while/do, return/emit/revert, try/catch, **assembly (Yul)**, unchecked, var-decls, tuple-decls |
| types.go | ~576 | type names, mappings, function types, arrays, struct/enum/event/error/using/UDVT definitions, params, state vars |
| helpers.go | ~296 | token navigation, error recovery, contextual-keyword handling, `setLocation` |
