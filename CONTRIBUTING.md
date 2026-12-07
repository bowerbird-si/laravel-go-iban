# Contributing to laravel-go-iban

Thank you for helping. Every kind of contribution is welcome: bug reports, reproductions, failing tests,
parity cases, docs and typo fixes, and new features. Small pull requests are fine.

The general guide is the kit's
[CONTRIBUTING.md](https://github.com/bowerbird-si/package-kit/blob/046431d9881ecb6df5c1f49927120ac78da2af93/CONTRIBUTING.md), and the rules
are the [package standards](https://github.com/bowerbird-si/package-kit/blob/046431d9881ecb6df5c1f49927120ac78da2af93/STANDARDS.md). This
page adds what is specific to this package.

## AI-assisted contributions

Pull requests written with AI coding agents are welcome, on the same bar as any other: a behaviour change
includes a test, `scripts/kit ci` passes before merge, and the pull request says what you checked and what
happened. A failing test on its own is welcome too.

## Run the checks

```sh
scripts/kit ci          # everything CI runs
scripts/kit ci --list   # the steps; run one with scripts/kit ci <step>
```

You need git, Python 3.11 or newer and Go 1.27 or newer.

## Change behaviour

This package follows globalcitizen/php-iban, and PHP is the oracle. Its fixtures are shared with another
port of the same package, which owns and regenerates them (`[fixtures] source` in `parity.toml`). Propose
new cases there; take new fixtures here with `scripts/kit parity sync`.

## Don't copy globalcitizen/php-iban

globalcitizen/php-iban is licensed under LGPL-3.0-only, and this package is MIT. Never copy, translate
or adapt its code or data. Work from `design/SPEC.md`, public specifications, its documentation and its
observed output (the fixtures). See the Provenance section of the README.

## Commits and pull requests

Conventional Commits (`fix: …`, `feat(config): …`, `feat!: …` for a breaking change). Describe what you
changed and how you tested it. A breaking change also adds a **Breaking:** line to `CHANGELOG.md`.

If your first CI run is waiting for approval, a maintainer will review it; you don't need to resubmit. A
maintainer reviews every pull request. If you aren't sure where to start, open an issue first.

## Update the registry

The checked-in [country facts](design/countries.json) carry their sources and use one-based inclusive
BBAN positions. Update the reviewed facts and the shared black-box fixtures before regenerating Go
records. Keep the raw SWIFT registry outside Git. Record source and offset changes in the design
documents, then run `go generate .` and `scripts/kit ci`.
