# Development Workflow - go-pear

## Core Principles & Protocols
- **Pure Go & Zero CGO:** Every module and test must compile and execute cleanly with `CGO_ENABLED=0`.
- **Zero Third-Party CLI Frameworks:** Handcrafted sub-command routing using `flag.FlagSet` and `os.Args`.
- **TDD & Test Vectors:** Test-driven development utilizing Go standard `testing` package with official Holepunch protocol test vectors where applicable.
- **Auditable Phase Checkpoints:** Conductor phase checkpoints committed with git notes verification reports.

## Development Commands

### Setup
```bash
go mod tidy
go mod verify
```

### Daily Development
```bash
# Run CLI in dev
go run ./cmd/pear --help

# Run all unit tests
go test -v ./...

# Run tests with race detector (where supported)
go test -race ./...

# Format and vet code
go fmt ./...
go vet ./...
```

### Quality & Pre-Commit Checks
```bash
# Verify static linking (pure Go)
CGO_ENABLED=0 go build -o bin/pear ./cmd/pear

# Full test suite with coverage
go test -coverprofile=coverage.out ./...

# Static analysis
staticcheck ./...
```

## Quality Gates
- [ ] Code compiles with `CGO_ENABLED=0`
- [ ] All tests pass (`go test ./...`)
- [ ] Code formatted with `gofmt`
- [ ] GoDoc comments present on all exported types, functions, and interfaces
- [ ] No third-party CLI dependencies introduced
- [ ] Clean context cancellation and error handling

## Commit Guidelines
- Commit message format: `<type>(<scope>): <description>` (e.g., `feat(flattree): implement iterator indexing`, `test(compactenc): add uint test vectors`)
