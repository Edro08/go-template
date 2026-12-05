package utils

import (
	"fmt"
	"reflect"
	"strings"

	"go-template/kit/errs"
)

// RequiredCheck pairs a dependency or configuration field name with its value for validation.
type RequiredCheck struct {
	Name  string
	Value any
}

// ValidateRequired ensures every RequiredCheck has a non-empty, non-nil value.
func ValidateRequired(checks ...RequiredCheck) error {
	for _, chk := range checks {
		if isEmptyValue(chk.Value) {
			return fmt.Errorf("%w: %s", errs.ErrMissingValue, chk.Name)
		}
	}
	return nil
}

func isEmptyValue(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.String:
		return strings.TrimSpace(rv.String()) == ""
	case reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
		return rv.IsNil()
	default:
		return false
	}
}
