package iban

import "strings"

// MaxInputBytes bounds input to validation, checksum, extraction and suggestion helpers.
const MaxInputBytes = 1024

func isLetter(b byte) bool { return 'A' <= b && b <= 'Z' }
func isDigit(b byte) bool  { return '0' <= b && b <= '9' }

func upperASCII(b byte) byte {
	if 'a' <= b && b <= 'z' {
		return b - 'a' + 'A'
	}
	return b
}

// ToMachineFormat normalizes an IBAN like PHP's iban_to_machine_format.
// For example, "iban: be68 5390 0754 7034" becomes "BE68539007547034".
func ToMachineFormat(s string) string {
	s = strings.TrimLeft(s, " \t\n\r\v\x00")
	for _, tag := range []string{"IIBAN", "IBAN"} {
		if len(s) < len(tag) {
			continue
		}
		match := true
		for i := range len(tag) {
			if upperASCII(s[i]) != tag[i] {
				match = false
				break
			}
		}
		if match {
			s = s[len(tag):]
			break
		}
	}
	var out strings.Builder
	out.Grow(min(len(s), 34))
	for i := range len(s) {
		b := upperASCII(s[i])
		if isLetter(b) || isDigit(b) {
			out.WriteByte(b)
		}
	}
	return out.String()
}

// ToHumanFormat normalizes and groups an IBAN like PHP's iban_to_human_format.
// For example, "BE68539007547034" becomes "BE68 5390 0754 7034".
func ToHumanFormat(s string) string {
	return groupFour(ToMachineFormat(s))
}

func groupFour(s string) string {
	if len(s) <= 4 {
		return s
	}
	var out strings.Builder
	for len(s) > 4 {
		out.WriteString(s[:4])
		out.WriteByte(' ')
		s = s[4:]
	}
	out.WriteString(s)
	return out.String()
}

// ToObfuscatedFormat masks an IBAN like PHP's iban_to_obfuscated_format.
// For example, "BE68539007547034" becomes "BE** **** **** 7034".
func ToObfuscatedFormat(s string) (string, error) {
	if len(s) > MaxInputBytes {
		return "", ErrInvalidLength
	}
	machine := ToMachineFormat(s)
	if len(machine) < 6 {
		return "", ErrInvalidLength
	}
	return obfuscate(machine), nil
}

func obfuscate(s string) string {
	if len(s) < 6 {
		return ""
	}
	return groupFour(s[:2] + strings.Repeat("*", len(s)-6) + s[len(s)-4:])
}
