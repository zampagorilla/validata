package validator

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	ErrRequired      = errors.New("field is required")
	ErrInvalidFormat = errors.New("invalid format")
	ErrOutOfRange    = errors.New("value out of range")
)

type Validator struct {
	rules map[string][]Rule
}

type Rule interface {
	Validate(value interface{}) error
	Name() string
}

type RequiredRule struct{}

func (r RequiredRule) Name() string { return "required" }

func (r RequiredRule) Validate(value interface{}) error {
	if value == nil {
		return ErrRequired
	}

	switch v := value.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return ErrRequired
		}
	case int, int64, float64:
		return nil
	default:
		return nil
	}

	return nil
}

type MinLengthRule struct {
	Min int
}

func (r MinLengthRule) Name() string { return "minlength" }

func (r MinLengthRule) Validate(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return errors.New("value must be string")
	}

	if len(s) < r.Min {
		return fmt.Errorf("minimum length is %d", r.Min)
	}

	return nil
}

type MaxLengthRule struct {
	Max int
}

func (r MaxLengthRule) Name() string { return "maxlength" }

func (r MaxLengthRule) Validate(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return errors.New("value must be string")
	}

	if len(s) > r.Max {
		return fmt.Errorf("maximum length is %d", r.Max)
	}

	return nil
}

type RangeRule struct {
	Min int64
	Max int64
}

func (r RangeRule) Name() string { return "range" }

func (r RangeRule) Validate(value interface{}) error {
	var num int64

	switch v := value.(type) {
	case int:
		num = int64(v)
	case int64:
		num = v
	case float64:
		num = int64(v)
	default:
		return errors.New("value must be numeric")
	}

	if num < r.Min || num > r.Max {
		return fmt.Errorf("value must be between %d and %d", r.Min, r.Max)
	}

	return nil
}

type EmailRule struct{}

func (r EmailRule) Name() string { return "email" }

func (r EmailRule) Validate(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return errors.New("value must be string")
	}

	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	matched, err := regexp.MatchString(pattern, s)
	if err != nil {
		return err
	}

	if !matched {
		return ErrInvalidFormat
	}

	return nil
}

type URLRule struct{}

func (r URLRule) Name() string { return "url" }

func (r URLRule) Validate(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return errors.New("value must be string")
	}

	pattern := `^https?://[a-zA-Z0-9\-._~:/?#\[\]@!$&'()*+,;=]+$`
	matched, err := regexp.MatchString(pattern, s)
	if err != nil {
		return err
	}

	if !matched {
		return ErrInvalidFormat
	}

	return nil
}

type PatternRule struct {
	Pattern string
}

func (r PatternRule) Name() string { return "pattern" }

func (r PatternRule) Validate(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return errors.New("value must be string")
	}

	matched, err := regexp.MatchString(r.Pattern, s)
	if err != nil {
		return err
	}

	if !matched {
		return ErrInvalidFormat
	}

	return nil
}

func NewValidator() *Validator {
	return &Validator{
		rules: make(map[string][]Rule),
	}
}

func (v *Validator) AddRule(field string, rule Rule) {
	v.rules[field] = append(v.rules[field], rule)
}

func (v *Validator) Validate(data map[string]interface{}) map[string]error {
	errors := make(map[string]error)

	for field, rules := range v.rules {
		value, exists := data[field]

		for _, rule := range rules {
			if !exists && rule.Name() == "required" {
				errors[field] = ErrRequired
				break
			}

			if !exists {
				continue
			}

			if err := rule.Validate(value); err != nil {
				errors[field] = err
				break
			}
		}
	}

	return errors
}

func (v *Validator) ValidateField(field string, value interface{}) error {
	rules, exists := v.rules[field]
	if !exists {
		return nil
	}

	for _, rule := range rules {
		if err := rule.Validate(value); err != nil {
			return err
		}
	}

	return nil
}

func (v *Validator) ClearRules(field string) {
	delete(v.rules, field)
}

func (v *Validator) ClearAll() {
	v.rules = make(map[string][]Rule)
}
