## Inline assembly (statements.go)

`parseAssemblyStatement` (423) consumes, in order: the `assembly` keyword, an
optional **dialect** string (`assembly "evmasm" { … }` → `InlineAssembly.Language`),
an optional **flags** group (`assembly ("memory-safe") { … }` →
`InlineAssembly.Flags`, via `parseAssemblyFlags`), then the block.

Both optional parts are the same desync trap as `expectMemberName`: the flags
group is optional to *write*, not optional to *consume*. Leaving its `(` for
`parseAssemblyBlock` makes `expect(LBRACE)` fail, and in tolerant mode that does
not advance — the parser then shreds the remainder of the file.
`assembly ("memory-safe")` is standard from Solidity 0.8.13 and pervasive in
OpenZeppelin v5 / Solady, so this silently blanked whole library files for
downstream consumers. Any future optional pre-block syntax must be consumed here
too.

## Yul identifiers spelled like Solidity keywords (statements.go)

The lexer tokenizes assembly with the Solidity keyword table, so the EVM
builtins `address`, `return` and `revert` (and any Solidity-only keyword used
as a Yul name, such as `from` or `error`) arrive as keyword tokens. The Yul
parser used to accept only `IDENTIFIER`:

- `mstore(0x14, address())` read `address` as a literal, failed on the `(`, and
  desynchronized the rest of the file (solady `ERC20.sol`, euler `Dispatch.sol`).
- `revert(p, 0x44)` in statement position was skipped token by token until an
  identifier argument started a bogus statement (v4-core `CustomRevert.sol`).
- with literal-only arguments, `return(0, 0x20)` / `revert(0, 0)` vanished
  with NO recovered error: silent AST loss in every OpenZeppelin `Address.sol`.

`parseAssemblyStatement_`, `parseAssemblyExpression`,
`parseAssemblyExpressionOrAssignment`, `parseAssemblyLocalDefinition`,
`parseAssemblyFunctionDefinition` and `parseAssemblyPathSuffix` all go through
`isYulIdentifier` / `expectYulIdentifier`. The same rule covers the external
function pointer members `g.address` / `g.selector`.

Yul function return variables follow `->`, which the lexer emits as
`RIGHT_ARROW`; the parser used to test for `ARROW` (`=>`), so every
`function f(a) -> b { ... }` desynchronized the rest of the file.

Known gap, deliberately untouched: Yul `:=` still lexes as `COLON` + `ASSIGN`,
so `let x := e` and `x := e` come out as a bare definition/identifier followed
by a separate expression statement. w3goaudit works around this by rewriting
the colon to a space inside assembly before parsing
(`normalizeYulAssignmentsForParser`).

## Yul paths (statements.go)

Inside assembly, only dot-free identifiers can be **declared**, but a path may
**refer** to a declaration outside the block: calldata slice members
(`sig.offset`, `sig.length`) and storage-pointer members (`x.slot`, `x.offset`).
Grammar: `yulPath: (YulIdentifier|YulEVMBuiltin) (YulPeriod (YulIdentifier|YulEVMBuiltin))*`.

`parseAssemblyPathSuffix` consumes the `.member` segments after the head
identifier and returns the full dotted text in the single `Name` field (no new
node type, so the public AST shape stays compatible). It is called from **both**
`parseAssemblyExpression` (operand position) and
`parseAssemblyExpressionOrAssignment` (assignment targets). Leaving the `.`
unconsumed desynchronized the block; in assignment position it silently produced
a truncated name instead.
