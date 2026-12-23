# pkg/parser — Public API

## Purpose

The package external consumers import (`github.com/th13vn/solast-go/pkg/parser`). Thin facade over [[builder]] + [[ast-index]]. This is the only API surface w3goaudit depends on — keep it backward-compatible.

## parser.go

**Options** (parser.go:14):
```go
type Options struct {
    Tolerant bool // collect & recover from errors instead of stopping
    Loc      bool // attach line/column
    Range    bool // attach byte offsets
}
```

**Errors:**
- `Error{Message string; Line, Column int}` (parser.go:36) — JSON-tagged.
- `ParserError{Errors []*Error}` (parser.go:24) — implements `error` (returns first message).

**Functions:**
- `Parse(input string, opts *Options) (*ast.SourceUnit, error)` (parser.go:47) — non-tolerant: first error is fatal; tolerant: returns the AST and **discards** recovered errors.
- `ParseWithErrors(input string, opts *Options) (*ast.SourceUnit, []*Error, error)` (parser.go:92) — like `Parse` but ALSO returns recovered errors in tolerant mode (empty slice = clean). Use this when silent truncation must be detectable. *w3goaudit's builder uses this to warn on incomplete extraction.* Added in v0.1.6.
- `ParseReader(io.Reader, *Options)` (parser.go:133), `ParseToJSON(input, *Options) ([]byte, error)` (parser.go:142, 2-space indent).
- `Visit(node, Visitor)` / `VisitSimple(node, *SimpleVisitor)` (parser.go:151) — wrap `ast.Walk`/`ast.WalkSimple`.
- Type aliases (parser.go:161): `Visitor`, `BaseVisitor`, `SimpleVisitor` re-exported from `ast`.

## Compatibility rules

- Never change an existing exported signature; ADD new functions (as `ParseWithErrors` was added).
- The JSON shape of `ParseToJSON` / serialized nodes is a consumer contract — additive changes only.

## Tests

- `parser_test.go` — broad construct coverage (the main suite).
- `struct_contextual_keyword_test.go` — regression for the contextual-keyword member desync (struct field / enum value named `from`) and `ParseWithErrors` surfacing tolerant errors.
- `named_args_contextual_keyword_test.go` — regression for every contextual keyword as a named argument and for `from` as a call-option name, including preservation of later functions and clean `ParseWithErrors` results.
- `TestLocalVarContextualKeyword` proves the v0.1.11 local-declaration repair:
  storage, memory, elementary, and calldata declarations may use contextual
  keyword names without recovered errors or loss of later functions.
- `parse_loss_backlog_test.go` pins the real-corpus parse-loss backlog (166
  tolerant diagnostics across 23 files, reduced to six parser root causes):
  Yul builtins spelled like Solidity keywords (`address()`, `return`,
  `revert`), Yul function `->` return variables, dotted `using { L.f }` entries,
  contextual-keyword custom-error parameter names, identifier-led for-init
  expressions, qualified array local types, and tuple assignments with
  `a[i].m` components. Every test also asserts the declaration after the
  construct survives. Helpers `decodeAST` / `findNodes` assert on AST node
  structure rather than substrings.
- `elementary_conversion_call_test.go` proves the v0.1.12 repair:
  `address(x).call/.delegatecall/.staticcall`, `{value: ...}` calls, the
  OpenZeppelin `Address` helper idiom, assigned results and `uint256(n)` /
  `bytes32(h)` member calls at statement start parse with no recovered errors
  and keep their call node. The declaration side asserts a
  `VariableDeclarationStatement` node, because parameters are
  `VariableDeclaration` nodes too and would satisfy a weaker check.
- `try_call_options_test.go` checks call options, contract creation, empty
  success blocks, call spans and preservation of catches and later functions.
- `try_nested_test.go` covers both AST walkers, constructor options, nested
  return bindings and typed catch clauses. A missing catch is a syntax error.
