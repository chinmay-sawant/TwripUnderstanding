# Twirp + Protobuf Example

This project demonstrates how to generate Go code and Twirp stubs from a protobuf definition.

## Prerequisites
- Go (https://golang.org/dl/)
- Protocol Buffers compiler (`protoc`)
- Go plugins for protoc:
  - `protoc-gen-go`
  - `protoc-gen-twirp`

## Installation

1. **Install protoc-gen-go and protoc-gen-twirp:**

```
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install github.com/twitchtv/twirp/protoc-gen-twirp@latest
```

Make sure your Go bin directory (usually `%USERPROFILE%\go\bin` on Windows) is in your `PATH`.

2. **Generate Go and Twirp code:**

From the project root, run:

```
protoc --go_out=. --twirp_out=. helloworld.proto
```

This will generate `.pb.go` and `.twirp.go` files in the appropriate Go package directory.

## File Structure

- `helloworld.proto` — Protobuf service definition
- `example.com/my/package/helloworld/helloworld.pb.go` — Generated Go types
- `example.com/my/package/helloworld/helloworld.twirp.go` — Generated Twirp service code

## References
- [Twirp Documentation](https://twitchtv.github.io/twirp/docs/install.html)
- [Protocol Buffers Go Guide](https://developers.google.com/protocol-buffers/docs/gotutorial)
