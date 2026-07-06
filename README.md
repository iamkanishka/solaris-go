# Solaris Go SDK

**Production-grade Go SDK for the Solaris Embedded Finance Platform**

Build secure banking, payments, cards, lending, KYC, and financial services applications using a clean, idiomatic Go API.

[![Go Reference](https://pkg.go.dev/badge/github.com/iamkanishka/solaris-go.svg)](https://pkg.go.dev/github.com/iamkanishka/solaris-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/iamkanishka/solaris-go)](https://goreportcard.com/report/github.com/iamkanishka/solaris-go)
[![Release](https://img.shields.io/github/v/release/iamkanishka/solaris-go)](https://github.com/iamkanishka/solaris-go/releases)
[![License](https://img.shields.io/github/license/iamkanishka/solaris-go)](LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/iamkanishka/solaris-go)](go.mod)

_An unofficial SDK for the Solaris Embedded Finance API._

[Installation](#installation) •
[Quick Start](#quick-start) •
[Examples](#examples) •
[Documentation](#documentation) •
[Contributing](#contributing)

 

---

## Why Solaris Go SDK?

The Solaris Go SDK provides a modern, strongly-typed interface for integrating with the Solaris Embedded Finance Platform. It abstracts authentication, retries, pagination, and request handling so you can focus on building your application.

## Features

- ✅ Idiomatic Go API
- ✅ Automatic OAuth2 Authentication
- ✅ Automatic Token Refresh
- ✅ Strongly Typed Models
- ✅ Built-in Retry & Backoff
- ✅ Configurable HTTP Client
- ✅ Request Timeouts
- ✅ Pagination Helpers
- ✅ Webhook Signature Verification
- ✅ OpenTelemetry Support
- ✅ Thread-Safe Client
- ✅ Production Ready
- ✅ Minimal Dependencies

---

# Installation

```bash
go get github.com/iamkanishka/solaris-go
```

---

# Quick Start

```go
package main

import (
	"context"
	"log"
	"os"

	solaris "github.com/iamkanishka/solaris-go"
)

func main() {
	client, err := solaris.NewClient(solaris.Config{
		ClientID:     os.Getenv("SOLARIS_CLIENT_ID"),
		ClientSecret: os.Getenv("SOLARIS_CLIENT_SECRET"),
		Environment:  solaris.Sandbox,
	})

	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Example API call
	persons, err := client.Persons.List(ctx)

	if err != nil {
		log.Fatal(err)
	}

	log.Println(persons)
}
```

---

# Configuration

```go
client, err := solaris.NewClient(solaris.Config{
	ClientID:          os.Getenv("SOLARIS_CLIENT_ID"),
	ClientSecret:      os.Getenv("SOLARIS_CLIENT_SECRET"),
	Environment:       solaris.Sandbox,
	Timeout:           30 * time.Second,
	MaxRetries:        3,
	UserAgent:         "my-application/1.0",
	DefaultAPIVersion: "2024-01-01",
})
```

| Option            | Description                 |
| ----------------- | --------------------------- |
| ClientID          | Solaris OAuth Client ID     |
| ClientSecret      | Solaris OAuth Client Secret |
| Environment       | Sandbox or Production       |
| BaseURL           | Override API endpoint       |
| Timeout           | HTTP timeout                |
| MaxRetries        | Retry attempts              |
| HTTPClient        | Custom HTTP client          |
| UserAgent         | Custom user agent           |
| DefaultAPIVersion | Solaris API Version         |
| Tracer            | OpenTelemetry tracer        |

---

# Authentication

Authentication is handled automatically.

The SDK will:

- Obtain OAuth2 access tokens
- Refresh expired tokens
- Inject Authorization headers
- Cache tokens safely
- Handle authentication failures

No manual token management is required.

---

# Supported Services

```text
Persons
Businesses
Accounts
Cards
Payments
Transactions
Lending
KYC
Fraud
Strong Customer Authentication (SCA)
Postbox
Sandbox APIs
```

---

# Examples

## Create Client

```go
client, err := solaris.NewClient(config)
```

---

## Create a Person

```go
person, err := client.Persons.Create(ctx, request)

if err != nil {
	return err
}

fmt.Println(person.ID)
```

---

## Fetch an Account

```go
account, err := client.Accounts.Get(ctx, accountID)
```

---

## Create a Payment

```go
payment, err := client.Payments.Create(ctx, request)
```

---

## List Transactions

```go
transactions, err := client.Transactions.List(ctx)
```

---

# Pagination

Many Solaris endpoints return paginated responses.

```go
iterator := client.Persons.List(ctx)

for iterator.Next(ctx) {
	page := iterator.Page()

	for _, person := range page.Data {
		fmt.Println(person.ID)
	}
}

if err := iterator.Err(); err != nil {
	log.Fatal(err)
}
```

---

# Error Handling

Errors returned by the SDK contain rich metadata.

```go
var apiErr *solaris.Error

if errors.As(err, &apiErr) {
	fmt.Println(apiErr.Status)
	fmt.Println(apiErr.Code)
	fmt.Println(apiErr.Message)
	fmt.Println(apiErr.RequestID)
}
```

Example:

```text
Status: 400
Code: invalid_request
RequestID: req_123456789
```

---

# Retry Policy

The SDK automatically retries transient failures.

Supported retry status codes:

- 429
- 500
- 502
- 503
- 504

Configure retries:

```go
client, _ := solaris.NewClient(solaris.Config{
	MaxRetries: 5,
})
```

---

# Webhook Verification

```go
err := solaris.VerifyWebhookSignature(
	body,
	signature,
	webhookSecret,
)

if err != nil {
	log.Fatal("invalid signature")
}
```

---

# OpenTelemetry

Enable distributed tracing.

```go
client, _ := solaris.NewClient(solaris.Config{
	Tracer: tracer,
})
```

---

# Custom HTTP Client

```go
httpClient := &http.Client{
	Timeout: 60 * time.Second,
}

client, _ := solaris.NewClient(solaris.Config{
	HTTPClient: httpClient,
})
```

---

# Supported API Coverage

| Service      | Status |
| ------------ | :----: |
| Persons      |   ✅   |
| Businesses   |   ✅   |
| Accounts     |   ✅   |
| Cards        |   ✅   |
| Payments     |   ✅   |
| Transactions |   ✅   |
| Lending      |   ✅   |
| Fraud        |   ✅   |
| KYC          |   ✅   |
| SCA          |   ✅   |
| Postbox      |   ✅   |
| Sandbox      |   ✅   |

---

# Documentation

- API Reference (pkg.go.dev)
- Examples
- Solaris Official Documentation

---

# Compatibility

| SDK Version | Go Version |
| ----------- | ---------- |
| v1.x        | Go 1.25    |

---

# Contributing

Contributions are welcome.

```bash
git clone https://github.com/iamkanishka/solaris-go.git

cd solaris-go

golangci-lint run ./...
```

Please open an issue before submitting major changes.

---

# Roadmap

- [ ] Streaming APIs
- [ ] Batch Operations
- [ ] Mock Testing Utilities
- [ ] CLI Tools
- [ ] More Examples
- [ ] Additional Solaris API Coverage

---

# Disclaimer

This project is **not affiliated with Solaris SE**.

It is an independent, community-maintained Go SDK for the Solaris Embedded Finance Platform.

---

# License

Distributed under the MIT License.

See the **LICENSE** file for more information.

---
