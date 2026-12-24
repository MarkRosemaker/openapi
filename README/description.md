---
tagline: Transform and master your API specs with ease.
logo:
    alt: OpenAPI Logo
    source: openapi-logo.svg
    width: 500
---

`openapi` is a Go package that reads an [OpenAPI](https://www.openapis.org) specification, the file that describes an
HTTP API, into Go types, checks it, and writes it back.

It is for Go programs that work on specifications: to check one before it is published, to clean one up, or to change
one in code. What it writes stays easy to compare with what it read: paths, schemas and properties keep their order, and
a field it does not know is kept.

The [go-api-libs](https://github.com/go-api-libs) project uses it, with [the modules built on it](#the-openapi-family),
to keep the specifications its Go libraries are generated from.
