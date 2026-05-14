# Currency Parser

A Go-based tool for parsing and managing currency data.

## Project Structure

```
currency-parser/
├── cmd/
│   └── currency-parser/
│       └── main.go              # Application entry point
├── pkg/
│   └── parser/
│       ├── parser.go            # Core parser logic
│       └── parser_test.go       # Parser unit tests
├── config/                      # Configuration directory
├── go.mod                       # Go module definition
├── go.sum                       # Go module checksums
└── README.md                    # This file
```

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Build

```bash
go build -o currency-parser ./cmd/currency-parser
```

### Run

```bash
./currency-parser
```

### Test

```bash
go test ./...
```

## Development

### Install Dependencies

```bash
go mod tidy
```

### Run Tests with Coverage

```bash
go test -cover ./...
```

### Format Code

```bash
go fmt ./...
```

## Features

- Parse currency data from various sources
- Standard Go project layout
- Comprehensive error handling
- Unit tests included

## License

MIT
