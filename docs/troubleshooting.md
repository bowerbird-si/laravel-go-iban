# Troubleshooting

Look up every sentinel error, the check order, country and length failures, BBAN vs MOD 97-10 errors and whitespace rules.

## Error reference

Check errors with `errors.Is`. The messages never contain the submitted account number.

| Error | Message | Returned when | Fix |
| --- | --- | --- | --- |
| `iban.ErrInvalidLength` | `invalid IBAN input length` | The input is over 1024 bytes, fewer than 5 or more than 34 electronic characters remain, or the length is not the country's IBAN length | Check the length in the country registry |
| `iban.ErrInvalidFormat` | `invalid IBAN input format` | `ParseStrict` met a byte other than `A`–`Z` or `0`–`9`, or the first two characters are not letters; also a JSON value that is not a string or `null`, and `Scan` given an unsupported type | Normalise with `Parse`, or fix the stored data |
| `iban.ErrUnknownCountry` | `unsupported IBAN country` | The prefix is not one of the 89 registered prefixes | Use the country's real prefix, for example `FR` for French overseas departments |
| `iban.ErrInvalidStructure` | `invalid IBAN structure` | The check digits are not digits, or the BBAN does not fit the country's layout | Look for a letter where a digit belongs, such as `O` for `0` |
| `iban.ErrInvalidChecksum` | `invalid IBAN check digits` | The check digits are outside `02` to `98`, or MOD 97-10 does not leave a remainder of 1 | Look for a typing mistake in any character |
| `iban.ErrInvalidNationalChecksum` | `invalid IBAN national check digits` | A national check digit cannot be computed, for example when the Norwegian weighted remainder is one | Correct the account number |
| `iban.ErrNationalChecksumUnsupported` | `IBAN national check digits are unsupported` | `FindNationalChecksum` or `SetNationalChecksum` ran for a country without a calculation, such as a Dutch or Slovak account | Use `VerifyNationalChecksum`, which reports `NationalChecksumUnsupported` as a status |

A pair of check digits outside `02` to `98`, such as `00`, `01` and `99`, is reported as `ErrInvalidChecksum`.

## The order of checks

`Parse` and `ParseStrict` stop at the first failing check:

1. `ErrInvalidLength`, when the raw input is over 1024 bytes.
2. `ErrInvalidFormat`, for `ParseStrict` only, when a byte is not an upper-case letter or digit.
3. `ErrInvalidLength`, when fewer than 5 or more than 34 characters remain.
4. `ErrInvalidFormat`, when the first two characters are not letters.
5. `ErrUnknownCountry`, when the prefix has no registry entry.
6. `ErrInvalidLength`, again, when the length differs from the country's.
7. `ErrInvalidStructure`, when the check digits are not digits or the BBAN does not fit the country's layout.
8. `ErrInvalidChecksum`, when the check digits are outside `02` to `98` or MOD 97-10 fails.

## A country or length error

- A wrong length is compared with the registered length of the country, not with a general limit. A Belgian IBAN has 16 characters, a German one 22 and a British one 22. Count the electronic characters, without spaces.
- Input of fewer than five characters fails before the country lookup. An empty string is `ErrInvalidLength`, not `ErrUnknownCountry`.
- An unregistered prefix is `ErrUnknownCountry`. Territories use their parent's prefix: French overseas departments use `FR`, the Åland Islands `FI`, and Guernsey, Jersey and the Isle of Man `GB`.
- `LookupCountry` matches exactly two letters in either case. `"BEL"`, `" be"` and the empty string return `false`.

## Structure failures versus check digit failures

`ErrInvalidStructure` and `ErrInvalidChecksum` mean different things:

