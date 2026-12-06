# Cookbook

Tested Go recipes for storing IBANs, validating a beneficiary form, choosing national check digit strictness, country pickers and masked output.

Runnable versions of these recipes are compiled and checked in `cookbook_test.go` and `laraveliban/cookbook_test.go`.

## Parse pasted input and store it

`iban.Parse` accepts what people paste: any case, spaces, hyphens, a leading `IBAN:` tag. Store `Machine()`, print `Human()` on paper and show `Obfuscated()` on screen. `iban.IBAN` compares with `==`, and it implements the JSON and SQL interfaces with the electronic form:

```go
value, err := iban.Parse("IBAN: be68 5390-0754 7034")
if err != nil {
	return err
}
fmt.Println(value.Machine())    // BE68539007547034  store this
fmt.Println(value.Human())      // BE68 5390 0754 7034  print this
fmt.Println(value.Obfuscated()) // BE** **** **** 7034  show this

// Read a stored value back strictly: it must already be clean.
stored, err := iban.ParseStrict(value.Machine())
// stored == value; ParseStrict("be68 5390 0754 7034") fails with iban.ErrInvalidFormat

type Payee struct {
	Account iban.IBAN `json:"account"`
}
data, _ := json.Marshal(Payee{Account: value})
fmt.Println(string(data)) // {"account":"BE68539007547034"}

var payee Payee
err = json.Unmarshal([]byte(`{"account":"BE68 5390 0754 7035"}`), &payee)
// errors.Is(err, iban.ErrInvalidChecksum); payee keeps its old value
```

A failed `UnmarshalText`, `UnmarshalJSON` or `Scan` leaves the value as it was. JSON accepts only a string or `null`, so a number fails with `iban.ErrInvalidFormat`. The zero value is an empty JSON string and SQL `NULL`; `Scan` reads `NULL` and empty text back as the zero value and normalises non-empty values with `Parse`. To enforce canonical electronic format on database reads, scan into a `string` and call `iban.ParseStrict`.

## Validate a beneficiary field in Laravel for Go

Bind the field as a `string`, add `rule.Required`, and build the rule with options. `Message` replaces the default `The :attribute must be a valid IBAN.`, and the field's label fills in `:attribute`:

```go
type BeneficiaryForm struct {
	Account string `json:"account"`
}

check, err := laraveliban.NewRule(
	laraveliban.SEPAOnly(),
	laraveliban.Message("Enter a SEPA IBAN for the :attribute."),
)
if err != nil {
	return err
}

form := BeneficiaryForm{Account: "BR7672940518367294051836729CA"}
failures, err := validation.Validate(ctx, &form,
	rule.Field(&form.Account, rule.Required, check).Label("beneficiary account"),
)
fmt.Println(failures.Messages("account")[0])
// Enter a SEPA IBAN for the beneficiary account.
```

After validation passes, call `iban.Parse(form.Account)` to get the typed value and store `Machine()`. Laravel skips the rule for omitted and blank input, so `rule.Required` is what makes the field mandatory. `NewRule` returns an error for an empty `Countries` list, an unregistered prefix, an empty message or a nil option. Several `Countries` options intersect their lists instead of adding to them.

## Choose how strictly to check national digits

`iban.Parse` checks only the international check digits. The national digits are a separate check with three results: valid, invalid and unsupported, where unsupported covers countries with no national rule as well as accounts a country's algorithm cannot check (such as Dutch accounts starting `000`, Norwegian BBANs with `00` at positions 5–6, or ME/MK/PT/RS/SI/TL BBANs with non-digits). Two rule options differ only in how they treat unsupported:

| Option | Accepts |
| --- | --- |
| `VerifyNationalChecksum()` | A valid account, and an account with no national rule |
| `RequireNationalChecksum()` | A valid account only |

```go
// Multinational intake: check national digits where a rule exists.
verify, _ := laraveliban.NewRule(laraveliban.VerifyNationalChecksum())

// Belgian direct debits: the country has a rule and the account must pass it.
require, _ := laraveliban.NewRule(
	laraveliban.Countries("BE"),
	laraveliban.RequireNationalChecksum(),
)
```

