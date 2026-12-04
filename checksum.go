package iban

import "strings"

// ChecksumStringReplace replaces uppercase letters with decimal values like PHP's
// iban_checksum_string_replace. For example, "BE68" becomes "111468".
func ChecksumStringReplace(s string) string {
	var out strings.Builder
	for i := range len(s) {
		b := s[i]
		if isLetter(b) {
			n := b - 'A' + 10
			out.WriteByte('0' + n/10)
			out.WriteByte('0' + n%10)
		} else {
			out.WriteByte(b)
		}
	}
	return out.String()
}

// Mod97 returns the decimal remainder like PHP's iban_mod97_10_checksum.
// For example, Mod97("100") returns 3 and nil.
func Mod97(digits string) (int, error) {
	if len(digits) > MaxInputBytes {
		return 0, ErrInvalidLength
	}
	if digits == "" {
		return 0, ErrInvalidFormat
	}
	remainder := 0
	for i := range len(digits) {
		if !isDigit(digits[i]) {
			return 0, ErrInvalidFormat
		}
		remainder = (remainder*10 + int(digits[i]-'0')) % 97
	}
	return remainder, nil
}

// IsMod97One reports whether the remainder is one like PHP's iban_mod97_10.
// For example, IsMod97One("98") returns true.
func IsMod97One(digits string) bool {
	remainder, err := Mod97(digits)
	return err == nil && remainder == 1
}

// VerifyChecksum tests the international check digits like PHP's iban_verify_checksum.
// For example, VerifyChecksum("BE68539007547034") returns true.
func VerifyChecksum(s string) bool {
	if len(s) > MaxInputBytes {
		return false
	}
	machine := ToMachineFormat(s)
	return checkHeader(machine) == nil && validChecksum(machine)
}

func validChecksum(machine string) bool {
	if !isDigit(machine[2]) || !isDigit(machine[3]) {
		return false
	}
	pair := machine[2:4]
	return "02" <= pair && pair <= "98" &&
		IsMod97One(ChecksumStringReplace(machine[4:]+machine[:4]))
}

func checkHeader(machine string) error {
	if len(machine) < 5 || len(machine) > 34 {
		return ErrInvalidLength
	}
	if !isLetter(machine[0]) || !isLetter(machine[1]) {
		return ErrInvalidFormat
	}
	return nil
}

// FindChecksum calculates international check digits like PHP's iban_find_checksum.
// For example, FindChecksum("BE00539007547034") returns "68" and nil.
func FindChecksum(s string) (string, error) {
	machine, err := checksumInput(s)
	if err != nil {
		return "", err
	}
	return computedChecksum(machine), nil
}

// SetChecksum returns an electronic IBAN with new check digits like PHP's iban_set_checksum.
// For example, SetChecksum("BE00539007547034") returns "BE68539007547034" and nil.
func SetChecksum(s string) (string, error) {
	machine, err := checksumInput(s)
	if err != nil {
		return "", err
	}
	return replaceChecksum(machine), nil
}

func checksumInput(s string) (string, error) {
	if len(s) > MaxInputBytes {
		return "", ErrInvalidLength
	}
	machine := ToMachineFormat(s)
	return machine, checkHeader(machine)
}

func replaceChecksum(machine string) string {
	return machine[:2] + computedChecksum(machine) + machine[4:]
}

func computedChecksum(machine string) string {
	remainder, _ := Mod97(ChecksumStringReplace(machine[4:] + machine[:2] + "00"))
	return decimalPair(98 - remainder)
}
