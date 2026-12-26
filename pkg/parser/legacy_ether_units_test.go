package parser

import "testing"

// Legacy ether units must parse without dropping the following declaration.
func TestLegacyEtherUnits(t *testing.T) {
	for _, unit := range []string{"szabo", "finney"} {
		t.Run(unit, func(t *testing.T) {
			src := `pragma solidity ^0.6.4;
contract C {
    function f(uint256 amount) public pure returns (bool) {
        return amount >= 100 * 1 ` + unit + `;
    }
    function afterF() public pure returns (uint256) { return 7; }
}`
			root := decodeAST(t, src)
			if !hasNode(root, "NumberLiteral", "subdenomination", unit) {
				t.Fatalf("no NumberLiteral with subdenomination %q in the AST", unit)
			}
			requireAfterFunction(t, root)
		})
	}
}
