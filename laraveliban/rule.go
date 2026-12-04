// Package laraveliban integrates IBAN validation and formatting with Laravel for Go.
package laraveliban

import (
	"context"
	"errors"
	"reflect"

	"github.com/bowerbird-si/laravel-go-iban"
	"go.laravel.com/validation"
)

const defaultMessage = "The :attribute must be a valid IBAN."

// Rule validates an IBAN value or text, with optional country and national filters.
type Rule struct {
	countries                                        map[string]struct{}
	message                                          string
	strict, sepa, eu, checkNational, requireNational bool
}

// RuleOption configures NewRule, for example with SEPAOnly().
type RuleOption interface{ apply(*Rule) error }

type ruleOption func(*Rule) error

func (option ruleOption) apply(rule *Rule) error { return option(rule) }

// NewRule builds an immutable validation rule. With no options it uses relaxed parsing.
func NewRule(options ...RuleOption) (Rule, error) {
	rule := Rule{}
	for _, option := range options {
		if option == nil {
			return Rule{}, errors.New("nil IBAN rule option")
		}
		if err := option.apply(&rule); err != nil {
			return Rule{}, err
		}
	}
	return rule, nil
}

// MachineFormatOnly requires strict electronic form, such as "BE68539007547034".
func MachineFormatOnly() RuleOption {
	return ruleOption(func(rule *Rule) error { rule.strict = true; return nil })
}

// Countries restricts the rule to a set of registered country codes, such as "BE" and "NL".
// Multiple Countries options intersect their sets.
func Countries(codes ...string) RuleOption {
	captured := append([]string(nil), codes...)
	return ruleOption(func(rule *Rule) error {
		if len(captured) == 0 {
			return errors.New("IBAN country filter requires at least one code")
		}
		allowed := make(map[string]struct{}, len(captured))
		for _, code := range captured {
			country, found := iban.LookupCountry(code)
			if !found {
				return iban.ErrUnknownCountry
			}
			code = country.Code()
			if _, found := rule.countries[code]; rule.countries == nil || found {
				allowed[code] = struct{}{}
			}
		}
		rule.countries = allowed
		return nil
	})
}

// SEPAOnly requires a SEPA country, such as Belgium.
func SEPAOnly() RuleOption {
	return ruleOption(func(rule *Rule) error { rule.sepa = true; return nil })
}

// EUMemberOnly requires an EU member, such as Belgium.
func EUMemberOnly() RuleOption {
	return ruleOption(func(rule *Rule) error { rule.eu = true; return nil })
}

// VerifyNationalChecksum requires applicable national rules to pass.
// Dutch accounts may fail the legacy eleven-test despite being issued since July 2020.
func VerifyNationalChecksum() RuleOption {
	return ruleOption(func(rule *Rule) error { rule.checkNational = true; return nil })
}

// RequireNationalChecksum requires an applicable national rule to pass.
// Dutch accounts may fail the legacy eleven-test despite being issued since July 2020.
func RequireNationalChecksum() RuleOption {
	return ruleOption(func(rule *Rule) error { rule.requireNational = true; return nil })
}

// Message overrides the failure message, such as "Check the :attribute.".
func Message(template string) RuleOption {
	return ruleOption(func(rule *Rule) error {
		if template == "" {
			return errors.New("IBAN rule message is empty")
		}
		rule.message = template
		return nil
	})
}

var _ validation.Rule = Rule{}

// Validate runs the rule against Laravel's submitted or bound field value.
func (rule Rule) Validate(_ context.Context, field validation.Field) error {
	if rule.accepts(field.Value) {
		return nil
	}
	message := rule.message
	if message == "" {
		message = defaultMessage
	}
	return &validation.Failure{Rule: "iban", Message: message}
}

func (rule Rule) accepts(value any) bool {
	parsed, ok := value.(iban.IBAN)
	if !ok {
		ref := reflect.ValueOf(value)
		if ref.Kind() != reflect.String {
			return false
		}
		parse := iban.Parse
		if rule.strict {
			parse = iban.ParseStrict
		}
		var err error
		parsed, err = parse(ref.String())
		if err != nil {
			return false
		}
	}
	if parsed.IsZero() {
		return false
	}
	country := parsed.Country()
	if _, ok := rule.countries[country.Code()]; rule.countries != nil && !ok {
		return false
	}
	if rule.sepa && !country.SEPA() || rule.eu && !country.IsEUMember() {
		return false
	}
	if rule.checkNational || rule.requireNational {
		status := parsed.VerifyNationalChecksum()
		return status == iban.NationalChecksumValid ||
			!rule.requireNational && status == iban.NationalChecksumUnsupported
	}
	return true
}
