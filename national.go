package iban

import "errors"

var (
	// ErrInvalidNationalChecksum indicates that a national check digit cannot be computed,
	// for example when the Norwegian weighted remainder is one.
	ErrInvalidNationalChecksum = errors.New("invalid IBAN national check digits")
	// ErrNationalChecksumUnsupported indicates an unavailable calculation,
	// for example FindNationalChecksum on a Dutch account.
	ErrNationalChecksumUnsupported = errors.New("IBAN national check digits are unsupported")
)

// NationalChecksumStatus is the result of PHP's iban_verify_nationalchecksum in Go form.
type NationalChecksumStatus uint8

const (
	// NationalChecksumUnsupported means no applicable rule, as with a Dutch Postbank account.
	NationalChecksumUnsupported NationalChecksumStatus = iota
	// NationalChecksumValid means the rule passed, as for BE68539007547034.
	NationalChecksumValid
	// NationalChecksumInvalid means the rule failed, as for BE68539007547035.
	NationalChecksumInvalid
)

// nationalDigits receives a BBAN already checked against its registered layout.
func nationalDigits(country, bban string) (string, error) {
	switch country {
	case "BE":
		remainder, _ := Mod97(bban[:10])
		if remainder == 0 {
			remainder = 97
		}
		return decimalPair(remainder), nil
	case "ES":
		weights := []int{1, 2, 4, 8, 5, 10, 9, 7, 3, 6}
		left := spanishDigit(weightedSum(bban[:8], weights[2:]))
		right := spanishDigit(weightedSum(bban[10:], weights))
		return string([]byte{left, right}), nil
	case "FR", "MC", "DJ":
		remainder := 0
		for i := range 21 {
			b := bban[i]
			switch {
			case isDigit(b):
				b -= '0'
			case b < 'S':
				b = (b-'A')%9 + 1
			default:
				b = b - 'S' + 2
			}
			remainder = (remainder*10 + int(b)) % 97
		}
		return decimalPair(97 - remainder*100%97), nil
	case "IT", "SM":
		odd := [...]int{1, 0, 5, 7, 9, 13, 15, 17, 19, 21, 2, 4, 18, 20, 11, 3, 6, 8, 12, 14, 16, 10, 22, 25, 24, 23}
		sum := 0
		for i := 1; i < len(bban); i++ {
			b := bban[i]
			if isDigit(b) {
				b -= '0'
			} else {
				b -= 'A'
			}
			if i%2 == 1 {
				sum += odd[b]
			} else {
				sum += int(b)
			}
		}
		return string('A' + rune(sum%26)), nil
	case "PT", "ME", "MK", "RS", "SI", "TL":
		remainder, err := Mod97(bban[:len(bban)-2] + "00")
		if err != nil {
			return "", ErrNationalChecksumUnsupported
		}
		return decimalPair(98 - remainder), nil
	case "NO":
		if bban[4:6] == "00" {
			return "", ErrNationalChecksumUnsupported
		}
		remainder := weightedSum(bban[:10], []int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}) % 11
		if remainder == 1 {
			return "", ErrInvalidNationalChecksum
		}
		return string('0' + rune((11-remainder)%11)), nil
	default:
		return "", ErrNationalChecksumUnsupported
	}
}

func verificationOnlyStatus(country, bban string) NationalChecksumStatus {
	switch country {
	case "NL":
		if bban[4:7] == "000" {
			return NationalChecksumUnsupported
		}
		if weightedSum(bban[4:], []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1})%11 == 0 {
			return NationalChecksumValid
		}
	case "SK":
		if weightedSum(bban[4:10], []int{10, 5, 8, 4, 2, 1})%11 == 0 &&
			weightedSum(bban[10:], []int{6, 3, 7, 9, 10, 5, 8, 4, 2, 1})%11 == 0 {
			return NationalChecksumValid
		}
	default:
		return NationalChecksumUnsupported
	}
	return NationalChecksumInvalid
}

func weightedSum(digits string, weights []int) int {
	sum := 0
	for i, weight := range weights {
		sum += int(digits[i]-'0') * weight
	}
	return sum
}

func spanishDigit(sum int) byte {
	switch digit := 11 - sum%11; digit {
	case 11:
		return '0'
	case 10:
		return '1'
	default:
		return '0' + byte(digit)
	}
}

func decimalPair(n int) string {
	return string([]byte{'0' + byte(n/10), '0' + byte(n%10)})
}

// VerifyNationalChecksum checks national digits like PHP's iban_verify_nationalchecksum.
// For example, "BE68539007547034" returns NationalChecksumValid.
// Dutch accounts are subject to the legacy eleven-test, which some issued accounts fail.
func VerifyNationalChecksum(s string) (NationalChecksumStatus, error) {
	machine, country, err := structured(s, false)
	if err != nil {
		return NationalChecksumUnsupported, err
	}
	return nationalStatus(country, machine[4:]), nil
}

// VerifyNationalChecksum checks national digits without modifying the IBAN.
// Dutch accounts are subject to the legacy eleven-test, which some issued accounts fail.
func (i IBAN) VerifyNationalChecksum() NationalChecksumStatus {
	return nationalStatus(i.Country(), i.BBAN())
}

func nationalStatus(country Country, bban string) NationalChecksumStatus {
	digits, err := nationalDigits(country.Code(), bban)
	switch err {
	case ErrNationalChecksumUnsupported:
		return verificationOnlyStatus(country.Code(), bban)
	case nil:
		if digits == rangePart(bban, country.NationalChecksumOffsets()) {
			return NationalChecksumValid
		}
	}
	return NationalChecksumInvalid
}

// FindNationalChecksum computes national digits like PHP's iban_find_nationalchecksum.
// For example, it returns "34" for "BE68539007547034". The Djiboutian RIB rule
// follows observed PHP behavior.
func FindNationalChecksum(s string) (string, error) {
	machine, country, err := structured(s, false)
	if err != nil {
		return "", err
	}
	return nationalDigits(country.Code(), machine[4:])
}

// SetNationalChecksum repairs both checksums like PHP's iban_set_nationalchecksum.
// For example, it repairs "NO9386011117940" to "NO9386011117947".
func SetNationalChecksum(s string) (string, error) {
	machine, country, err := structured(s, false)
	if err != nil {
		return "", err
	}
	return replaceNationalChecksum(machine, country)
}

// WithNationalChecksum returns a value with recomputed national and international digits.
func (i IBAN) WithNationalChecksum() (IBAN, error) {
	if i.IsZero() {
		return IBAN{}, ErrInvalidLength
	}
	machine, err := replaceNationalChecksum(i.machine, i.Country())
	return IBAN{machine}, err
}

func replaceNationalChecksum(machine string, country Country) (string, error) {
	digits, err := nationalDigits(country.Code(), machine[4:])
	if err != nil {
		return "", err
	}
	offsets := country.NationalChecksumOffsets()
	if !offsets.Valid || offsets.Start < 0 || offsets.Stop >= len(machine)-4 ||
		offsets.Stop-offsets.Start+1 != len(digits) {
		return "", ErrInvalidNationalChecksum
	}
	return replaceChecksum(machine[:4+offsets.Start] + digits + machine[5+offsets.Stop:]), nil
}
