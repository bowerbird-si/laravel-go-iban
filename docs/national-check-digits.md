# National check digits

Verify, compute and repair domestic bank check digits embedded inside the BBAN separately from the international MOD 97-10 check.

`iban.Parse` and `iban.Verify` validate only the international check digits (`02`–`98`). An IBAN can pass international validation while carrying an invalid domestic check digit inside its BBAN, so run the national check explicitly when your payment workflow requires it (for example before submitting Belgian direct debits).

## Verify national check digits

Call `value.VerifyNationalChecksum()` on a parsed `iban.IBAN` or `iban.VerifyNationalChecksum(s)` on raw text. Both return an `iban.NationalChecksumStatus`:

| Constant | Meaning |
| --- | --- |
| `iban.NationalChecksumValid` | The account passes its country's national check rule |
| `iban.NationalChecksumInvalid` | The account fails its country's national check rule |
| `iban.NationalChecksumUnsupported` | The country has no national rule, or this account falls under an exception the rule cannot check |

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-iban"
)

func main() {
	account, err := iban.Parse("BE68 5390 0754 7034")
	if err != nil {
		return
	}
	fmt.Println(account.VerifyNationalChecksum() == iban.NationalChecksumValid) // true

	// The raw-string helper checks structure and national digits even if the international pair is 00.
	status, err := iban.VerifyNationalChecksum("BE00539007547034")
	fmt.Println(status == iban.NationalChecksumValid, err) // true <nil>
}
```

`iban.VerifyNationalChecksum(s)` still validates `MaxInputBytes`, the country prefix, the country's IBAN length and the BBAN structure, returning the same sentinel errors as `Parse` if those fail.

## Compute and repair

Use these helpers when generating test fixtures or repairing synthetic account numbers—never silently rewrite a customer's real bank account without confirmation.

| Function or method | Returns |
| --- | --- |
| `iban.FindNationalChecksum(s)` | The computed national check digits as a `string` |
| `iban.SetNationalChecksum(s)` | Electronic IBAN string with recomputed national **and** international check digits |
| `value.WithNationalChecksum()` | New `iban.IBAN` with recomputed national and international check digits (`ErrInvalidLength` on a zero `IBAN`) |

```go
digits, err := iban.FindNationalChecksum("BE68539007547000")
fmt.Println(digits, err) // 34 <nil>

repaired, err := iban.SetNationalChecksum("BE00539007547000")
fmt.Println(repaired, err) // BE68539007547034 <nil>
```

Both `FindNationalChecksum` and `SetNationalChecksum` return:

- `iban.ErrNationalChecksumUnsupported` when the country has no calculation rule, is verification-only (`NL` and `SK`), or hits an unsupported account exception (such as Norwegian BBANs with `00` at positions 5–6 or `PT`/`ME`/`MK`/`RS`/`SI`/`TL` BBANs containing letters).
- `iban.ErrInvalidNationalChecksum` when the domestic formula cannot produce a valid digit (for example a Norwegian account whose weighted remainder modulo 11 is `1`, which would require a two-digit check value `10`).

## Supported countries and algorithms

| Countries | Algorithm | Find and set |
| --- | --- | --- |
| Belgium (`BE`) | Last 2 digits equal the first 10 BBAN digits modulo 97 (`0` becomes `97`) | Yes |
| Spain (`ES`) | Two Modulus 11 digits (weights `1, 2, 4, 8, 5, 10, 9, 7, 3, 6`): one over bank + branch, one over account | Yes |
| France (`FR`), Monaco (`MC`), Djibouti (`DJ`) | RIB key: `97 - (value * 100 mod 97)` over the first 21 BBAN characters after letter mapping (`DJ` follows observed `php-iban` behaviour) | Yes |
| Italy (`IT`), San Marino (`SM`) | Single CIN letter (`A`–`Z`) at BBAN position 0 computed from odd/even lookup tables | Yes |
| Montenegro (`ME`), North Macedonia (`MK`), Portugal (`PT`), Serbia (`RS`), Slovenia (`SI`), Timor-Leste (`TL`) | ISO/IEC 7064 MOD 97-10 (`98 - remainder`) over numeric BBANs (`02`–`98`); BBANs with non-digits return `Unsupported` | Yes (numeric BBANs) |
| Norway (`NO`) | Modulus 11 with weights `5, 4, 3, 2, 7, 6, 5, 4, 3, 2`; BBANs with `00` at indices 4–5 return `Unsupported`; remainder `1` returns `ErrInvalidNationalChecksum` | Yes |
| Netherlands (`NL`) | Legacy 11-test (weights `10..1`) over the 10-digit account number; accounts starting `000` return `Unsupported` | Verify only |
| Slovakia (`SK`) | Two Modulus 11 checks over the 6-digit prefix (`10, 5, 8, 4, 2, 1`) and 10-digit account (`6, 3, 7, 9, 10, 5, 8, 4, 2, 1`) | Verify only |

Every other registered country returns `iban.NationalChecksumUnsupported`.

> [!NOTE]
> Dutch banks have issued valid accounts since July 2020 that do not satisfy the legacy eleven-test, so `VerifyNationalChecksum` (and the `laraveliban.VerifyNationalChecksum()` / `RequireNationalChecksum()` rules) can report `NationalChecksumInvalid` on real Dutch accounts. Skip the national check for `NL` when accepting all Dutch accounts.

## Worked Belgian example

A Belgian BBAN is 10 account digits followed by 2 check digits equal to `first10 mod 97`, zero-padded to two digits, with remainder `0` encoded as `97`:

```go
// Remainder below 10 is zero-padded to two digits.
small, _ := iban.FindNationalChecksum("BE00000000000500")
fmt.Println(small) // 05

// Remainder 0 becomes 97, and SetNationalChecksum updates the international check digits too.
zero, _ := iban.SetNationalChecksum("BE00000000009700")
fmt.Println(zero) // BE54000000009797

// International check digits pass Parse, while the national check detects the bad BBAN suffix.
badNational, _ := iban.Parse("BE46000123456700")
fmt.Println(badNational.VerifyNationalChecksum() == iban.NationalChecksumInvalid) // true
```

## Next steps

- Enforce national checks on form fields with `VerifyNationalChecksum()` or `RequireNationalChecksum()` in [Laravel for Go](laravel.md).
- Compare strictness trade-offs in the [Cookbook](cookbook.md).
- Look up sentinel errors in [Troubleshooting](troubleshooting.md).
