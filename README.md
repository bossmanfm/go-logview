# go-logview

Log file viewer in Go.

## Install

```bash
go install github.com/bossmanfm/go-logview@latest
```

## Usage

```bash
# View last 50 lines
go-logview app.log

# View last 100 lines
go-logview -n 100 app.log

# Follow log (tail -f)
go-logview -f app.log

# Filter pattern
go-logview -g "ERROR" app.log
```

## License

MIT
