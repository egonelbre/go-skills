# goda

A Go dependency analysis toolkit. Its package-expression language
turns dependency questions into one-liners — see the recipes below.

## When to use goda

- Find out why a dependency is pulled in, and through which packages.
- Map or prune a dependency graph; find test-only or platform-only
  dependencies.
- Break down binary size by symbol or package (`weight`); find
  packages whose removal saves the most (`cut`).

To compare the assembly of two binaries instead of symbol sizes, use
ixdiff.

## Commands

- `goda list <expr>` — list matching packages.
- `goda tree <expr>` — dependency tree.
- `goda graph <expr>` — dependency graph; `-type dot|mermaid|edges|graphml|tgf`
  (default dot: pipe to `dot -Tsvg -o graph.svg`), `-cluster -short`
  to group by folder, `-std` to include std packages.
- `goda cut <expr>` — packages whose removal would remove the most
  indirect dependencies, with size/line counts.
- `goda weight <binary>` — binary size by symbol, summed per package.
- `goda weight-diff <bin1> <bin2>` — compare symbol sizes across
  binaries.

## Expression language

Sets of packages combined with arithmetic:

- `X + Y` union, `X - Y` difference, `shared(X, Y)` intersection.
- `reach(X, Y)` — packages in X that reach a package in Y.
- `incoming(X, Y)` — packages in X that directly import a package in Y.
- `deadcode(X)` — packages in X that reach something disabling dead
  code elimination (e.g. `reflect.Value.MethodByName`).

Selectors, applied left to right (`X:+S` = `X + X:S`, `X:-S` = `X - X:S`):

- `X:all` — X plus all direct and indirect dependencies.
- `X:import` — direct imports; `X:import:all` — all dependencies,
  X excluded.
- `X:mod` — X and its dependencies within X's modules.
- `X:test` — test packages of X; `X:main` — main packages in X.
- `X:source` — packages in X not imported by anything else in X.

Build configuration wrappers: `test=1(X)`, `goos=linux(X)`,
`sometag=1(X)`.

## Recipes

```sh
# why does my binary depend on this package?
goda list 'reach(./...:all, github.com/some/dep)'

# which of my packages import it directly?
goda list 'incoming(./...:all, github.com/some/dep)'

# packages imported only by tests
goda list './...:+test:all - ./...:all'

# packages imported on windows but not linux
goda list 'goos=windows(./...:all) - goos=linux(./...:all)'

# graph of the module, rendered
goda graph './...:mod' | dot -Tsvg -o graph.svg

# what would cutting a package save?
goda cut './...:all'

# what makes the binary big?
go build -o ./bin ./cmd/app && goda weight ./bin

# what blocks dead code elimination?
goda list 'deadcode(./...:all)'
```

Quote expressions in the shell — `:`, `(`, and `-` are shell-hostile.
`goda help expr` and `goda help format` print the full references.
