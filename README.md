# golang-borntodev

Go learning exercises following the BorntoDev Go course. Each folder is a standalone topic with a runnable `main`.

## Requirements

- Go 1.26+

## Layout

| Folder | Topic |
|--------|-------|
| [main.go](main.go) | Variables, types, type conversion |
| [array/](array/) | Arrays |
| [slice/](slice/) | Slices |
| [maps/](maps/) | Maps |
| [struct/](struct/) | Structs |
| [pointer/](pointer/) | Pointers |
| [function/](function/) | Functions |
| [interface/](interface/) | Interfaces |
| [condition/](condition/) | if / else |
| [switchcase/](switchcase/) | switch / case |
| [loop/](loop/) | for loops |
| [defer/](defer/) | defer |
| [channel/](channel/) | Goroutines & channels |
| [calculator/](calculator/) | Mini project: CLI calculator |
| [workshop/](workshop/) | Practice workshops |

## Run

Each folder holds its own `package main`. Run a single file or folder directly:

```bash
go run main.go
go run defer/defer.go
go run calculator/calculator.go
```

The `channel/` and `workshop/` folders contain multiple files in one package:

```bash
go run channel/*.go
go run workshop/1.go
```

## Notes

- Module: `github.com/macprof` (see [go.mod](go.mod)).
- Folders are independent — no shared imports between them.
</content>
