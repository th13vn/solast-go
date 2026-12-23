package parser

import (
	"slices"
	"testing"

	"github.com/th13vn/solast-go/pkg/ast"
)

func TestTryCallOptionsAndSuccessBlock(t *testing.T) {
	for _, tt := range []struct {
		name, expression, optionsText, returns, success string
		options                                         []string
		optionValues                                    []string
	}{
		{"value and gas", "router[0].run{value: amount, gas: stipend}(amount)", "router[0].run{value: amount, gas: stipend}", " returns (uint result)", "saved = result;", []string{"value", "gas"}, []string{"amount", "stipend"}},
		{"creation", "new Child{value: amount}(amount)", "new Child{value: amount}", " returns (Child child)", "saved = amount;", []string{"value"}, []string{"amount"}},
		{"plain call", "router[0].run(amount)", "", "", "saved = amount;", nil, nil},
		{"empty success", "router[0].run(amount)", "", "", "", nil, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			input := "contract C { function run(uint amount, uint stipend) external { try " + tt.expression + tt.returns + " { " + tt.success + " } catch Error(string memory reason) { saved = 1; } catch { saved = 0; } } uint saved; function afterTry() external {} }"
			result, recovered, err := ParseWithErrors(input, &Options{Tolerant: true, Loc: true, Range: true})
			if err != nil || len(recovered) != 0 {
				t.Fatalf("parse failed: %v, recovered: %v", err, recovered)
			}
			var statement *ast.TryStatement
			var later bool
			VisitSimple(result, &SimpleVisitor{
				TryStatementFn:       func(n *ast.TryStatement) { statement = n },
				FunctionDefinitionFn: func(n *ast.FunctionDefinition) { later = later || n.Name == "afterTry" },
			})
			if statement == nil || !later {
				t.Fatal("parser lost try statement or later declaration")
			}
			call, ok := statement.Expression.(*ast.FunctionCall)
			if !ok || len(call.Arguments) != 1 {
				t.Fatalf("try expression = %#v, want a call with one argument", statement.Expression)
			}
			checkTryText(t, input, call, tt.expression)
			checkTryIdentifier(t, call.Arguments[0], "amount")
			callee := call.Expression
			if tt.options != nil {
				options, ok := callee.(*ast.FunctionCallOptions)
				if !ok || !slices.Equal(options.Names, tt.options) || len(options.Options) != len(tt.optionValues) {
					t.Fatalf("unexpected call options: %#v", callee)
				}
				checkTryText(t, input, options, tt.optionsText)
				for i, value := range tt.optionValues {
					checkTryIdentifier(t, options.Options[i], value)
				}
				callee = options.Expression
			}
			switch n := callee.(type) {
			case *ast.MemberAccess:
				if tt.name == "creation" || n.MemberName != "run" {
					t.Fatalf("unexpected member: %#v", n)
				}
				checkTryText(t, input, n, "router[0].run")
			case *ast.NewExpression:
				if tt.name != "creation" {
					t.Fatal("expected a member call")
				}
				if typ, ok := n.TypeName.(*ast.UserDefinedTypeName); !ok || typ.NamePath != "Child" {
					t.Fatalf("unexpected creation type: %#v", n.TypeName)
				}
			default:
				t.Fatalf("unexpected callee: %T", callee)
			}
			if tt.returns == "" && len(statement.ReturnParameters) != 0 || tt.returns != "" && len(statement.ReturnParameters) != 1 {
				t.Fatalf("unexpected return bindings: %#v", statement.ReturnParameters)
			}
			checkTryText(t, input, statement.Body, "{ "+tt.success+" }")
			if len(statement.CatchClauses) != 2 || statement.CatchClauses[0].Kind != "Error" || len(statement.CatchClauses[0].Parameters) != 1 {
				t.Fatalf("unexpected catch clauses: %#v", statement.CatchClauses)
			}
			checkTryText(t, input, statement.CatchClauses[0].Body, "{ saved = 1; }")
			checkTryText(t, input, statement.CatchClauses[1].Body, "{ saved = 0; }")
		})
	}
}

func checkTryIdentifier(t *testing.T, n ast.Node, want string) {
	t.Helper()
	if ident, ok := n.(*ast.Identifier); !ok || ident.Name != want {
		t.Fatalf("identifier = %#v, want %q", n, want)
	}
}

func checkTryText(t *testing.T, input string, n ast.Node, want string) {
	t.Helper()
	r := n.GetRange()
	if n.GetLocation() == nil || r == nil || r[0] < 0 || r[1] < r[0] || r[1] > len(input) {
		t.Fatalf("%T has no valid source span: %v", n, r)
	}
	if got := input[r[0]:r[1]]; got != want {
		t.Fatalf("%T source = %q, want %q", n, got, want)
	}
}

func TestTryMissingCatchIsNotClean(t *testing.T) {
	input := `contract C { function run() external { try this.run() {} } function afterTry() external {} }`
	result, recovered, err := ParseWithErrors(input, &Options{Tolerant: true})
	if err != nil || len(recovered) != 1 || recovered[0].Message != "expected 'catch' after try success block" {
		t.Fatalf("malformed try: err = %v, recovered = %v", err, recovered)
	}
	later := false
	VisitSimple(result, &SimpleVisitor{FunctionDefinitionFn: func(n *ast.FunctionDefinition) { later = later || n.Name == "afterTry" }})
	if !later {
		t.Fatal("reporting the missing catch consumed a later function")
	}
}
