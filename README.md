# dict-core

Core dictionary project of the Global AI Foundation, implemented in Go.

This repository is independent from the Pix foundation root and from
[`efi-gn-dict`](https://github.com/petrovick-dev/efi-gn-dict). The Node.js
project is a reference for capabilities and domain knowledge; `dict-core`
will define its own Go contracts, implementation, tests, and release history.

## Development

```sh
go test ./...
```

## Scope boundary

- Keep Go source, local specifications, decisions, and tests in this
  repository.
- Link transversal requirements to the foundation root when applicable.
- Do not copy the Node.js implementation into this repository.
