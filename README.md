# Go Practice Projects

A collection of small, runnable Go projects that practice core Go fundamentals, CLI input, file I/O, structs, interfaces, generics, JSON, and concurrency.

This repository is a learning portfolio built around numbered exercises and mini-apps. Each folder focuses on a specific Go concept or a small command-line workflow.

## Projects

| Folder | Description |
| --- | --- |
| `01-first-go-app` | Hello World starter app. |
| `02-go-basics` | Investment calculator with formatted output. |
| `03-profit-calculator` | Revenue, expense, tax, and profit calculations. |
| `04-bank` | CLI banking app with file persistence and random contact data. |
| `05-pointers` | Pointer basics and value mutation. |
| `06-struct-custom-types` | Structs, methods, constructors, and an embedded admin user type. |
| `07-notes-app` | Notes and todos with interfaces, generics, validation, and JSON saving. |
| `08-arrays-slices-maps` | Slices, maps, ranges, and a custom map type. |
| `09-functions` | Variadic functions, recursion, anonymous functions, and function values. |
| `10-price-calculator` | Tax-included price calculator with file/command I/O abstraction, JSON output, and goroutines. |
| `11-concurrency` | Goroutines and channels. |

## Requirements

- Go `1.26.2` or compatible.

## Usage

Clone the repository, then move into the folder you want to run.

```bash
cd 02-go-basics
go run .
```

Most numbered folders are standalone Go modules and can be run with:

```bash
go run .
```

The first example does not have its own `go.mod`, so run it directly:

```bash
cd 01-first-go-app
go run app.go
```

To verify a module folder:

```bash
go test ./...
```

Run that command from inside any numbered folder that contains a `go.mod` file.

## Notes

Some examples are interactive CLI apps and expect input in the terminal. A few examples also write local output files, including:

- `balance.txt` for calculator or banking results.
- note and todo JSON files from the notes app.
- `result_*.json` files from the price calculator.

These files are part of the learning workflow and show how the examples handle file-based persistence and JSON output.

## What I Practiced

- Go syntax and package structure.
- Variables, constants, control flow, and formatted output.
- Functions, variadic functions, anonymous functions, recursion, and function values.
- Pointers and value mutation.
- Structs, methods, constructors, and custom types.
- Slices, maps, ranges, and custom collection types.
- Interfaces, generics, and validation.
- File I/O, JSON encoding, and basic persistence.
- Go modules and external packages.
- Goroutines and channels.
