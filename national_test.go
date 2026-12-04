package iban

import (
	"errors"
	"testing"
)

func TestNationalDigits(t *testing.T) {
	for account, want := range map[string]string{
		"BE68539007547034": "34", "BE96000000000505": "05",
		"BE00000000000000": "97", "ES9121000418450200051332": "45",
		"FR1420041010050500013M02606": "06", "MC5811222000010123456789030": "30",
		"DJ2100010000000154000100186": "86", "IT60X0542811101000000123456": "X",
		"SM86U0322509800000000270100": "U", "PT50000201231234567890154": "54",
		"ME25505000012345678951": "51", "MK07250120000058984": "84",
		"RS35260005601001611379": "79", "SI56191000000123438": "38",
		"TL380080012345678910157": "57", "PT50000000000000000009798": "98",
		"PT50000000000000000006597": "97", "NO9386011117940": "7",
	} {
		got, err := nationalDigits(account[:2], account[4:])
		if got != want || err != nil {
			t.Errorf("nationalDigits(%s) = %q, %v; want %q", account, got, err, want)
		}
	}
	for account, want := range map[string]error{
		"NO0012340017949":          ErrNationalChecksumUnsupported,
		"NO0012340017941":          ErrNationalChecksumUnsupported,
		"NO0000000200000":          ErrInvalidNationalChecksum,
		"NL91ABNA0417164300":       ErrNationalChecksumUnsupported,
		"SK3112000000198742637541": ErrNationalChecksumUnsupported,
		"MK072501A0000058984":      ErrNationalChecksumUnsupported,
	} {
		_, err := nationalDigits(account[:2], account[4:])
		if !errors.Is(err, want) {
			t.Errorf("nationalDigits(%s) error = %v; want %v", account, err, want)
		}
	}
}

func TestVerificationOnlyNationalChecksums(t *testing.T) {
	for account, want := range map[string]NationalChecksumStatus{
		"NL91ABNA0417164300":       NationalChecksumValid,
		"NL69INGB0123456789":       NationalChecksumValid,
		"NL77PSTB0000054321":       NationalChecksumUnsupported,
		"NL00ABNA0417164301":       NationalChecksumInvalid,
		"SK3112000000198742637541": NationalChecksumValid,
		"SK0012000000188742637541": NationalChecksumInvalid,
	} {
		if got := verificationOnlyStatus(account[:2], account[4:]); got != want {
			t.Errorf("verificationOnlyStatus(%s) = %v; want %v", account, got, want)
		}
	}
}

func TestNationalRulesThroughPublicAPI(t *testing.T) {
	examples := []string{
		"BE68539007547034", "ES9121000418450200051332", "FR1420041010050500013M02606",
		"MC5811222000010123456789030", "DJ2100010000000154000100186", "IT60X0542811101000000123456",
		"SM86U0322509800000000270100", "PT50000201231234567890154", "ME25505000012345678951",
		"MK07250120000058984", "RS35260005601001611379", "SI56191000000123438",
		"TL380080012345678910157", "NO9386011117947", "NL91ABNA0417164300",
		"SK3112000000198742637541",
	}
	for _, example := range examples {
		t.Run(example[:2], func(t *testing.T) {
			raw := example[:2] + "00" + example[4:]
			status, err := VerifyNationalChecksum(raw)
			if err != nil || status != NationalChecksumValid {
				t.Fatalf("national verification = %v, %v", status, err)
			}
			repaired, err := SetNationalChecksum(raw)
			switch example[:2] {
			case "NL", "SK":
				if !errors.Is(err, ErrNationalChecksumUnsupported) {
					t.Fatalf("verification-only example repair error = %v", err)
				}
			default:
				if err != nil || !VerifyStrict(repaired) || repaired[4:] != example[4:] {
					t.Fatalf("repair failed, returned invalid digits, or changed the BBAN: %v", err)
				}
			}
		})
	}
}
