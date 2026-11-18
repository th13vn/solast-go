package parser

import (
	"fmt"
	"testing"

	"github.com/th13vn/solast-go/pkg/ast"
)

func TestNamedArgumentsAcceptContextualKeywords(t *testing.T) {
	for _, name := range []string{"from", "error", "revert", "global", "transient", "layout", "at"} {
		t.Run(name, func(t *testing.T) {
			src := fmt.Sprintf(`pragma solidity ^0.8.20;
contract A {
	function g(address) internal pure {}
	function f() external {
		g({%s: msg.sender});
	}
	function after() external pure returns (uint256) { return 1; }
}`, name)
			unit, errs, err := ParseWithErrors(src, &Options{Tolerant: true})
			if err != nil {
				t.Fatalf("ParseWithErrors: %v", err)
			}
			if len(errs) != 0 {
				t.Fatalf("expected a clean parse, got %d recovered errors: %v", len(errs), errs)
			}
			contract := findContract(unit, "A")
			if contract == nil || len(contract.SubNodes) != 3 {
				t.Fatalf("named argument %q shredded the contract: %#v", name, contract)
			}
			fn := contract.SubNodes[1].(*ast.FunctionDefinition)
			stmt := fn.Body.Statements[0].(*ast.ExpressionStatement)
			call, ok := stmt.Expression.(*ast.FunctionCall)
			if !ok {
				t.Fatalf("statement expression has type %T, want *ast.FunctionCall", stmt.Expression)
			}
			if len(call.Names) != 1 || call.Names[0] != name || len(call.Arguments) != 1 {
				t.Fatalf("call names = %v, arguments = %d; want [%s] and one argument", call.Names, len(call.Arguments), name)
			}
		})
	}
}

func TestFunctionCallOptionsAcceptContextualKeywords(t *testing.T) {
	src := `pragma solidity ^0.8.20;
contract A {
	function f(address target) external {
		target.call{from: 1}("");
	}
	function after() external pure returns (uint256) { return 1; }
}`
	unit, errs, err := ParseWithErrors(src, &Options{Tolerant: true})
	if err != nil {
		t.Fatalf("ParseWithErrors: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("expected a clean parse, got %d recovered errors: %v", len(errs), errs)
	}
	contract := findContract(unit, "A")
	if contract == nil || len(contract.SubNodes) != 2 {
		t.Fatalf("call option shredded the contract: %#v", contract)
	}
	fn := contract.SubNodes[0].(*ast.FunctionDefinition)
	stmt := fn.Body.Statements[0].(*ast.ExpressionStatement)
	call := stmt.Expression.(*ast.FunctionCall)
	options, ok := call.Expression.(*ast.FunctionCallOptions)
	if !ok {
		t.Fatalf("callee has type %T, want *ast.FunctionCallOptions", call.Expression)
	}
	if len(options.Names) != 1 || options.Names[0] != "from" || len(options.Options) != 1 {
		t.Fatalf("option names = %v, values = %d; want [from] and one value", options.Names, len(options.Options))
	}
}

func TestFunctionCallOptionsAcceptMultipleNames(t *testing.T) {
	src := `pragma solidity ^0.8.20;
contract A {
	function f(address target) external {
		target.call{from: 1, value: 2}(" ");
	}
}`
	unit, errs, err := ParseWithErrors(src, &Options{Tolerant: true})
	if err != nil {
		t.Fatalf("ParseWithErrors: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("expected a clean parse, got %d recovered errors: %v", len(errs), errs)
	}
	contract := findContract(unit, "A")
	fn := contract.SubNodes[0].(*ast.FunctionDefinition)
	stmt := fn.Body.Statements[0].(*ast.ExpressionStatement)
	call := stmt.Expression.(*ast.FunctionCall)
	options := call.Expression.(*ast.FunctionCallOptions)
	if got, want := options.Names, []string{"from", "value"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("option names = %v, want %v", got, want)
	}
	if len(options.Options) != 2 {
		t.Fatalf("option values = %d, want 2", len(options.Options))
	}
}
