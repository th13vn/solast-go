# solast-go

A hand-written Solidity parser in Go. It converts source text to tokens and an AST for w3goaudit.
Each package has its own AI.md with file and line references.

## Layout

| Path | What |
|---|---|
| `internal/lexer/` | Tokenizer. See [package map](internal/lexer/AI.md). |
| `internal/builder/` | Authoritative recursive-descent parser. See [package map](internal/builder/AI.md). |
| `pkg/ast/` | AST node structs and visitor walkers. See [package map](pkg/ast/AI.md). |
| `pkg/parser/` | Public API: Parse, ParseWithErrors, ParseToJSON. See [package map](pkg/parser/AI.md). |
| `pkg/version/` | Solidity version and pragma detection. See [package map](pkg/version/AI.md). |
| `cmd/solast/` | CLI for parsing, validation, version detection. See [package map](cmd/solast/AI.md). |
| `grammar/` | Reference ANTLR grammar, not runtime. See [package map](grammar/AI.md). |
| `scripts/` | Reference ANTLR generation script. See [package map](scripts/AI.md). |

The pipeline is source text, lexer tokens, builder AST, public parser API, then CLI or external consumers.

## Run and verify

- Build: `go build -o solast ./cmd/solast`.
- Verify: `go test -count=1 ./...`.
- Additional gates: `go test -race -count=1 ./...`, `go test -shuffle=on -count=3 ./...`, `go vet ./...`.

## Invariants

- The parser is hand-written. Editing `grammar/*.g4` or running `make generate` does not change runtime behavior. New syntax requires lexer, builder and AST edits by hand.
- Tolerant mode is the default for tooling. `expect()` does not advance on mismatch; recovery uses `synchronize()`. Mishandled tokens can silently drop the rest of a contract. Use `expectMemberName()` for declaration names and prefer `ParseWithErrors` to detect truncation.
- Contextual keywords `from`, `error`, `revert`, `global`, `transient`, `layout` and `at` can be identifiers. Handle them in the lexer and `isContextualKeyword`/`expectMemberName`.
- Local-variable declaration lookahead must accept the same contextual-keyword names as `parseVariableDeclaration`, including `UserInfo storage from = ...`.
- When `(` follows an elementary type, local-declaration lookahead must choose the expression path. Statement-leading conversions such as `address(x).call(b)` and `address(x).delegatecall(b)` must not be dropped.
- Inside assembly, every non-Yul keyword is a Yul identifier via `isYulIdentifier`. Preserve `address()`, `return(p, n)` and `revert(p, n)`. Other syntax repairs cover Yul `->`, dotted using entries, error parameter names, for-init, qualified array locals and tuple backtracking; see `internal/builder/AI.md`.
- The number-unit list accepts the pre-0.7 `szabo` and `finney` units.
- Named arguments and call-option names use `expectMemberName()`. Forms such as `receiveWithAuthorization({from: ...})` must parse without recovery.
- `pkg/parser` and the JSON node shape are public contracts consumed by w3goaudit. Changes must be additive.
- Module version is the `VERSION` file plus a matching `vX.Y.Z` git tag. This is distinct from Solidity versions in `pkg/version`.
- To update grammar or add Solidity syntax, use the `solast-go-update` skill. Its availability needs owner confirmation; see NOW.md.

## Read when

Open these only when the task needs them. Search old records with `rg -l <topic> <folder>`; never load a folder whole.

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