- `ErrInvalidStructure` is returned first. The BBAN has a letter where the country's layout needs a digit, or the other way round. A typo such as `O` for `0` usually shows up here, because the layout check runs before the checksum.
- `ErrInvalidChecksum` means the characters have the right shape but the international check digits do not match them. Either the check digits or another character is wrong.
- `Parse` checks only the international check digits. A valid IBAN can still fail its national check: `value.VerifyNationalChecksum()` returns `iban.NationalChecksumInvalid`.
- The regex helpers `BBANFormatRegex` and `IBANFormatRegex` allow both cases in a `c` class, while strict parsing accepts upper case only. Do not use them in place of `ParseStrict`.
- A suggestion from `MistranscriptionSuggestions` is a guess to show a person, never a correction to apply.

## Whitespace, case and tags

- `Parse`, `Verify` and `ToMachineFormat` upper-case ASCII letters, remove leading spaces, tabs, line breaks, vertical tabs and NUL bytes, remove one leading `IBAN` or `IIBAN` tag, and drop every other byte that is not a letter or digit. That includes hyphens, dots and non-breaking spaces.
- `ParseStrict` and `VerifyStrict` accept only upper-case `A`–`Z` and `0`–`9`: lower case, spaces and a tag fail with `ErrInvalidFormat`.
- The 1024-byte limit applies to the raw input of `Parse`, `ParseStrict`, `VerifyChecksum`, `FindChecksum`, `SetChecksum`, `ExtractParts` and `MistranscriptionSuggestions`, before normalisation, so a long run of padding can make a valid IBAN fail with `ErrInvalidLength`. `ToMachineFormat`, `ToHumanFormat` and `ChecksumStringReplace` have no such limit.
- `ToHumanFormat` normalises first and then groups by four. `ToObfuscatedFormat` needs six characters after normalisation and returns `ErrInvalidLength` for fewer. A parsed value's `Human()` and `Obfuscated()` always work.

## Common problems

### The rule lets an empty field through

Laravel skips the rule for omitted and blank input. Add `rule.Required` for mandatory fields. In validation with bound defaults enabled, a nonblank default is checked when the submitted value is blank.

### The rule rejects a typed `iban.IBAN` or a non-string

The rule accepts strings, named string types and nonzero `iban.IBAN` values. A zero `iban.IBAN`, a number or a byte slice fails. A typed value is already normalised, so `MachineFormatOnly()` cannot check the spelling it was typed in. Bind a `string` for request validation and call `iban.Parse` after it passes.

### `NewRule` returns an error

`Countries` needs at least one code and every code must be registered. `Message` must not be empty, and a nil option is an error. A second `Countries` option intersects with the first instead of replacing it.

### A good IBAN fails the national rule

`RequireNationalChecksum()` rejects `NationalChecksumUnsupported` as well as `NationalChecksumInvalid`, and most countries have no national rule. Combine it with `Countries` for the countries that have one, or use `VerifyNationalChecksum()`, which accepts accounts with no rule. Dutch accounts follow the legacy eleven-test and some accounts issued since July 2020 fail it.

### `SetNationalChecksum` returns an error

It returns `ErrNationalChecksumUnsupported` for countries without a calculation, including Dutch and Slovak accounts, which are verification-only, and `ErrInvalidNationalChecksum` when the digit cannot be computed.

### A template function stops rendering

`ibanHuman`, `ibanObfuscated` and `ibanMachine` return an error for an invalid IBAN string or an unsupported type, and render empty text for empty and nil values. Validate before you render.

### `account` includes more than the account number

`Account()` runs from the end of the branch identifier, or the bank identifier when there is no branch, to the end of the BBAN. It includes any trailing national check digits.

### A valid IBAN is rejected by the bank

A valid IBAN has a correct format, country, length and check digits. It does not prove that the account exists, belongs to the payee or takes part in a particular payment scheme.

## Next steps

- Review form validation options in [Laravel for Go](laravel.md).
- Copy tested examples from the [Cookbook](cookbook.md).
- Compare `php-iban` helpers in [Migrating from PHP](migrating-from-php.md).
