package iban

import (
	"iter"
	"slices"
	"strconv"
	"strings"
)

// OffsetRange is a zero-based inclusive BBAN range, such as 0–2 for a Belgian bank.
type OffsetRange struct {
	Start, Stop int
	Valid       bool
}

type element struct {
	width int
	kind  byte
}

type countryRecord struct {
	code, name, layout, domestic, bban, iban, edition, currency, bankName, bankURL string
	bank, branch, national                                                         OffsetRange
	elements                                                                       []element
	length                                                                         int
}

// Country is an immutable country registry entry, analogous to PHP's country wrapper.
// For example, LookupCountry("BE") returns Belgium's entry.
type Country struct{ record *countryRecord }

// Countries yields registered prefixes in ascending order like PHP's iban_countries.
// For example, the sequence includes "BE".
func Countries() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, record := range registry {
			if !yield(record.code) {
				return
			}
		}
	}
}

// LookupCountry finds a two-letter prefix for the PHP iban_country_get_* queries.
// For example, "be" finds Belgium and " be" finds no country.
func LookupCountry(code string) (Country, bool) {
	if len(code) != 2 {
		return Country{}, false
	}
	code = string([]byte{upperASCII(code[0]), upperASCII(code[1])})
	if !isLetter(code[0]) || !isLetter(code[1]) {
		return Country{}, false
	}
	index, found := slices.BinarySearchFunc(registry, code, func(record countryRecord, code string) int {
		return strings.Compare(record.code, code)
	})
	if !found {
		return Country{}, false
	}
	return Country{&registry[index]}, true
}

func (c Country) data() countryRecord {
	if c.record == nil {
		return countryRecord{}
	}
	return *c.record
}

// Code returns the registered prefix, such as "BE".
func (c Country) Code() string { return c.data().code }

// Name returns the country name like PHP's iban_country_get_country_name, such as "Belgium".
func (c Country) Name() string { return c.data().name }

// DomesticExample returns the domestic example like PHP's iban_country_get_domestic_example.
func (c Country) DomesticExample() string { return c.data().domestic }

// BBANExample returns the example BBAN like PHP's iban_country_get_bban_example.
func (c Country) BBANExample() string { return c.data().bban }

// IBANExample returns the electronic example like PHP's iban_country_get_iban_example.
func (c Country) IBANExample() string { return c.data().iban }

// BBANFormatSWIFT returns the BBAN notation like PHP's iban_country_get_bban_format_swift,
// such as "3!n7!n2!n" for Belgium.
func (c Country) BBANFormatSWIFT() string { return c.data().layout }

// IBANFormatSWIFT returns the IBAN notation like PHP's iban_country_get_iban_format_swift,
// such as "BE2!n3!n7!n2!n" for Belgium.
func (c Country) IBANFormatSWIFT() string {
	if c.record == nil {
		return ""
	}
	return c.Code() + "2!n" + c.BBANFormatSWIFT()
}

// BBANFormatRegex returns the BBAN pattern like PHP's iban_country_get_bban_format_regex.
func (c Country) BBANFormatRegex() string {
	if c.record == nil {
		return ""
	}
	return "^" + c.layoutGroups() + "$"
}

// IBANFormatRegex returns the electronic pattern like PHP's iban_country_get_iban_format_regex.
func (c Country) IBANFormatRegex() string {
	if c.record == nil {
		return ""
	}
	return "^" + c.Code() + `(\d{2})` + c.layoutGroups() + "$"
}

func (c Country) layoutGroups() string {
	var pattern strings.Builder
	for _, part := range c.data().elements {
		pattern.WriteByte('(')
		switch part.kind {
		case 'n':
			pattern.WriteString(`\d`)
		case 'a':
			pattern.WriteString("[A-Z]")
		case 'c':
			pattern.WriteString("[A-Za-z0-9]")
		}
		pattern.WriteByte('{')
		pattern.WriteString(strconv.Itoa(part.width))
		pattern.WriteString("})")
	}
	return pattern.String()
}

// BBANLength returns the registered BBAN length like PHP's iban_country_get_bban_length.
func (c Country) BBANLength() int { return c.data().length }

// IBANLength returns the registered IBAN length like PHP's iban_country_get_iban_length.
func (c Country) IBANLength() int {
	if c.record == nil {
		return 0
	}
	return c.BBANLength() + 4
}

