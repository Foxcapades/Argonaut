package argo

import (
	"fmt"
	"reflect"
)

// Convert once at build time, including named function types. The parser can
// keep calling its typed callbacks without reflection.
func buildCallback[T any](cb any, errs MultiError) func(T) {
	if cb == nil {
		return nil
	}

	value := reflect.ValueOf(cb)
	withArg := reflect.TypeOf((func(T))(nil))
	noArg := reflect.TypeOf((func())(nil))
	switch {
	case value.CanConvert(withArg):
		return value.Convert(withArg).Interface().(func(T))
	case value.CanConvert(noArg):
		fn := value.Convert(noArg).Interface().(func())
		if fn != nil {
			return func(T) { fn() }
		}
	default:
		errs.AppendError(fmt.Errorf("invalid callback %T: expected func() or %s", cb, withArg))
	}
	return nil
}
