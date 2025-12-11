package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"

	stepagenthelper "github.com/smallstep/step-agent-helper"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <endpoint-name> <url>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s SecureProxy https://example.com\n", os.Args[0])
		os.Exit(1)
	}

	endpointName := os.Args[1]
	targetURL := os.Args[2]

	if err := run(endpointName, targetURL); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(endpointName, targetURL string) error {
	ctx := context.Background()

	// Create a new step-agent-helper client
	agent, err := stepagenthelper.New(ctx)
	if err != nil {
		return fmt.Errorf("failed to create agent: %w", err)
	}

	// Get the endpoint by name
	endpoint, err := agent.Endpoint(ctx, endpointName)
	if err != nil {
		return fmt.Errorf("failed to get endpoint %q: %w", endpointName, err)
	}

	// Get the TLS certificate from the endpoint
	tlsCert, err := endpoint.TLSCertificate()
	if err != nil {
		return fmt.Errorf("failed to get TLS certificate: %w", err)
	}

	// Create an HTTP client with mTLS configuration
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{tlsCert},
		MinVersion:   tls.VersionTLS12,
	}

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
		},
	}

	// Make a request to the target URL
	resp, err := client.Get(targetURL)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read and print the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	fmt.Printf("Status: %s\n", resp.Status)
	fmt.Printf("Body:\n%s\n", body)

	return nil
}
