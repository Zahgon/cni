package types

import (
	"reflect"
)

type UnmarshallableBool bool

func (b *UnmarshallableBool) UnmarshalText(data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

type UnmarshallableString string

func (s *UnmarshallableString) UnmarshalText(data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

type CommonArgs struct {
	IgnoreUnknown UnmarshallableBool `json:"ignoreunknown,omitempty"`
}

func GetKeyField(keyString string, v reflect.Value) reflect.Value {
	_ = "STUB: not implemented"
	return *new(reflect.Value)
}

type UnmarshalableArgsError struct {
	error
}

func LoadArgs(args string, container interface{}) error { _ = "STUB: not implemented"; return nil }
