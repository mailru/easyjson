package easyjson

import (
	jlexer "github.com/mailru/easyjson/jlexer"
	"github.com/mailru/easyjson/jwriter"
)

// UnknownFieldsProxy implemets UnknownsUnmarshaler and UnknownsMarshaler
// use it as embedded field in your structure to parse and then serialize unknown struct fields
type UnknownFieldsProxy struct {
	unknownFields map[string][]byte
}

func (s *UnknownFieldsProxy) UnmarshalUnknown(in *jlexer.Lexer, key string) {
	if s.unknownFields == nil {
		s.unknownFields = make(map[string][]byte, 1)
	}
	// Raw returns a slice of the input buffer, which the caller may
	// reuse or modify after unmarshaling, so retain a copy.
	s.unknownFields[key] = append([]byte(nil), in.Raw()...)
}

func (s UnknownFieldsProxy) MarshalUnknowns(out *jwriter.Writer, first bool) {
	for key, val := range s.unknownFields {
		if first {
			first = false
		} else {
			out.RawByte(',')
		}
		out.String(string(key))
		out.RawByte(':')
		out.Raw(val, nil)
	}
}
