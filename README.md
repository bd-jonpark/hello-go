# hello-go

A simple Go project with intentional defects for testing Coverity static analysis.

## Included Defects

| Defect Type | Description |
|-------------|-------------|
| SQLI | SQL injection vulnerability |
| COMMAND_INJECTION | Command injection via exec.Command |
| PATH_TRAVERSAL | Path traversal vulnerability |
| HARDCODED_CREDENTIALS | Hardcoded passwords |
| RESOURCE_LEAK | File handle not closed |
| NULL_RETURNS | Nil pointer dereference |
| DIVIDE_BY_ZERO | Division by zero |
| UNINIT | Uninitialized variable |

## Build

```bash
go build -o hello-go main.go
```

## Run

```bash
./hello-go
```

## Static Analysis

```bash
coverity scan --project-dir . --local ./output
```

## License

MIT
