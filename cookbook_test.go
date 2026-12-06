package iban_test

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-iban"
)

type cookbookPayee struct {
	Account iban.IBAN `json:"account"`
}

// TestCookbookParseStoreAndDisplay verifies the recipe "Parse pasted input and store it".
func TestCookbookParseStoreAndDisplay(t *testing.T) {
	value, err := iban.Parse("IBAN: be68 5390-0754 7034")
	if err != nil {
		t.Fatal(err)
	}
	if got := value.Machine(); got != "BE68539007547034" {
		t.Errorf("Machine = %q", got)
	}
	if got := value.String(); got != "BE68539007547034" {
		t.Errorf("String = %q", got)
	}
	if got := value.Human(); got != "BE68 5390 0754 7034" {
		t.Errorf("Human = %q", got)
	}
	if got := value.Obfuscated(); got != "BE** **** **** 7034" {
		t.Errorf("Obfuscated = %q", got)
	}

	// Read a stored value back strictly: it must already be clean.
	stored, err := iban.ParseStrict(value.Machine())
	if err != nil || stored != value {
		t.Errorf("ParseStrict(stored) = %v, %v", stored, err)
	}
	if _, err := iban.ParseStrict("be68 5390 0754 7034"); !errors.Is(err, iban.ErrInvalidFormat) {
		t.Errorf("ParseStrict(pasted) error = %v", err)
	}
	if !iban.Verify("be68 5390 0754 7034") || iban.VerifyStrict("be68 5390 0754 7034") {
		t.Error("Verify and VerifyStrict disagree with Parse and ParseStrict")
	}

	// JSON carries the electronic form; the zero value is an empty string.
	data, err := json.Marshal(cookbookPayee{Account: value})
	if err != nil || string(data) != `{"account":"BE68539007547034"}` {
		t.Errorf("JSON = %s, %v", data, err)
	}
	data, _ = json.Marshal(cookbookPayee{})
	if string(data) != `{"account":""}` {
		t.Errorf("zero JSON = %s", data)
	}

	var payee cookbookPayee
	if err := json.Unmarshal([]byte(`{"account":"be68 5390 0754 7034"}`), &payee); err != nil || payee.Account != value {
		t.Errorf("Unmarshal = %v, %v", payee.Account, err)
	}
	// A bad value fails the decode and leaves the field as it was.
	err = json.Unmarshal([]byte(`{"account":"BE68 5390 0754 7035"}`), &payee)
	if !errors.Is(err, iban.ErrInvalidChecksum) || payee.Account != value {
		t.Errorf("bad JSON: err = %v, account = %v", err, payee.Account)
	}
	if err := json.Unmarshal([]byte(`{"account":123}`), &payee); !errors.Is(err, iban.ErrInvalidFormat) {
		t.Errorf("number JSON error = %v", err)
	}
	if err := json.Unmarshal([]byte(`{"account":null}`), &payee); err != nil || !payee.Account.IsZero() {
		t.Errorf("null JSON = %v, %v", payee.Account, err)
	}

	// SQL stores the electronic form; the zero value is NULL.
	column, err := value.Value()
	if err != nil || column != "BE68539007547034" {
		t.Errorf("Value = %v, %v", column, err)
	}
	var none iban.IBAN
	if column, _ := none.Value(); column != driver.Value(nil) {
		t.Errorf("zero Value = %v", column)
	}
	var row iban.IBAN
	if err := row.Scan([]byte("BE68539007547034")); err != nil || row != value {
		t.Errorf("Scan = %v, %v", row, err)
	}
	if err := row.Scan(nil); err != nil || !row.IsZero() {
		t.Errorf("Scan(nil) = %v, %v", row, err)
	}
	if err := row.Scan(""); err != nil || !row.IsZero() {
		t.Errorf("Scan(empty) = %v, %v", row, err)
	}
}

type cookbookCountry struct {
	Code, Name string
	SEPA, EU   bool
}

