# Changelog

All notable changes to this project will be documented in this file.

The format is based on **[Keep a Changelog](https://keepachangelog.com/en/1.1.0/)**,
and this project adheres to **[Semantic Versioning](https://semver.org/)**.

---

## [1.0.0] - 2026-07-06

### 🎉 Initial Release

The first stable release of the Solaris Go SDK.

### Added

#### Core
- Initial SDK architecture
- Production-ready HTTP client
- OAuth2 authentication
- Automatic access token management
- Automatic token refresh
- Configurable client options
- Thread-safe client implementation
- Configurable request timeout
- Custom HTTP client support
- Custom User-Agent support
- API version configuration

#### Banking APIs
- Persons API
- Businesses API
- Accounts API
- Cards API
- Transactions API
- Payments API
- Lending API
- Fraud API
- KYC API
- Strong Customer Authentication (SCA) API
- Postbox API
- Sandbox API

#### Request Handling
- Generic request builder
- Typed request models
- Typed response models
- Automatic JSON serialization
- Automatic JSON deserialization
- Context support
- Request validation

#### Reliability
- Automatic retries
- Exponential backoff
- Retry support for transient HTTP errors
- Connection reuse
- Error wrapping

#### Pagination
- Pagination helpers
- Iterator support
- Page navigation

#### Security
- OAuth2 Client Credentials flow
- Secure token storage
- Webhook signature verification
- Authorization header management

#### Observability
- OpenTelemetry integration
- Request tracing
- Span propagation

#### Error Handling
- Structured SDK errors
- HTTP error mapping
- Request ID extraction
- API error parsing

#### Developer Experience
- Idiomatic Go API
- Minimal dependencies
- Clean package structure
- Comprehensive documentation
- Usage examples

### Performance

- Optimized HTTP transport
- Connection pooling
- Reduced allocations
- Efficient JSON parsing

### Documentation

- Complete README
- Installation guide
- Quick Start guide
- Configuration documentation
- API usage examples
- Contributing guide

---

## Versioning

This project follows **Semantic Versioning**.

- **MAJOR** version for incompatible API changes.
- **MINOR** version for backward-compatible functionality.
- **PATCH** version for backward-compatible bug fixes.