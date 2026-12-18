# solast-go
A hand-written Solidity parser in Go that turns source text into tokens and an AST for w3goaudit.
A change is done when `go test -count=1 ./...` passes and the public parser output stays backward compatible.

## What the code will not tell you
| Path or thing | Why it matters |
|---|---|
| Package `AI.md` files | `internal/lexer`, `internal/builder`, `pkg/ast`, `pkg/parser`, `pkg/version`, `cmd/solast`, `grammar` and `scripts` each have an `AI.md` with file and line references. Read the one for the package you change. |
| `internal/builder/` | The authoritative recursive-descent parser. |
| `grammar/`, `scripts/`, `make generate` | Reference ANTLR grammar and generation only. They do not affect runtime behavior. |
| `pkg/parser` and the JSON node shape | Public contracts consumed by w3goaudit. |
| `VERSION` | Module version, paired with a `vX.Y.Z` git tag. It is unrelated to the Solidity versions in `pkg/version`. |

## Run and verify
- Build: `go build -o solast ./cmd/solast`
- Verify: `go test -count=1 ./...`
- Additional gates: `go test -race -count=1 ./...`, `go test -shuffle=on -count=3 ./...`, `go vet ./...`

## Invariants
- New syntax requires lexer, builder and AST edits by hand, because the parser is hand-written and editing `grammar/*.g4` or running `make generate` does not change runtime behavior.
- Tolerant mode is the default for tooling. `expect()` does not advance on mismatch, and recovery uses `synchronize()`. Use `expectMemberName()` for declaration names and prefer `ParseWithErrors` to detect truncation, because mishandled tokens can silently drop the rest of a contract.
- Handle contextual keywords `from`, `error`, `revert`, `global`, `transient`, `layout` and `at` in the lexer and `isContextualKeyword`/`expectMemberName`, because they can be identifiers.
- Local-variable declaration lookahead must accept the same contextual-keyword names as `parseVariableDeclaration`, including `UserInfo storage from = ...`.
- When `(` follows an elementary type, local-declaration lookahead must choose the expression path, so statement-leading conversions such as `address(x).call(b)` and `address(x).delegatecall(b)` are not dropped.
- Inside assembly, every non-Yul keyword is a Yul identifier via `isYulIdentifier`. Preserve `address()`, `return(p, n)` and `revert(p, n)`. Other syntax repairs cover Yul `->`, dotted using entries, error parameter names, for-init, qualified array locals and tuple backtracking; see `internal/builder/AI.md`.
- The number-unit list accepts the pre-0.7 `szabo` and `finney` units.
- Named arguments and call-option names use `expectMemberName()`. Forms such as `receiveWithAuthorization({from: ...})` must parse without recovery.
- Changes to `pkg/parser` and the JSON node shape must be additive, because w3goaudit consumes them as public contracts.
- The module version is the `VERSION` file plus a matching `vX.Y.Z` git tag, because the Go module proxy indexes the tagged version.
- To update grammar or add Solidity syntax, use the global `w3goaudit-dev` skill, which superseded the retired `solast-go-update` skill (see NOW.md).

## Read when
Records outside the code. Search old ones with `rg -l <topic> <folder>`.
| When you need | Read |
|---|---|
| Current work and unresolved owner decisions | `.vscode/.ai/NOW.md` |
| What the project does | `docs/overview.md` |
| Pipeline internals | `docs/architecture.md` |
| Installation and first parse | `docs/getting-started.md` |
| Development setup and adding syntax | `docs/development.md` |
| Contribution flow | `docs/contributing.md` |
| Durable history attribution or Git cold-cache diagnosis | `rg -l <topic> .vscode/.ai/context/` |
| Latest recorded parser and OIF integration verification | `gzip -cd .vscode/.ai/archive/STATUS-20261123.md.gz` |
| Old plans, specs, reports | `rg -l <topic> docs .vscode`; legacy boards are compressed under `.vscode/.ai/archive/` |
