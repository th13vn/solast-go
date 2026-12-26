## Change checklist (new statement / type / definition)

1. Add the AST node + `NodeType` in [ast](../../../pkg/ast/nodes.go) and a `setLocation` case (helpers.go).
2. Add the parse function in the matching file; wire it into the right dispatch (`parseSourceUnitElement` / `parseContractBodyElement` / `parseStatement` statements.go:28 / `parseTypeName` types.go:10).
3. Use `expectMemberName()` for any declaration name that could be a contextual keyword.
4. Add a `Walk`/`WalkSimple` case + `SimpleVisitor` callback in [ast](../../../pkg/ast/nodes.go).
5. Add tests in [parser](../../../pkg/parser/parser.go).
