package prototool

import (
	"reflect"
	"time"

	"google.golang.org/protobuf/types/known/durationpb"
)

// NotNil ensures that the memory that the field pointer is pointing to is not nil.
// field must be a valid pointer. It's target is checked for nil-ness and populated if it's nil.
func NotNil(field any) {
	v := reflect.ValueOf(field)
	vValue := v.Elem() // follow the pointer
	if !vValue.IsNil() {
		return
	}
	vValue.Set(reflect.New(vValue.Type().Elem()))
}

func Duration(d **durationpb.Duration, defaultValue time.Duration) {
	if *d == nil {
		*d = durationpb.New(defaultValue)
	}
}

func String(s *string, defaultValue string) {
	if *s == "" {
		*s = defaultValue
	}
}

func StringPtr(s **string, defaultValue string) {
	if *s == nil {
		*s = &defaultValue
	}
}

func StringSlice(s *[]string, defaultValue []string) {
	if len(*s) == 0 {
		*s = defaultValue
	}
}

func Float64(s *float64, defaultValue float64) {
	if *s == 0 {
		*s = defaultValue
	}
}

func Uint32(d *uint32, defaultValue uint32) {
	if *d == 0 {
		*d = defaultValue
	}
}

func Uint64(d *uint64, defaultValue uint64) {
	if *d == 0 {
		*d = defaultValue
	}
}

func BoolPtr(b **bool, defaultValue bool) {
	if *b == nil {
		*b = &defaultValue
	}
}
