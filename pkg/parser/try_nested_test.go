package parser

import (
	"slices"
	"testing"

	"github.com/th13vn/solast-go/pkg/ast"
)

// Validated with solc 0.8.38. The conditional in a call option is not the
// success block, and the two try statements must retain independent catches.
func TestNestedTryWithNamedArgs(t *testing.T) {
	const source = `pragma solidity ^0.8.20;
contract Child { constructor(uint) payable {} function get() external pure returns (uint) { return 1; } }
interface Peer { function get(uint amount) external payable returns (Child); }
contract Example {
    function check(Peer p, Peer q, bool useP, uint amount) external payable returns (uint) {
        try (useP ? p : q).get{value: useP ? msg.value : 0, gas: gasleft()}({amount: amount}) returns (Child child) {
            try child.get() returns (uint result) { return result; }
            catch Panic(uint code) { return code; }
            catch Error(string memory reason) { return bytes(reason).length; }
            catch (bytes memory payload) { return payload.length; }
        } catch { return 0; }
    }
    function create(uint amount) external payable {
        try new Child{value: msg.value, salt: bytes32(amount)}(amount) returns (Child) {} catch {}
    }
}`
	result, recovered, err := ParseWithErrors(source, &Options{Tolerant: true, Loc: true, Range: true})
	if err != nil || len(recovered) != 0 {
		t.Fatalf("parse failed: %v / %v", err, recovered)
	}
	var stmts []*ast.TryStatement
	var bindings []string
	VisitSimple(result, &SimpleVisitor{
		TryStatementFn: func(n *ast.TryStatement) { stmts = append(stmts, n) },
		VariableDeclarationFn: func(n *ast.VariableDeclaration) {
			if n.Name == "child" || n.Name == "result" {
				bindings = append(bindings, n.Name)
			}
		},
	})
	if !slices.Equal(bindings, []string{"child", "result"}) {
		t.Fatalf("simple visitor lost try return bindings: %v", bindings)
	}
	v := &tryBindingVisitor{}
	Visit(result, v)
	if !slices.Equal(v.bindings, bindings) {
		t.Fatalf("visitor got bindings %v, want %v", v.bindings, bindings)
	}
	if len(stmts) != 3 {
		t.Fatalf("got %d try statements, want 3", len(stmts))
	}
	outer := stmts[0].Expression.(*ast.FunctionCall)
	options := outer.Expression.(*ast.FunctionCallOptions)
	if !slices.Equal(outer.Names, []string{"amount"}) || !slices.Equal(options.Names, []string{"value", "gas"}) {
		t.Fatalf("lost named args/options: %v / %v", outer.Names, options.Names)
	}
	if len(stmts[0].ReturnParameters) != 1 || stmts[0].ReturnParameters[0].Name != "child" || len(stmts[0].CatchClauses) != 1 {
		t.Fatalf("lost outer return binding or catch: %#v", stmts[0])
	}
	var catchKinds, catchParams []string
	for _, clause := range stmts[1].CatchClauses {
		catchKinds = append(catchKinds, clause.Kind)
		if len(clause.Parameters) == 1 {
			catchParams = append(catchParams, clause.Parameters[0].Name)
		}
	}
	if !slices.Equal(catchKinds, []string{"Panic", "Error", ""}) || !slices.Equal(catchParams, []string{"code", "reason", "payload"}) {
		t.Fatalf("lost nested catch kinds/parameters: %v / %v", catchKinds, catchParams)
	}
	creation := stmts[2].Expression.(*ast.FunctionCall)
	checkTryText(t, source, creation, "new Child{value: msg.value, salt: bytes32(amount)}(amount)")
}

type tryBindingVisitor struct {
	BaseVisitor
	bindings []string
}

func (v *tryBindingVisitor) VisitVariableDeclaration(n *ast.VariableDeclaration) bool {
	if n.Name == "child" || n.Name == "result" {
		v.bindings = append(v.bindings, n.Name)
	}
	return true
}
