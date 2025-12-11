# step-agent-helper

A Go library for integrating with Smallstep's `step-agent` to access certificates and cryptographic keys managed by the agent.

## Overview

`step-agent-helper` provides a simple API to retrieve TLS certificates and signers from endpoints managed by [step-agent](https://github.com/smallstep/step-agent). It supports platform-specific key management systems including macOS CryptoTokenKit and Keychain, making it easy to build applications that leverage hardware-backed cryptography and managed certificates.

## Features

- **Endpoint Management**: List and access configured step-agent endpoints
- **Certificate Access**: Retrieve X.509 certificates and certificate chains
- **Crypto Signers**: Access private keys through the `crypto.Signer` interface
- **TLS Integration**: Get ready-to-use `tls.Certificate` objects for mTLS
- **Platform Support**: Works on macOS, Linux, and Windows with platform-specific KMS backends
- **Hardware Security**: Supports hardware-backed keys on supported platforms

## Installation

```bash
go get github.com/smallstep/step-agent-helper
```

## Requirements

- Go 1.24 or later
- [step-agent](https://github.com/smallstep/step-agent) installed and configured

## Usage

### Basic Example

```go
package main

import (
    "context"
    "fmt"

    stepagenthelper "github.com/smallstep/step-agent-helper"
)

func main() {
    ctx := context.Background()

    // Create a new agent helper
    agent, err := stepagenthelper.New(ctx)
    if err != nil {
        panic(err)
    }

    // Get a specific endpoint by name
    endpoint, err := agent.Endpoint(ctx, "SecureProxy")
    if err != nil {
        panic(err)
    }

    // Get the TLS certificate for mTLS
    tlsCert, err := endpoint.TLSCertificate()
    if err != nil {
        panic(err)
    }

    fmt.Printf("Certificate subject: %s\n", tlsCert.Leaf.Subject)
}
```

### Using with HTTP Client (mTLS)

```go
import (
    "crypto/tls"
    "net/http"
)

func createMTLSClient(endpoint *stepagenthelper.Endpoint) (*http.Client, error) {
    tlsCert, err := endpoint.TLSCertificate()
    if err != nil {
        return nil, err
    }

    tlsConfig := &tls.Config{
        Certificates: []tls.Certificate{tlsCert},
        MinVersion:   tls.VersionTLS12,
    }

    return &http.Client{
        Transport: &http.Transport{
            TLSClientConfig: tlsConfig,
        },
    }, nil
}
```

### Listing All Endpoints

```go
endpoints, err := agent.Endpoints(ctx)
if err != nil {
    panic(err)
}

for _, ep := range endpoints {
    fmt.Printf("Endpoint: %s (ID: %s)\n", ep.Name(), ep.ID())

    dnsNames, _ := ep.DNSNames()
    fmt.Printf("  DNS Names: %v\n", dnsNames)

    subject, _ := ep.Subject()
    fmt.Printf("  Subject: %s\n", subject)
}
```

### Working with Certificates and Keys

```go
// Get the certificate
cert, err := endpoint.Certificate()
if err != nil {
    panic(err)
}

// Get the full certificate chain
chain, err := endpoint.CertificateChain()
if err != nil {
    panic(err)
}

// Get a crypto.Signer for signing operations
signer, err := endpoint.Signer()
if err != nil {
    panic(err)
}

// Get the public key
publicKey, err := endpoint.PublicKey()
if err != nil {
    panic(err)
}

// Get DNS names from the certificate
dnsNames, err := endpoint.DNSNames()
if err != nil {
    panic(err)
}

// Get IP addresses from the certificate
ipAddresses, err := endpoint.IPAddresses()
if err != nil {
    panic(err)
}
```

## API Reference

### Agent

The main entry point for the library.

#### `New(ctx context.Context) (*Agent, error)`

Creates a new Agent instance. This initializes the connection to step-agent and the platform-specific KMS.

#### `(*Agent) Endpoints(ctx context.Context) ([]*Endpoint, error)`

Returns all endpoints configured in step-agent.

#### `(*Agent) Endpoint(ctx context.Context, name string) (*Endpoint, error)`

Returns a specific endpoint by name.

### Endpoint

Represents a step-agent endpoint with its associated certificate and key.

#### Methods

- `ID() string` - Returns the endpoint ID
- `Name() string` - Returns the endpoint name
- `Certificate() (*x509.Certificate, error)` - Returns the leaf certificate
- `CertificateChain() ([]*x509.Certificate, error)` - Returns the full certificate chain
- `TLSCertificate() (tls.Certificate, error)` - Returns a ready-to-use TLS certificate
- `Signer() (crypto.Signer, error)` - Returns a crypto.Signer for the private key
- `PublicKey() (crypto.PublicKey, error)` - Returns the public key
- `DNSNames() ([]string, error)` - Returns DNS names from the certificate
- `IPAddresses() ([]string, error)` - Returns IP addresses from the certificate
- `Subject() (string, error)` - Returns the certificate subject

## Examples

See the [examples/hellomtls](examples/hellomtls) directory for a complete example demonstrating how to use this library to make mTLS requests.

```bash
cd examples/hellomtls
go run main.go <endpoint-name> <url>
```

## Platform Support

- **macOS**: Uses CryptoTokenKit and Security framework for hardware-backed keys
- **Linux**: Standard file-based certificate and key storage
- **Windows**: Platform-specific implementations (work in progress)

## Development

### Building

```bash
make build
```

### Testing

```bash
make test
```

### Formatting

```bash
make fmt
```

### Linting

```bash
make vet
```

## License

Copyright 2025 Smallstep Labs, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

## Related Projects

- [step-agent](https://github.com/smallstep/step-agent) - The agent that manages certificates and keys
- [step](https://github.com/smallstep/cli) - Smallstep CLI for certificate management
- [certificates](https://github.com/smallstep/certificates) - Smallstep Certificate Authority
