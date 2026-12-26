# internal/builder

The authoritative hand-written recursive-descent parser turns lexer tokens into an
`*ast.SourceUnit`. The ANTLR files in `grammar/` are reference only, not runtime.
New Solidity syntax requires edits here.

## Layout

| File | Responsibility |
|---|---|
| `builder.go` | Entry, source-unit and contract dispatch, declarations, imports and inheritance. |
| `expressions.go` | Precedence ladder, primary expressions, calls and literals. |
| `statements.go` | Statements, local declarations, tuples and inline assembly. |
| `types.go` | Types, parameters, state variables and definitions. |
| `helpers.go` | Token navigation, recovery, contextual keywords and source positions. |

## Run and verify

- Run `go test -count=1 ./...` from the repository root.
- Add syntax regression tests in `pkg/parser/`; use `ParseWithErrors` to detect recovery.

## Invariants

- `expect(t)` advances on a match. On mismatch it records an error, does not
  advance in tolerant mode, and advances in non-tolerant mode to avoid loops.
  `synchronize` skips to the next semicolon or top-level keyword after an error.
- `nextTokenIs` looks ahead one token without consuming it.
- Contextual keywords `from`, `error`, `revert`, `global`, `transient`, `layout`
  and `at` are valid identifiers. Use `expectMemberName()` for declaration names,
  named arguments and call-option names, not bare `expect(IDENTIFIER)`.
- Local-declaration lookahead must accept contextual keywords in dotted type paths
  and declaration names, matching `parseVariableDeclaration`.
- An elementary type followed by `(` starts a conversion, not a declaration.
  Preserve expression statements such as `address(x).call(b);`.
- `setLocation` needs a case for every new AST node to populate `Loc`/`Range`.
  New nodes also need a `NodeType`, `Walk`/`WalkSimple` cases and a
  `SimpleVisitor` callback in `pkg/ast/`.
- Assembly consumes the optional dialect string and flags group before its block.
  Consume any future optional pre-block syntax too, or tolerant recovery can
  discard the remainder of the file.
- Every Yul name, operand, call head and path member uses `isYulIdentifier` /
  `expectYulIdentifier`. All keywords except Yul's `let if for switch case default
  function break continue true false hex` are ordinary Yul identifiers.
  This includes `address`, `return`, `revert`, `from`, `error` and `g.address`.
- Yul function return variables follow `RIGHT_ARROW` (`->`), not `ARROW` (`=>`).
- Known gap: Yul `:=` lexes as `COLON` + `ASSIGN`, splitting assignments into
  separate nodes. w3goaudit rewrites the colon to a space inside assembly with
  `normalizeYulAssignmentsForParser`.
- Yul declarations require dot-free names; references may use dotted paths such
  as `sig.offset`, `sig.length`, `x.slot` and `x.offset`. Both operand and
  assignment-target parsing consume path suffixes into the single `Name` field,
  preserving the public AST shape without a new node type.
- Declaration lookahead skips dotted type paths before array dimensions.
- For-loop initializers use statement dispatch: declaration lookahead, tuple,
  then expression. Do not use `isTypeName()` to classify all identifiers.
- Tuple speculation restores the position to before `(` and drops speculative
  errors when the tuple is not a declaration.
- Known gap: tuple assignments whose components all parse as type names still
  become nameless `VariableDeclarationStatement` variables. Changing this AST
  requires a coordinated w3goaudit change.
- Using-list entries use `parseUsingFunctionPath` and keep dotted paths in `Functions`.
- Custom-error parameter names accept contextual keywords, as event/function parameters do.
- Each binary precedence level captures `startTok := b.peek()` before its left
  operand and calls `setLocation(node, startTok, b.previous())` for the full span.
- `checkNumberUnit` accepts `wei`, `gwei`, `szabo`, `finney`, `ether`,
  `seconds` through `weeks`, and `years`, including units removed by newer Solidity.
- New binary operators use their precedence level; new primary forms use
  `parsePrimary`. Exponentiation is right-associative.
- The v0.1.16 try expression uses the ordinary call/member/index parser. A brace with
  a leading named option belongs to the call. The success block belongs to
  the try statement, including when it is empty.
- Wire new syntax into its source-unit, contract-body, statement or type dispatch.

## Read when

| When you need | Read |
|---|---|
| Builder API, dispatch locations or the detailed file table | [Parser reference](docs/parser-reference.md) |
| Token helpers, recovery traps or contextual-keyword regressions | [Token navigation and recovery](docs/token-recovery.md) |
| Assembly dialect/flags, Yul keywords, paths or historical parsing failures | [Assembly details](docs/assembly.md) |
| Declaration lookahead, tuple compatibility, using lists or custom errors | [Declaration details](docs/declarations.md) |
| Binary locations, legacy number units or the full precedence ladder | [Expression details](docs/expressions.md) |
| Adding a statement, type or definition | [Change checklist](docs/syntax-changes.md) |
