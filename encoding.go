package iban

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
)

// MarshalText encodes the electronic form, such as "BE68539007547034".
func (i IBAN) MarshalText() ([]byte, error) { return []byte(i.machine), nil }

// UnmarshalText parses text, with empty text representing the zero value.
func (i *IBAN) UnmarshalText(text []byte) error {
	if len(text) > MaxInputBytes {
		return ErrInvalidLength
	}
	return i.decodeText(string(text))
}

func (i *IBAN) decodeText(text string) error {
	if text == "" {
		*i = IBAN{}
		return nil
	}
	parsed, err := Parse(text)
	if err == nil {
		*i = parsed
	}
	return err
}

// MarshalJSON encodes the electronic form as a JSON string.
func (i IBAN) MarshalJSON() ([]byte, error) { return json.Marshal(i.machine) }

// UnmarshalJSON parses a JSON string or resets to zero on JSON null.
func (i *IBAN) UnmarshalJSON(data []byte) error {
	// An escape can take six wire bytes per decoded byte, plus the quotes.
	data = bytes.Trim(data, " \t\n\r")
	if len(data) > 6*MaxInputBytes+2 && data[0] == '"' {
		return ErrInvalidLength
	}
	if len(data) == 0 || data[0] != '"' && !bytes.Equal(data, []byte("null")) {
		return ErrInvalidFormat
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return ErrInvalidFormat
	}
	return i.decodeText(text)
}

// Value returns the electronic form for SQL, or NULL for a zero IBAN.
func (i IBAN) Value() (driver.Value, error) {
	if i.IsZero() {
		return nil, nil
	}
	return i.machine, nil
}

// Scan parses SQL text or bytes, with NULL representing the zero value.
func (i *IBAN) Scan(src any) error {
	switch value := src.(type) {
	case nil:
		return i.decodeText("")
	case string:
		return i.decodeText(value)
	case []byte:
		return i.UnmarshalText(value)
	default:
		return ErrInvalidFormat
	}
}
