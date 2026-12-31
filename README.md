# zerr

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-blue)](https://go.dev/)
[![Test Status](https://github.com/alex-cos/zerr/actions/workflows/test.yml/badge.svg)](https://github.com/alex-cos/zerr/actions/workflows/test.yml)
[![Codecov](https://codecov.io/gh/alex-cos/zerr/branch/main/graph/badge.svg)](https://codecov.io/gh/alex-cos/zerr)
[![Lint Status](https://github.com/alex-cos/zerr/actions/workflows/lint.yml/badge.svg)](https://github.com/alex-cos/zerr/actions/workflows/lint.yml)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/alex-cos/zerr)](https://goreportcard.com/report/github.com/alex-cos/zerr)

`zerr` is a lightweight Go package that provides an enhanced error structure with **severity levels**, **error codes**, and **error wrapping** support — fully compatible with the Go 1.13+ `errors` package.

## Features

- **Severity levels** — `Debug`, `Info`, `Notice`, `Warning`, `Error`, `Critical`, `Fatal`
- **Error codes** — attach a numeric code to any error for machine-readable handling
- **Error wrapping** — wrap existing errors with a new message, severity and code, keeping the cause reachable
- **Standard library compatible** — works with `errors.Is`, `errors.As`, and `fmt.Errorf`
- **Zero dependencies**

## Installation

```bash
go get github.com/alex-cos/zerr
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/alex-cos/zerr"
)

func main() {
    err := zerr.New("something went wrong")
    fmt.Println(err)
    // Output: Error - something went wrong
}
```

## Creating Errors

### Basic errors

```go
err := zerr.New("not found")
// Error - not found
```

### With severity

```go
warn := zerr.NewS(zerr.Warning, "disk space low")
crit := zerr.NewS(zerr.Critical, "database unreachable")
// Warning - disk space low
// Critical - database unreachable
```

### With error code

```go
err := zerr.NewC(404, "resource not found")
// Error[404] - resource not found
```

A code of `0` means "no code" and is not printed. Any other value is, including negative ones.

### With severity and code

```go
err := zerr.NewSC(zerr.Fatal, 500, "system shutdown")
// Fatal[500] - system shutdown
```

### Formatted errors

```go
err := zerr.Errorf("failed to open file '%s': %v", path, reason)
err := zerr.ErrorSf(zerr.Warning, "retry %d of %d", attempt, max)
err := zerr.ErrorCf(1001, "timeout after %ds", seconds)
err := zerr.ErrorSCf(zerr.Critical, 2001, "connection lost to %s", host)
```

The formatted constructors support `%w`, like `fmt.Errorf`:

```go
err := zerr.Errorf("read config: %w", io.EOF)
// Error - read config: EOF
errors.Is(err, io.EOF) // true
```

The text of the wrapped error is then part of `Message()`. With a single `%w`, `Unwrap()` returns the wrapped error.
With several, it returns the error built by `fmt.Errorf`, which `errors.Is` and `errors.As` can traverse.

## Wrapping Errors

Wrap an existing error while adding context, severity, and/or a code. Use the one that fits:

```go
if err := someFunction(); err != nil {
    return zerr.Wrap(err, "failed to process request")
    // return zerr.WrapS(zerr.Critical, err, "database connection lost")
    // return zerr.WrapC(5001, err, "upstream timeout")
    // return zerr.WrapSC(zerr.Fatal, 9001, err, "system unrecoverable")
}
```

Two things to keep in mind:

- **Wrapping `nil` gives `nil`.** `Wrap(nil, msg)` and its variants return `nil`, so use `New` or `Errorf` to create
  an error that has no cause.
- **Severity and code are not inherited.** The new error has the `Error` severity and no code unless you give them,
  even if the wrapped error is a `zerr` with its own.

## Inspecting Errors

### Using helper functions (recommended)

```go
err := zerr.WrapC(404, zerr.New("user not found"), "lookup failed")

zerr.IsSeverity(err, zerr.Error) // true
code, ok := zerr.GetCode(err)    // 404, true
msg := zerr.GetMessage(err)      // "lookup failed"
```

These three helpers only look at the first `zerr` error of the chain, not at the ones it wraps.

### Using errors.As

```go
var ze *zerr.ZError
if errors.As(err, &ze) {
    ze.Severity() // Error
    ze.Code()     // 404
    ze.Message()  // "lookup failed"
    ze.Unwrap()   // returns the wrapped error
}
```

## Standard Library Compatibility

`zerr` implements `Unwrap() error`, so it works seamlessly with Go's standard error handling:

```go
// errors.Is — check if a specific error is in the chain
if errors.Is(err, io.EOF) {
    // handle EOF
}

// errors.As — extract a specific error type from the chain
var ze *zerr.ZError
if errors.As(err, &ze) {
    fmt.Printf("Code: %d, Severity: %s\n", ze.Code(), ze.Severity())
}
```

## Severity Levels

| Level | Description |
| ------- | ------------- |
| `Debug` | Debugging information |
| `Info` | Informational messages |
| `Notice` | Normal but significant condition |
| `Warning` | Warning conditions |
| `Error` | Error conditions (default) |
| `Critical` | Critical conditions |
| `Fatal` | Fatal conditions |

## API Reference

### Constructors

| Function | Description |
| ---------- | ------------- |
| `New(msg)` | Create error with default severity |
| `NewS(severity, msg)` | Create error with severity |
| `NewC(code, msg)` | Create error with code |
| `NewSC(severity, code, msg)` | Create error with severity and code |
| `Errorf(format, v...)` | Formatted error with default severity |
| `ErrorSf(severity, format, v...)` | Formatted error with severity |
| `ErrorCf(code, format, v...)` | Formatted error with code |
| `ErrorSCf(severity, code, format, v...)` | Formatted error with severity and code |

### Wrappers

| Function | Description |
| ---------- | ------------- |
| `Wrap(err, msg)` | Wrap error with message |
| `WrapS(severity, err, msg)` | Wrap error with severity and message |
| `WrapC(code, err, msg)` | Wrap error with code and message |
| `WrapSC(severity, code, err, msg)` | Wrap error with severity, code and message |

### ZError Methods

| Method | Returns | Description |
| -------- | --------- | ------------- |
| `Error()` | `string` | Full formatted error string |
| `Severity()` | `Severity` | Error severity level |
| `Code()` | `int64` | Error code |
| `Message()` | `string` | Error message |
| `Unwrap()` | `error` | Wrapped underlying error |

### Helper Functions

| Function | Returns | Description |
| -------- | --------- | ------------- |
| `IsSeverity(err, sev)` | `bool` | Check the severity of the first zerr in the chain |
| `GetCode(err)` | `(int64, bool)` | Get the code of the first zerr in the chain, false if there is none |
| `GetMessage(err)` | `string` | Get the message of the first zerr in the chain, or fallback to `err.Error()` |
| `Chain(err)` | `[]error` | Get the error chain from outer to inner, stopping at joined errors |
