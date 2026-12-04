# Design

Internal notes for maintainers: the spec, decisions, the threat model, plans. Not published on the docs
site.

- `SPEC.md`: the behaviour specification. This package is an independent implementation of a
  copyleft-licensed PHP package, so the implementer works from this file, public standards and the
  parity fixtures, never from the PHP source.
- `decisions/`: one file per decision (`0001-<slug>.md`): context, decision, consequences.
- `threat-model.md`: required for security-sensitive packages before a release.