// TestCookbookCountryPicker verifies the recipe "Build a country picker".
func TestCookbookCountryPicker(t *testing.T) {
	var options []cookbookCountry
	for code := range iban.Countries() {
		country, ok := iban.LookupCountry(code)
		if !ok {
			t.Fatalf("registered code %q has no entry", code)
		}
		options = append(options, cookbookCountry{code, country.Name(), country.SEPA(), country.IsEUMember()})
	}
	if len(options) != 89 {
		t.Errorf("%d countries, want 89", len(options))
	}
	if !slices.IsSortedFunc(options, func(a, b cookbookCountry) int { return strings.Compare(a.Code, b.Code) }) {
		t.Error("Countries is not in ascending order")
	}

	byCode := map[string]cookbookCountry{}
	for _, option := range options {
		byCode[option.Code] = option
	}
	if got := byCode["BE"]; got != (cookbookCountry{"BE", "Belgium", true, true}) {
		t.Errorf("BE = %+v", got)
	}
	// SEPA and EU membership are separate flags.
	if got := byCode["GB"]; !got.SEPA || got.EU {
		t.Errorf("GB = %+v, want SEPA but not EU", got)
	}
	if got := byCode["BR"]; got.SEPA || got.EU {
		t.Errorf("BR = %+v, want neither", got)
	}

	belgium, _ := iban.LookupCountry("be")
	if belgium.IBANLength() != 16 || belgium.BBANLength() != 12 {
		t.Errorf("lengths = %d, %d", belgium.IBANLength(), belgium.BBANLength())
	}
	if belgium.BBANFormatSWIFT() != "3!n7!n2!n" || belgium.IBANFormatSWIFT() != "BE2!n3!n7!n2!n" {
		t.Errorf("formats = %q, %q", belgium.BBANFormatSWIFT(), belgium.IBANFormatSWIFT())
	}
	if got := belgium.BankIDOffsets(); got != (iban.OffsetRange{Start: 0, Stop: 2, Valid: true}) {
		t.Errorf("bank offsets = %+v", got)
	}
	if belgium.BranchIDOffsets().Valid {
		t.Error("Belgium has no branch identifier")
	}
	if got := belgium.NationalChecksumOffsets(); got != (iban.OffsetRange{Start: 10, Stop: 11, Valid: true}) {
		t.Errorf("national offsets = %+v", got)
	}

	for _, code := range []string{"BEL", "B", " be", "ZZ", ""} {
		if _, ok := iban.LookupCountry(code); ok {
			t.Errorf("LookupCountry(%q) found a country", code)
		}
	}

	// The parts of a parsed value come from the same registry entry.
	value, err := iban.Parse("GB29 NWBK 6016 1331 9268 19")
	if err != nil {
		t.Fatal(err)
	}
	if value.Bank() != "NWBK" || value.Branch() != "601613" || value.Account() != "31926819" {
		t.Errorf("GB parts = %q %q %q", value.Bank(), value.Branch(), value.Account())
	}
	parts := cookbookBelgianParts(t)
	if parts.Bank != "539" || parts.Branch != "" || parts.Account != "007547034" || parts.NationalChecksum != "34" {
		t.Errorf("BE parts = %+v", parts)
	}
}

func cookbookBelgianParts(t *testing.T) iban.Parts {
	t.Helper()
	value, err := iban.Parse("BE68 5390 0754 7034")
	if err != nil {
		t.Fatal(err)
	}
	return value.Parts()
}

func cookbookMessage(err error) string {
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

// TestCookbookErrorsAndRepair verifies the recipe "Turn errors into messages and repair test data".
func TestCookbookErrorsAndRepair(t *testing.T) {
	cases := []struct {
		input string
		want  error
	}{
		{"BE68 5390 0754 7035", iban.ErrInvalidChecksum},
		{"BE68 5390 0754 703", iban.ErrInvalidLength},
		{"BE01 5390 0754 7034", iban.ErrInvalidChecksum}, // 01 is outside 02 to 98
		{"BE68 5390 0754 703X", iban.ErrInvalidStructure},
		{"B168 5390 0754 7034", iban.ErrInvalidFormat},
		{"XX00 1234", iban.ErrUnknownCountry},
		{"", iban.ErrInvalidLength},
		{strings.Repeat("A", iban.MaxInputBytes+1), iban.ErrInvalidLength},
	}
	for _, tc := range cases {
		if _, err := iban.Parse(tc.input); !errors.Is(err, tc.want) {
			t.Errorf("Parse(%q) error = %v, want %v", tc.input, err, tc.want)
		}
	}
	_, err := iban.Parse("BE68 5390 0754 7035")
	if got := cookbookMessage(err); got != "The check digits are wrong: look for a typing mistake." {
		t.Errorf("message = %q", got)
	}
	if strings.Contains(err.Error(), "7035") {
		t.Error("an error message repeated the account number")
	}

	// The international check passes, the national one does not.
	value, err := iban.Parse("BE46 0001 2345 6700")
	if err != nil {
		t.Fatal(err)
	}
	if got := value.VerifyNationalChecksum(); got != iban.NationalChecksumInvalid {
		t.Errorf("status = %v", got)
	}
	digits, err := iban.FindNationalChecksum("BE46000123456700")
	if err != nil || digits != "48" {
		t.Errorf("FindNationalChecksum = %q, %v", digits, err)
	}
	repaired, err := iban.SetNationalChecksum("BE46000123456700")
	if err != nil || repaired != "BE11000123456748" {
		t.Errorf("SetNationalChecksum = %q, %v", repaired, err)
	}
	if status, err := iban.VerifyNationalChecksum(repaired); err != nil || status != iban.NationalChecksumValid {
		t.Errorf("VerifyNationalChecksum(repaired) = %v, %v", status, err)
	}
	fixed, err := value.WithNationalChecksum()
	if err != nil || fixed.Machine() != repaired {
		t.Errorf("WithNationalChecksum = %v, %v", fixed, err)
	}
	// SetChecksum recomputes the international digits only.
	if got, err := iban.SetChecksum("be00 5390 0754 7034"); err != nil || got != "BE68539007547034" {
		t.Errorf("SetChecksum = %q, %v", got, err)
	}
	// A Dutch account has no national digits to compute.
	if _, err := iban.FindNationalChecksum("NL91ABNA0417164300"); !errors.Is(err, iban.ErrNationalChecksumUnsupported) {
		t.Errorf("Dutch FindNationalChecksum error = %v", err)
	}

	// A suggestion is a guess for a person to confirm, never a correction to apply.
	suggestions := iban.MistranscriptionSuggestions("BE68 5390 0754 7O34")
	if len(suggestions) != 1 || suggestions[0].Machine() != "BE68539007547034" {
		t.Errorf("suggestions = %v", suggestions)
	}
	if got := iban.MistranscriptionSuggestions("BE68 5390 0754 7034"); got != nil {
		t.Errorf("suggestions for a valid IBAN = %v", got)
	}
}
