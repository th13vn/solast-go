## Token navigation & recovery (helpers.go) — READ BEFORE EDITING

- `peek` (12) / `previous` (19) / `advance` (26) / `check(t)` (33) / `nextTokenIs(t)` (44, one token of lookahead, consumes nothing) / `isAtEnd` (51).
- `expect(t)` (55): on match advance+return; on mismatch `addError`. **TOLERANT MODE: does NOT advance on mismatch** (lets `synchronize` recover). Non-tolerant: advances to avoid infinite loops. *This is the trap behind the historical `from`-field desync bug.*
- A missing catch uses `recordError` without synchronizing. The next token may belong to the enclosing block.
- `synchronize`: skips to the next `;` or top-level keyword after an error.
- `isContextualKeyword()` (132): `FROM|ERROR|REVERT|GLOBAL|TRANSIENT|LAYOUT|AT` — keywords usable as identifiers.
- `expectMemberName()` (147): identifier **or** contextual keyword; **use this for every declaration NAME** (struct members types.go:353, enum values types.go:388) instead of bare `expect(IDENTIFIER)`, or a member named `from` desyncs the parser and silently drops the rest of the contract.
- `parseFunctionCall` and `parseFunctionCallOptions` use `expectMemberName()` for names inside `{name: value}` groups. Bare `expect(IDENTIFIER)` rejects contextual keywords such as `from` and can desynchronize the rest of a contract in tolerant mode.
- `isYulIdentifier()` / `expectYulIdentifier()`: inside assembly, any keyword
  token that is not a Yul keyword (`let if for switch case default function
  break continue true false hex`) is an ordinary Yul identifier. Use these, not
  `check(IDENTIFIER)`, for every Yul name, operand, call head and path member.
- `looksLikeVariableDeclaration()` in `statements.go` must accept contextual
  keywords both in dotted type paths and as the local declaration name. Since
  v0.1.11 this matches `parseVariableDeclaration`, so `UserInfo storage from =
  ...` cannot fall through to expression parsing and shred later functions in
  tolerant mode. Since v0.1.12 a leading elementary type followed by `(` is a
  conversion, never a declaration (`nextTokenIs(LPAREN)`), so
  `address(x).call(b);` stays an expression statement instead of being dropped.
- `setLocation(node, start, end)` (161): fills `Loc`/`Range` when enabled; has a per-node-type switch — **add a case for every new AST node** or it won't get source positions.
