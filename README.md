# go

A starter project for learning and experimenting with Go.

## Running

```bash
go run .                  # Salom, dunyo!
go run . Shakhzod         # Salom, Shakhzod!
go test ./...             # run all the tests
```

The program prints its greeting in Uzbek ("Salom" means "Hello").

## Examples

Each folder in `examples/` is a small program of its own:

```bash
go run ./examples/ipnetworks 192.168.1.0/29   # usable IP addresses of a network
go run ./examples/domaintoip google.com       # IP addresses of a domain
go run ./examples/iptodomain 8.8.8.8          # domain names of an IP address
go run ./examples/tcpecho Salom               # TCP server that sends the text back
go run ./examples/stringmethods               # common functions for strings
```

## Requirements

Go 1.26.5 or newer must be installed: https://go.dev/doc/install

## Documentation

- Go learning resources in Uzbek: [docs/go-uzbek-resources.md](docs/go-uzbek-resources.md)
- File naming rules and best practices: [docs/file-naming.md](docs/file-naming.md)
- What Go is: [docs/about-go.md](docs/about-go.md)
