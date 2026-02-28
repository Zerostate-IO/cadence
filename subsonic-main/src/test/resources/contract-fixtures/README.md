# Contract Test Fixtures

This directory contains golden fixtures for REST API contract testing.

## Structure

- `*-response.xml` - Golden XML responses for comparison
- `*-request.xml` - Golden request fixtures (if needed)

## Usage

Load fixtures in test classes using:

```java
String fixture = loadFixture("ping-response.xml");
```

## Normalization

Responses are normalized before comparison to handle:
- Timestamps (normalized to `NORMALIZED_TIMESTAMP`)
- Whitespace (collapsed to single spaces)
- Namespace declarations (removed)
- Element ordering (sorted alphabetically)

## Adding New Fixtures

1. Capture a valid response from the API
2. Replace dynamic values with representative placeholders
3. Add XML header and documentation comments
4. Place in this directory

## API Version

All fixtures target REST API version 1.13.0.
