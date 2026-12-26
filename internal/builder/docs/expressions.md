## Call options in try statements

`parseCallMemberIndexWithTryBlock` keeps the call range, receiver and arguments
while leaving the success block for `parseTryStatement`. The AST for a call
with options has a `FunctionCall` whose callee is a `FunctionCallOptions`.
Nested catches belong to the corresponding try, not to a surrounding block.

## Binary-operation locations (expressions.go)

Every level of the precedence ladder captures `startTok := b.peek()` before parsing
its left operand and calls `setLocation(node, startTok, b.previous())` on the
`BinaryOperation` it builds, so the span covers the whole expression.

Without these spans a consumer can only fall back to the enclosing function.
Capture the left operand's starting token before parsing each binary level.

## Number subdenominations (expressions.go)

`checkNumberUnit` lists every unit the parser accepts after a number literal:
`wei`, `gwei`, `szabo`, `finney`, `ether`, `seconds` through `weeks`, and
`years`. `szabo`/`finney` (removed in 0.7) and `years` (removed in 0.5) stay
because verified contracts with older pragmas still use them; a missing unit
is an unexpected identifier that desynchronizes the rest of the file
(`TestLegacyEtherUnits`).

## Expression precedence in the hand-written parser

From lowest to highest: assignment, conditional, logical OR and AND, equality,
relational, bitwise OR, XOR and AND, shift, additive, multiplicative, power,
unary, postfix, then calls, indexing and member access. Exponentiation is
right-associative. Add primary forms to `parsePrimary`.
