# AGENTS.md

Guidelines for AI agents working in this repository.

## Beads

This project uses [Beads](https://beads.dev/) for context management.

### When to Use Beads

- Always check `.beads/` directory for context and patterns
- Use `bd` commands for context initialization and management
- Reference existing bead configurations when available
- See **BEADS.md** for the comprehensive task breakdown

### Conventions

- Keep AGENTS.md updated as new patterns or commands emerge
- Document recurring agent commands here for consistency

### Key Commands

```bash
# Run tests for a specific package
go test ./pkg/audio/...
go test ./pkg/analysis/...
go test ./pkg/ui/...

# Run all tests with coverage
go test -cover ./...

# Format code
gofmt -w ./pkg ./cmd

# Build the CLI
go build -o aftui ./cmd/aftui

# Run aftui (must have Blackhole installed)
./aftui
```

### Code Review Checklist

- [ ] Matches BEAD acceptance criteria (see BEADS.md)
- [ ] Tests pass: `go test ./...`
- [ ] Code formatted: `gofmt -w`
- [ ] Godoc coverage for exported items
- [ ] No compiler warnings
- [ ] Performance within spec (if PERF critical)
