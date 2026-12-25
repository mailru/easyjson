package easyjson

import (
	"testing"

	"github.com/mailru/easyjson/jlexer"
)

func TestRawMessageUnmarshalCopiesInput(t *testing.T) {
	data := []byte(`{"a":1}`)
	var v RawMessage
	if err := Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	data[2] = 'b'
	if string(v) != `{"a":1}` {
		t.Errorf("RawMessage changed with the input buffer: got %s, want %s", v, `{"a":1}`)
	}
}

func TestUnknownFieldsProxyCopiesInput(t *testing.T) {
	type T struct {
		UnknownFieldsProxy
	}
	data := []byte(`{"a":1}`)
	var v T
	// Generated code calls UnmarshalUnknown for fields it does not know;
	// exercise the proxy the same way through a lexer over data.
	l := &jlexer.Lexer{Data: data}
	v.UnmarshalUnknown(l, "a")
	data[2] = 'b'
	if got := string(v.unknownFields["a"]); got != `{"a":1}` {
		t.Errorf("unknown field changed with the input buffer: got %s, want %s", got, `{"a":1}`)
	}
}
