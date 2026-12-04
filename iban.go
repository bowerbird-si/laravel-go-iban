package iban

import "strings"

// IBAN holds a validated, comparable electronic IBAN, replacing the PHP IBAN wrapper.
// For example, Parse("BE68 5390 0754 7034") produces a value whose String is "BE68539007547034".
type IBAN struct{ machine string }

// Parse validates a normalized IBAN like PHP's verify_iban and returns its electronic value.
func Parse(s string) (IBAN, error) { return parse(s, false) }

// ParseStrict validates an electronic IBAN like PHP's verify_iban with machine-format-only enabled.
func ParseStrict(s string) (IBAN, error) { return parse(s, true) }

// Verify reports whether a normalized IBAN passes PHP's verify_iban checks as implemented by Parse.
func Verify(s string) bool {
	_, err := Parse(s)
	return err == nil
}

// VerifyStrict reports whether an electronic IBAN passes ParseStrict.
func VerifyStrict(s string) bool {
	_, err := validatedMachine(s, true)
	return err == nil
}

func parse(s string, strict bool) (IBAN, error) {
	machine, err := validatedMachine(s, strict)
	if err != nil {
		return IBAN{}, err
	}
	if strict {
		machine = strings.Clone(machine)
	}
	return IBAN{machine}, nil
}

func validatedMachine(s string, strict bool) (string, error) {
	machine, _, err := structured(s, strict)
	if err != nil {
		return "", err
	}
	if !validChecksum(machine) {
		return "", ErrInvalidChecksum
	}
	return machine, nil
}

func structured(s string, strict bool) (string, Country, error) {
	if len(s) > MaxInputBytes {
		return "", Country{}, ErrInvalidLength
	}
	if strict {
		for i := range len(s) {
			if !isLetter(s[i]) && !isDigit(s[i]) {
				return "", Country{}, ErrInvalidFormat
			}
		}
	} else {
		s = ToMachineFormat(s)
	}
	if err := checkHeader(s); err != nil {
		return "", Country{}, err
	}
	country, found := LookupCountry(s[:2])
	if !found {
		return "", Country{}, ErrUnknownCountry
	}
	if len(s) != country.IBANLength() {
		return "", Country{}, ErrInvalidLength
	}
	if !isDigit(s[2]) || !isDigit(s[3]) || !country.matchesBBAN(s[4:]) {
		return "", Country{}, ErrInvalidStructure
	}
	return s, country, nil
}

// IsZero reports whether the value is empty, as with var i IBAN.
func (i IBAN) IsZero() bool { return i.machine == "" }

// String returns the electronic form, such as "BE68539007547034".
func (i IBAN) String() string { return i.machine }

// Machine returns the electronic form like PHP's iban_to_machine_format.
func (i IBAN) Machine() string { return i.machine }

// Human returns paper format like PHP's iban_to_human_format, such as "BE68 5390 0754 7034".
func (i IBAN) Human() string { return groupFour(i.machine) }

// Obfuscated returns masked paper format like PHP's iban_to_obfuscated_format,
// such as "BE** **** **** 7034".
func (i IBAN) Obfuscated() string { return obfuscate(i.machine) }

// Country returns the registered country, such as Belgium for "BE68539007547034".
func (i IBAN) Country() Country {
	country, _ := LookupCountry(i.CountryCode())
	return country
}

// WithChecksum returns a value with recomputed check digits like PHP's iban_set_checksum.
func (i IBAN) WithChecksum() (IBAN, error) {
	if i.IsZero() {
		return IBAN{}, ErrInvalidLength
	}
	return IBAN{replaceChecksum(i.machine)}, nil
}

// Version is the version of this module.
const Version = "0.1.0"
