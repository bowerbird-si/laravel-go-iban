# laravel-go-iban

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-iban/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-iban/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](docs/index.md) [![PHP parity: partial](https://img.shields.io/badge/parity-partial%20%C2%B7%20538%20fixtures-yellow?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`globalcitizen/php-iban`](https://github.com/globalcitizen/php-iban): IBAN validation, formatting, parsing, national checksums and country registry for Go and Laravel for Go.

The behaviour is specified in [`design/SPEC.md`](design/SPEC.md). The implementation will be tested
against fixtures that the PHP package generates.

**Status:** specification stage. The implementation has not started; nothing can be installed yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-iban
```

```go
package iban_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-iban"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(iban.Version != "")
	// Output: true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [globalcitizen/php-iban](https://github.com/globalcitizen/php-iban) v5.03b (commit `9f4538ec9077`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| partial | 59 | 0 | 0 | 59 | 538 | 2026-12-04 |

Every ability is listed in [`parity.toml`](parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

None yet. Every deliberate difference is listed here, with its reason.

## Provenance

This package is an independent implementation of the behaviour of
[globalcitizen/php-iban](https://github.com/globalcitizen/php-iban), which is licensed under LGPL-3.0-only. It was written from
public specifications and from the observed behaviour of the PHP package, and contains no code from it.
The parity fixtures are outputs recorded by running the PHP package.

## Installation and configuration

See the [guide](docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Go |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-iban` | none | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
2 tests · 538 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Follows the behaviour of [globalcitizen/php-iban](https://github.com/globalcitizen/php-iban); see [Provenance](#provenance).

## Status and licence

Maintenance status: active. MIT licensed, see [LICENSE](LICENSE).

Community package, not affiliated with Laravel.
