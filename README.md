```bash
> what is this?

  local directory drift detector for terminal and curl workflows.
  compare two folders and report content, size, and presence drift.

> features?

  ✓ deterministic file compare with size + hash checks
  ✓ reports only-left, only-right, and changed files
  ✓ bounded row output for large trees
  ✓ plain-text http routes for scripts and automation
  ✓ no env vars, no database, no secrets

> commands?

  drift scan <left> <right> [limit]
  drift list <left> <right> [limit]
  drift serve <left> <right> [addr] [limit]

> http?

  /health
  /scan?limit=100
  /list?limit=100

> stack?

  go 1.25

> run?

  go run ./src scan ./left ./right 100
  go run ./src list ./left ./right 100
  go run ./src serve ./left ./right 127.0.0.1:4198 100

> test?

  go test ./...

> proof?

  go test ./...
  ?    github.com/keypad/drift/src        [no test files]
  ?    github.com/keypad/drift/src/drift  [no test files]
  ok   github.com/keypad/drift/test       0.235s

  go run ./src scan /tmp/drift-left /tmp/drift-right 10
  left /tmp/drift-left
  right /tmp/drift-right
  both 1
  onlyl 1
  onlyr 1
  diff 1
  skip 0

  curl -s http://127.0.0.1:4198/health
  ok
```
