## Declarations vs expressions at statement start (statements.go)

- `looksLikeVariableDeclaration` skips the `.member` type path BEFORE array
  dimensions, matching the grammar (`Storage.Assimilator[] memory x`). The old
  order met `[` where it expected a location or name and sent the declaration
  down the expression path, which died on `memory`.
- The for-loop init clause uses the same dispatch as a statement
  (`looksLikeVariableDeclaration`, then tuple, then expression). It used
  `isTypeName()`, which is true for ANY identifier, so `for (y >>= 1; ...)`
  failed on `>>=` and `for (i = 0; ...)` was recorded as a nameless
  declaration of type `i` (now an assignment `ExpressionStatement`).
- `parseTupleVariableDeclarationOrExpression` backtracks to BEFORE the `(`
  when the tuple is not a declaration, and drops the errors recorded while
  speculating. Restoring to after the `(` made
  `(items[i].ok, items[i].data) = g();` fail on the first comma.
- Known gap, deliberately untouched: a tuple assignment whose components all
  parse as type names, e.g. `(a, b) = g();` or `(s.x, t) = g();`, is still
  returned as a `VariableDeclarationStatement` with nameless variables whose
  `typeName` is the assignment target. Changing that alters the AST of every
  such assignment for consumers and needs a coordinated w3goaudit change.

## Definitions (types.go)

- `using { ... } for T` list entries are identifier paths
  (`parseUsingFunctionPath`), kept as dotted text in `Functions`
  (`Casting.intoSD59x18`, prb-math `ValueType.sol`). Reading one `IDENTIFIER`
  died on the `.` and dropped every later using directive in the file.
- Custom-error parameter names accept contextual keywords like event and
  function parameters do (`error DeploymentFailed(bytes error);`, Axelar).
