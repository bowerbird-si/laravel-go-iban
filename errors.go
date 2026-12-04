package iban

import "errors"

var (
	// ErrInvalidLength indicates input outside the permitted length, such as a four-byte IBAN.
	ErrInvalidLength = errors.New("invalid IBAN input length")
	// ErrInvalidFormat indicates invalid input form, such as lowercase in strict mode.
	ErrInvalidFormat = errors.New("invalid IBAN input format")
)

var (
	// ErrUnknownCountry indicates an unregistered prefix, such as ZZ.
	ErrUnknownCountry = errors.New("unsupported IBAN country")
	// ErrInvalidStructure indicates a layout mismatch, such as a letter in a Belgian BBAN.
	ErrInvalidStructure = errors.New("invalid IBAN structure")
	// ErrInvalidChecksum indicates bad international check digits, including the pair 00.
	ErrInvalidChecksum = errors.New("invalid IBAN check digits")
)
