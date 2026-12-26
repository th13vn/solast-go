# Solast-go

A Solidity Abstract Syntax Tree (AST) parser written in Go. Parse Solidity smart contracts into structured AST for analysis, transformation, and tooling.

*This project was developed with assistance from [Cursor](https://cursor.com), an AI-powered code editor.*

## Features

- **CLI Tool** - Parse Solidity files from command line with JSON output
- **Go Package** - Import and use in your Go projects
- **Version coverage** - Parses constructs from Solidity 0.4.x through 0.8.x, with [documented limitations](docs/architecture.md)
- **Location Tracking** - Optional line and column information and half-open byte ranges for supported nodes
- **Tolerant Mode** - Continue parsing despite errors
- **Version Detection** - Detect Solidity version from pragma directives

## Parser and scanner compatibility

The published parser is **v0.1.16**. It is a hand-written parser, not a compiler.
It recognizes syntax across Solidity versions without checking type correctness,
version-specific legality or import availability. ANTLR files are reference material.

W3GoAudit v0.9.0 pins this parser. Core v0.8.0 predates the try/catch fix.
Installing the standalone CLI does not update a scanner that
already embeds another parser. Rebuild the scanner and regenerate its source
database to pick up the change. Updating detector rules is independent.

## Installation

### CLI Tool

```bash
go install github.com/th13vn/solast-go/cmd/solast@latest
```

### Go Package

```bash
go get github.com/th13vn/solast-go
```

## CLI Usage

```bash
# Parse a Solidity file and output JSON AST
solast parse contract.sol

# Parse with location information
solast parse contract.sol --loc --range

# Parse from stdin
cat contract.sol | solast parse -

# Validate syntax only (no AST output)
solast validate contract.sol

# Detect Solidity version
solast version-detect contract.sol

# Output to file
solast parse contract.sol -o output.json

# Tolerant mode (continue parsing despite errors)
solast parse contract.sol --tolerant
```

## Package Usage

```go
package main

import (
    "fmt"
    "github.com/th13vn/solast-go/pkg/parser"
    "github.com/th13vn/solast-go/pkg/ast"
)

func main() {
    input := `
        pragma solidity ^0.8.0;
        
        contract MyContract {
            uint256 public value;
            
            function setValue(uint256 _value) public {
                value = _value;
            }
        }
    `

    // Parse with options
    result, err := parser.Parse(input, &parser.Options{
        Tolerant: false,
        Loc:      true,
        Range:    true,
    })
    if err != nil {
        panic(err)
    }

    fmt.Printf("Parsed %d children\n", len(result.Children))

    // Visit AST nodes
    visitor := &ast.SimpleVisitor{
        ContractDefinitionFn: func(node *ast.ContractDefinition) {
            fmt.Printf("Found contract: %s\n", node.Name)
        },
        FunctionDefinitionFn: func(node *ast.FunctionDefinition) {
            fmt.Printf("Found function: %s\n", node.Name)
        },
    }
    parser.VisitSimple(result, visitor)
}
```

## API Overview

### Parser Package

```go
// Parse Solidity source code
func Parse(input string, opts *Options) (*ast.SourceUnit, error)

// Keep track of recovered syntax errors in tolerant mode
func ParseWithErrors(input string, opts *Options) (*ast.SourceUnit, []*Error, error)

// Parse and return JSON
func ParseToJSON(input string, opts *Options) ([]byte, error)

// Options for parsing
type Options struct {
    Tolerant bool  // Continue parsing despite errors
    Loc      bool  // Include line/column location
    Range    bool  // Include half-open byte offsets
}
```

### Version Package

```go
// Parse a version string "0.8.1"
func Parse(s string) (Version, error)

// Parse version with constraint "^0.8.1", ">=0.6.0"
func ParseConstraint(s string) (constraint string, v Version, err error)

// Create a version
func New(major, minor, patch int) Version

// Detect version from source code
func Detect(source string) (*DetectedVersion, error)

// Compare versions
v1.Compare(v2)        // -1, 0, or 1
v1.LessThan(v2)       // bool
v1.GreaterThan(v2)    // bool
v1.Equal(v2)          // bool
```

### AST Node Types

- **SourceUnit** - Root node
- **PragmaDirective** - `pragma solidity ^0.8.0;`
- **ImportDirective** - `import "./Other.sol";`
- **ContractDefinition** - Contract, interface, or library
- **FunctionDefinition** - Function declarations
- **VariableDeclaration** - Variable declarations
- **StructDefinition** - Struct definitions
- **EnumDefinition** - Enum definitions
- **EventDefinition** - Event definitions
- **ErrorDefinition** - Custom error definitions
- **ModifierDefinition** - Modifier definitions
- **Statement types** - Block, If, While, For, Return, etc.
- **Expression types** - BinaryOperation, FunctionCall, MemberAccess, etc.

## Supported Solidity Features

| Version | Features                                                                              |
| ------- | ------------------------------------------------------------------------------------- |
| 0.4.x   | Basic syntax, structs, enums, events, modifiers                                       |
| 0.5.x   | `constructor`, `emit`, `address payable`, `calldata`                                  |
| 0.6.x   | `abstract`, `virtual`/`override`, `try`/`catch`, `receive`/`fallback`                 |
| 0.7.x   | Free functions, file-level `using`, `gwei`, `immutable`                               |
| 0.8.x   | `unchecked`, custom errors, user-defined types, named mappings, `transient`, `layout` |

### Parser compatibility note

Version 0.1.11 accepts Solidity contextual keywords as local declaration
names. Production shapes such as `UserInfo storage from = ...` now remain on
the declaration path instead of desynchronizing tolerant parsing and hiding
later functions from downstream analyzers.

Version 0.1.12 parses a statement that starts with an elementary type
conversion, such as `address(target).call(data)`,
`address(target).delegatecall(data)` or `address(target).staticcall(data)`.
Earlier versions sent these to the declaration path, recovered on the `(`, and
dropped the statement, so downstream analyzers saw the enclosing function
without that call. Upgrade if you build call graphs or detect low-level calls.

Version 0.1.13 improved Yul builtins, dotted `using` entries, custom-error
parameter names, loop initializers and qualified array types. Version 0.1.14
added the legacy ether units `szabo` and `finney`. Version 0.1.15 accepts
contextual identifiers in named arguments and call options.

Version 0.1.16 keeps the call and options separate from the success block in
`try target.run{value: amount, gas: limit}(amount) returns (uint result) { ... } catch { ... }`.
This applies to nested calls and contract creation as well. Both visitors walk
return bindings before the success block and skip absent interface bodies.
A missing `catch` produces a diagnostic. For tooling, use
[ParseWithErrors](docs/getting-started.md#tolerant-mode) to distinguish a
complete parse from tolerant recovery.

## Development

```bash
# Run tests
go test ./...

# Build CLI (with version info)
make build

# Build CLI (dev, quick)
go build -o solast ./cmd/solast

# Run CLI
./solast parse contract.sol

# Check version
./solast --version
```

### Release

```bash
# Build release binaries for all platforms
make release
# Creates dist/solast-{os}-{arch} binaries
```

See [docs/development.md](docs/development.md) for detailed development guide.

## References

- [solidity-parser/parser](https://github.com/solidity-parser/parser) - TypeScript Solidity parser (AST format reference)
- [Solidity Documentation](https://docs.soliditylang.org/) - Official Solidity documentation

## License

MIT License - see [LICENSE](LICENSE) file for details.