A Belgian account that passes the international check but has the wrong national digits fails both rules. A German account passes `verify` and fails `require`, because Germany has no national rule and the second rule allows only Belgium. Without a rule, call `value.VerifyNationalChecksum()` and compare with `iban.NationalChecksumValid`, `iban.NationalChecksumInvalid` and `iban.NationalChecksumUnsupported`. Note that Dutch accounts use the legacy eleven-test, which some valid accounts issued since July 2020 fail (`NationalChecksumInvalid`), so `VerifyNationalChecksum()` rejects those accounts—skip the national check for `NL` if you accept all Dutch accounts.

## Build a country picker

`iban.Countries()` yields the 89 registered prefixes in ascending order, and `iban.LookupCountry` returns each entry. SEPA and EU membership are separate flags: the United Kingdom is in SEPA but not in the EU:

```go
type Option struct {
	Code, Name string
	SEPA, EU   bool
}

var options []Option
for code := range iban.Countries() {
	country, _ := iban.LookupCountry(code)
	options = append(options, Option{code, country.Name(), country.SEPA(), country.IsEUMember()})
}
// options[...] for "BE": {"BE", "Belgium", true, true}; for "GB": SEPA true, EU false

belgium, _ := iban.LookupCountry("be")
fmt.Println(belgium.IBANLength(), belgium.BBANLength()) // 16 12
fmt.Println(belgium.BBANFormatSWIFT())                  // 3!n7!n2!n
fmt.Println(belgium.BankIDOffsets())                    // {0 2 true}, zero-based and inclusive in the BBAN
```

`LookupCountry` matches exactly two letters, in either case, and returns `false` for anything else, including `"BEL"` and `" be"`. A SEPA flag does not prove that an individual account takes part in a particular payment scheme. A parsed value splits its BBAN with the same entry: `Bank()`, `Branch()`, `Account()` and `Parts()`. The account runs to the end of the BBAN and can include trailing national digits.

## Show masked accounts in a template

Register `laraveliban.New()` and call `ibanHuman`, `ibanObfuscated` or `ibanMachine` in a view. They accept `string`, `iban.IBAN`, `*iban.IBAN`, nil pointers and `fmt.Stringer` values:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{laraveliban.New()},
	// ...
})
```

```html
Paid from {{ibanObfuscated .}} ({{ibanHuman .}})
```

With `IBAN: be68 5390-0754 7034` as the data, the page shows `Paid from BE** **** **** 7034 (BE68 5390 0754 7034)`. Empty and nil values render as empty text, and an invalid IBAN stops rendering with an error, so validate before you render. Treat even a masked account as personal data.

## Turn errors into messages and repair test data

Use `errors.Is` to group the sentinel errors by what the user can do about them. Parsing stops at the first problem:

```go
func message(err error) string {
	switch {
	case errors.Is(err, iban.ErrInvalidLength):
		return "Check the length of the IBAN."
	case errors.Is(err, iban.ErrUnknownCountry):
		return "This country is not supported."
	case errors.Is(err, iban.ErrInvalidChecksum):
		return "The check digits are wrong: look for a typing mistake."
	case errors.Is(err, iban.ErrInvalidFormat), errors.Is(err, iban.ErrInvalidStructure):
		return "The account number does not fit the country's format."
	default:
		return "This IBAN cannot be used."
	}
}
```

When an IBAN passes the international check but fails the national one, compute the digits the account should have. This is for fixtures and test data, not for repairing a customer's number:

```go
digits, _ := iban.FindNationalChecksum("BE46000123456700") // "48"
repaired, _ := iban.SetNationalChecksum("BE46000123456700") // "BE11000123456748"
status, _ := iban.VerifyNationalChecksum(repaired)          // iban.NationalChecksumValid

fixed, _ := iban.SetChecksum("be00 5390 0754 7034") // BE68539007547034: international digits only

suggestions := iban.MistranscriptionSuggestions("BE68 5390 0754 7O34")
// one suggestion: BE68539007547034
```

`MistranscriptionSuggestions` returns validated candidates as `[]iban.IBAN` and `nil` for input that already validates. Suggestions are guesses. Show them to the user and never apply one automatically. A Dutch account has no national digits to compute: `FindNationalChecksum` returns `iban.ErrNationalChecksumUnsupported`.

See [Troubleshooting](troubleshooting.md) for every sentinel error and the order of checks.
