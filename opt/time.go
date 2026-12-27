package opt

import (
	"fmt"
	"time"

	"github.com/mailru/easyjson/jlexer"
	"github.com/mailru/easyjson/jwriter"
)

// Time is an optional time.Time type providing optional semantics without using pointers.
type Time struct {
	V       time.Time
	Defined bool
}

// OTime creates an optional Time with a given value.
func OTime(v time.Time) Time {
	return Time{V: v, Defined: true}
}

// Get returns the value or given default in the case the value is undefined.
func (v Time) Get(deflt time.Time) time.Time {
	if !v.Defined {
		return deflt
	}
	return v.V
}

// MarshalEasyJSON does JSON marshaling using easyjson interface.
func (v Time) MarshalEasyJSON(w *jwriter.Writer) {
	if v.Defined {
		w.Raw(v.V.MarshalJSON())
	} else {
		w.RawString("null")
	}
}

// UnmarshalEasyJSON does JSON unmarshaling using easyjson interface.
func (v *Time) UnmarshalEasyJSON(l *jlexer.Lexer) {
	if l.IsNull() {
		l.Skip()
		*v = Time{}
	} else {
		data := l.Raw()
		if l.Ok() {
			l.AddError(v.V.UnmarshalJSON(data))
		}
		v.Defined = l.Ok()
	}
}

// MarshalJSON implements a standard json marshaler interface.
func (v Time) MarshalJSON() ([]byte, error) {
	w := jwriter.Writer{}
	v.MarshalEasyJSON(&w)
	return w.Buffer.BuildBytes(), w.Error
}

// UnmarshalJSON implements a standard json unmarshaler interface.
func (v *Time) UnmarshalJSON(data []byte) error {
	l := jlexer.Lexer{Data: data}
	v.UnmarshalEasyJSON(&l)
	return l.Error()
}

// IsDefined returns whether the value is defined, a function is required so that it can
// be used in an interface.
func (v Time) IsDefined() bool {
	return v.Defined
}

// IsZero returns whether the value is undefined or represents the zero time instant.
func (v Time) IsZero() bool {
	return !v.Defined || v.V.IsZero()
}

// String implements a stringer interface using fmt.Sprint for the value.
func (v Time) String() string {
	if !v.Defined {
		return "<undefined>"
	}
	return fmt.Sprint(v.V)
}