// BankIDOffsets returns the range from PHP's iban_country_get_bankid_start_offset
// and iban_country_get_bankid_stop_offset, such as 0–2 for Belgium.
func (c Country) BankIDOffsets() OffsetRange { return c.data().bank }

// BranchIDOffsets returns the range from PHP's iban_country_get_branchid_start_offset
// and iban_country_get_branchid_stop_offset.
func (c Country) BranchIDOffsets() OffsetRange { return c.data().branch }

// NationalChecksumOffsets returns the range from PHP's iban_country_get_nationalchecksum_start_offset
// and iban_country_get_nationalchecksum_stop_offset.
func (c Country) NationalChecksumOffsets() OffsetRange { return c.data().national }

// RegistryEdition returns the effective date like PHP's iban_country_get_registry_edition.
func (c Country) RegistryEdition() string { return c.data().edition }

// SWIFTOfficial reports SWIFT registration like PHP's iban_country_get_country_swift_official.
func (c Country) SWIFTOfficial() bool { return c.record != nil }

// IANA returns the ccTLD like PHP's iban_country_get_iana, such as "uk" for GB.
func (c Country) IANA() string {
	switch c.Code() {
	case "GB":
		return "uk"
	case "XK":
		return ""
	default:
		return strings.ToLower(c.Code())
	}
}

// ISO3166 returns the alpha-2 code like PHP's iban_country_get_iso3166, or empty for XK.
func (c Country) ISO3166() string {
	if c.Code() == "XK" {
		return ""
	}
	return c.Code()
}

// ParentRegistrar returns the registrar like PHP's iban_country_get_parent_registrar,
// such as "DK" for FO.
func (c Country) ParentRegistrar() string {
	switch c.Code() {
	case "FO", "GL":
		return "DK"
	default:
		return ""
	}
}

// CurrencyISO4217 returns the currency like PHP's iban_country_get_currency_iso4217.
func (c Country) CurrencyISO4217() string { return c.data().currency }

// CentralBankURL returns the bank URL like PHP's iban_country_get_central_bank_url.
func (c Country) CentralBankURL() string { return c.data().bankURL }

// CentralBankName returns the bank name like PHP's iban_country_get_central_bank_name.
func (c Country) CentralBankName() string { return c.data().bankName }

// Membership describes the geographical group from PHP's iban_country_get_membership.
type Membership uint8

const (
	// MembershipNone applies outside SEPA, such as in Brazil.
	MembershipNone Membership = iota
	// MembershipEU applies to EU members, such as Belgium.
	MembershipEU
	// MembershipEFTA applies to EFTA members, such as Switzerland.
	MembershipEFTA
	// MembershipOther applies to other SEPA countries, such as the United Kingdom.
	MembershipOther
)

// String returns the PHP membership label, such as "eu_member".
func (m Membership) String() string {
	switch m {
	case MembershipEU:
		return "eu_member"
	case MembershipEFTA:
		return "efta_member"
	case MembershipOther:
		return "other_member"
	default:
		return "non_member"
	}
}

// Membership returns the group like PHP's iban_country_get_membership.
func (c Country) Membership() Membership {
	switch c.Code() {
	case "AT", "BE", "BG", "CY", "CZ", "DE", "DK", "EE", "ES", "FI", "FR", "GR", "HR", "HU", "IE", "IT", "LT", "LU", "LV", "MT", "NL", "PL", "PT", "RO", "SE", "SI", "SK":
		return MembershipEU
	case "CH", "IS", "LI", "NO":
		return MembershipEFTA
	case "AD", "AL", "GB", "GI", "MC", "MD", "ME", "MK", "RS", "SM", "VA":
		return MembershipOther
	default:
		return MembershipNone
	}
}

// SEPA reports SEPA membership like PHP's iban_country_is_sepa.
func (c Country) SEPA() bool { return c.Membership() != MembershipNone }

// IsEUMember reports EU membership like PHP's iban_country_is_eu_member.
func (c Country) IsEUMember() bool { return c.Membership() == MembershipEU }

func (c Country) matchesBBAN(bban string) bool {
	offset := 0
	for _, part := range c.data().elements {
		if part.width > len(bban)-offset {
			return false
		}
		for i := range part.width {
			b := bban[offset+i]
			switch part.kind {
			case 'n':
				if !isDigit(b) {
					return false
				}
			case 'a':
				if !isLetter(b) {
					return false
				}
			case 'c':
				if !isLetter(b) && !isDigit(b) {
					return false
				}
			}
		}
		offset += part.width
	}
	return offset == len(bban)
}
