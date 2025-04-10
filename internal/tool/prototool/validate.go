package prototool

import (
	"github.com/bufbuild/protovalidate-go"
	"google.golang.org/protobuf/proto"
)

type NopValidator struct{}

func (NopValidator) Validate(proto.Message, ...protovalidate.ValidationOption) error {
	return nil
}
