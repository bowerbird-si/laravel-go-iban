package iban

// Parts holds the seven components returned by PHP's iban_get_parts.
// The account ends with the BBAN and can include national check digits.
type Parts struct {
	Country, Checksum, BBAN, Bank, Branch, Account, NationalChecksum string
}

func component(s string, start, end int) string {
	if start >= len(s) {
		return ""
	}
	return s[start:min(end, len(s))]
}

func rangePart(bban string, offsets OffsetRange) string {
	if !offsets.Valid || offsets.Stop >= len(bban) {
		return ""
	}
	return bban[offsets.Start : offsets.Stop+1]
}

// ExtractParts extracts components from normalized text like PHP's iban_get_parts.
func ExtractParts(s string) Parts {
	if len(s) > MaxInputBytes {
		return Parts{}
	}
	return IBAN{ToMachineFormat(s)}.Parts()
}

// Parts returns all components like PHP's iban_get_parts.
func (i IBAN) Parts() Parts {
	country := i.Country()
	bban := i.BBAN()
	bank, branch := country.BankIDOffsets(), country.BranchIDOffsets()
	accountAfter := branch
	if !accountAfter.Valid {
		accountAfter = bank
	}
	account := ""
	if accountAfter.Valid {
		account = component(bban, accountAfter.Stop+1, len(bban))
	}
	return Parts{
		Country: i.CountryCode(), Checksum: i.Checksum(), BBAN: bban,
		Bank: rangePart(bban, bank), Branch: rangePart(bban, branch), Account: account,
		NationalChecksum: rangePart(bban, country.NationalChecksumOffsets()),
	}
}

// CountryCode returns the prefix like PHP's iban_get_country_part, such as "BE".
func (i IBAN) CountryCode() string { return component(i.machine, 0, 2) }

// Checksum returns the international check digits like PHP's iban_get_checksum_part.
func (i IBAN) Checksum() string { return component(i.machine, 2, 4) }

// BBAN returns the national part like PHP's iban_get_bban_part.
func (i IBAN) BBAN() string { return component(i.machine, 4, len(i.machine)) }

// Bank returns the bank identifier like PHP's iban_get_bank_part.
func (i IBAN) Bank() string { return rangePart(i.BBAN(), i.Country().BankIDOffsets()) }

// Branch returns the branch identifier like PHP's iban_get_branch_part.
func (i IBAN) Branch() string { return rangePart(i.BBAN(), i.Country().BranchIDOffsets()) }

// Account returns the BBAN after the branch or bank like PHP's iban_get_account_part.
// It includes any trailing national check digits, as in "007547034" for the Belgian example.
func (i IBAN) Account() string { return i.Parts().Account }

// NationalChecksum returns the national check digits like PHP's iban_get_nationalchecksum_part.
func (i IBAN) NationalChecksum() string {
	return rangePart(i.BBAN(), i.Country().NationalChecksumOffsets())
}

// CountryPart extracts the country like PHP's iban_get_country_part, even from a partial IBAN.
func CountryPart(s string) string { return ExtractParts(s).Country }

// ChecksumPart extracts the check digits like PHP's iban_get_checksum_part.
func ChecksumPart(s string) string { return ExtractParts(s).Checksum }

// BBANPart extracts the BBAN like PHP's iban_get_bban_part.
func BBANPart(s string) string { return ExtractParts(s).BBAN }

// BankPart extracts the bank like PHP's iban_get_bank_part.
func BankPart(s string) string { return ExtractParts(s).Bank }

// BranchPart extracts the branch like PHP's iban_get_branch_part.
func BranchPart(s string) string { return ExtractParts(s).Branch }

// AccountPart extracts the account like PHP's iban_get_account_part.
func AccountPart(s string) string { return ExtractParts(s).Account }

// NationalChecksumPart extracts national check digits like PHP's iban_get_nationalchecksum_part.
func NationalChecksumPart(s string) string { return ExtractParts(s).NationalChecksum }
