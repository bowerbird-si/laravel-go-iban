# Migrating from PHP

Map `globalcitizen/php-iban` functions to typed `iban.IBAN` helpers and raw-string functions in Go.

## Side-by-side example

PHP (`globalcitizen/php-iban`):

```php
if (verify_iban($input)) {
    $machine = iban_to_machine_format($input);
    $human = iban_to_human_format($input);
}
```

Go (`laravel-go-iban`):

```go
account, err := iban.Parse(input)
if err == nil {
	machine := account.Machine()
	human := account.Human()
	_, _ = machine, human
}
```

Use `iban.Parse` when you will read, display or store a verified value. The raw-string helpers operate on text, including incomplete input where the operation permits it.

| PHP | Go |
| --- | --- |
| `verify_iban($iban)` | `iban.Verify(s)` or `iban.Parse(s)` |
| `verify_iban($iban, true)` | `iban.VerifyStrict(s)` or `iban.ParseStrict(s)` |
| `iban_to_machine_format` | `iban.ToMachineFormat(s)` or `value.Machine()` |
| `iban_to_human_format` | `iban.ToHumanFormat(s)` or `value.Human()` |
| `iban_to_obfuscated_format` | `iban.ToObfuscatedFormat(s)` or `value.Obfuscated()` |
| `iban_verify_checksum` | `iban.VerifyChecksum(s)` |
| `iban_find_checksum` | `iban.FindChecksum(s)` |
| `iban_set_checksum` | `iban.SetChecksum(s)` or `value.WithChecksum()` |
| `iban_checksum_string_replace` | `iban.ChecksumStringReplace(s)` |
| `iban_mod97_10` | `iban.IsMod97One(s)` |
| `iban_mod97_10_checksum` | `iban.Mod97(s)` |
| `iban_get_parts` | `iban.ExtractParts(s)` or `value.Parts()` |
| `iban_get_country_part` | `iban.CountryPart(s)` or `value.CountryCode()` |
| `iban_get_checksum_part` | `iban.ChecksumPart(s)` or `value.Checksum()` |
| `iban_get_bban_part` | `iban.BBANPart(s)` or `value.BBAN()` |
| `iban_get_bank_part` | `iban.BankPart(s)` or `value.Bank()` |
| `iban_get_branch_part` | `iban.BranchPart(s)` or `value.Branch()` |
| `iban_get_account_part` | `iban.AccountPart(s)` or `value.Account()` |
| `iban_get_nationalchecksum_part` | `iban.NationalChecksumPart(s)` or `value.NationalChecksum()` |
| `iban_verify_nationalchecksum` | `iban.VerifyNationalChecksum(s)` or `value.VerifyNationalChecksum()` |
| `iban_find_nationalchecksum` | `iban.FindNationalChecksum(s)` |
| `iban_set_nationalchecksum` | `iban.SetNationalChecksum(s)` or `value.WithNationalChecksum()` |
| `iban_mistranscription_suggestions` | `iban.MistranscriptionSuggestions(s)` |
| `iban_countries` | `iban.Countries()` |
| PHP IBAN wrapper | `iban.IBAN`, returned by `Parse` |
| PHP country wrapper | `iban.Country`, returned by `LookupCountry` or `value.Country()` |
| Store a GMP preference | Go always uses exact integer remainder arithmetic |

The checksum repair methods return new values. The package reports malformed input and unsupported national rules through distinct results.

## Country queries

Call `c, ok := iban.LookupCountry(code)` first. The getters on `c` use the following names.

| PHP country query suffix | Go getter |
| --- | --- |
| `get_country_name` | `Name()` |
| `get_bban_format_swift` | `BBANFormatSWIFT()` |
| `get_bban_format_regex` | `BBANFormatRegex()` |
| `get_bban_length` | `BBANLength()` |
| `get_iban_format_swift` | `IBANFormatSWIFT()` |
| `get_iban_format_regex` | `IBANFormatRegex()` |
| `get_iban_length` | `IBANLength()` |
| `get_bankid_start_offset`, `get_bankid_stop_offset` | `BankIDOffsets()` |
| `get_branchid_start_offset`, `get_branchid_stop_offset` | `BranchIDOffsets()` |
| `get_nationalchecksum_start_offset`, `get_nationalchecksum_stop_offset` | `NationalChecksumOffsets()` |
| `get_country_swift_official` | `SWIFTOfficial()` |
| `is_sepa` | `SEPA()` |
| `get_is_eu_member` | `IsEUMember()` |

Lengths are integers. Offset ranges include both ends, count from zero within the BBAN and expose a `Valid` flag. The regular-expression strings use Go-compatible syntax with one capture group per layout element.

Example getters, registry effective dates, ccTLD and ISO-code mappings, parent registrars, currency, central-bank details and broader membership classifications are deferred beyond v0.1.0.

## Next steps

- Add form rules and template helpers in [Laravel for Go](laravel.md).
- Copy tested recipes from the [Cookbook](cookbook.md).
- Look up sentinel errors and check order in [Troubleshooting](troubleshooting.md).
