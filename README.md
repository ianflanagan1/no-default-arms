# go-analyzer-no-default-arms

A Go analyzer that reports a `default` arm in a switch over one of the module's closed families, so that adding a value or a variant is reported at every switch that must handle it.

## What it reports

A closed family is:

- an **enum**: a defined type with a basic underlying type whose package declares constants of it, such as `type Colour int` with `Red`, `Green` and `Blue`;
- a **sealed interface**: one with an unexported method, such as `isShape()`, so that only its own package can implement it.

It reports the `default` arm of a `switch` on one of the module's enums, and of a type switch on one of its sealed interfaces. [exhaustive](https://github.com/nishanths/exhaustive) and [gochecksumtype](https://github.com/alecthomas/go-check-sumtype), with `default-signifies-exhaustive: false`, report a switch that leaves out a case even when it has a `default`; this analyzer reports the `default` itself, which would otherwise take a value or variant added later without a word. List the cases that share a branch in one `case`.

These pass:

- a switch on another module's enum or sealed interface, the standard library's among them, whose set of cases is open to the code that switches on it;
- a switch on a defined type with no constants, which isn't an enum, or on an open interface;
- a switch with no tag, `switch { … }`.

A family is the module's own when its package's path is the module path, or starts with it and a slash.

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-default-arms/cmd/go-analyzer-no-default-arms
go tool go-analyzer-no-default-arms ./...
```

- **The pattern `./...`** reads the module's own packages.
- **Test files** are read too. Add `-test=false` to leave them out.

It exits with status 3 when it reports anything.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.
