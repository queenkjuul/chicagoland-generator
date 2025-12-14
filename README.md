# Chicagoland Generator

Generates a random but plausible Chicagoland suburb name via REST API. Values are returned as JSON (aka, with double quotes). Written in Go.

[Try it out here! Every refresh will generate a new name.](https://api.queenkjuul.xyz/chicagoland)

Or you can run

`curl http://api.queenkjuul.xyz/chicagoland`

## Installation

Download a binary from the Github Releases, or:

`go install github.com/queenkjuul/chicagoland-generator`

You will need `$GOPATH/bin` in your `$PATH` for that to work.

You could also clone the repo and run `go build` (needs Go 1.25.5+)

## Usage

Server listens on `:8080` by default. You can specify a different address with the `-address` flag:

`chicagoland-generator -address=$HOST:$PORT`

It is advised to use a reverse proxy for HTTPS connections.

### TLS (not recommended)

TLS operation is available via the `-tls=true` flag. By default, the program looks for `cert.pem` and `key.pem` in its own directory. You can specify paths with `-cert=/path/to/cert.pem` and `-key=/path/to/key.pem`. This is largely untested. See the [Go `ListenAndServeTLS` documentation](https://pkg.go.dev/net/http#ListenAndServeTLS) for details.
