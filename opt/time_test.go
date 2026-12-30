package opt

import (
	"testing"
	"time"

	"github.com/mailru/easyjson/jlexer"
	"github.com/mailru/easyjson/jwriter"
)

func TestTime(t *testing.T) {
	sample := time.Date(2020, 6, 15, 12, 30, 45, 0, time.UTC)
	deflt := time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC)

	var undef Time
	if undef.IsDefined() {
		t.Errorf("zero Time should not be defined")
	}
	if !undef.IsZero() {
		t.Errorf("undefined Time should report IsZero() == true")
	}
	if got := undef.Get(deflt); !got.Equal(deflt) {
		t.Errorf("undef.Get() = %v; want %v", got, deflt)
	}
	if got := undef.String(); got != "<undefined>" {
		t.Errorf("undef.String() = %q; want %q", got, "<undefined>")
	}

	zeroDefined := OTime(time.Time{})
	if !zeroDefined.IsDefined() {
		t.Errorf("OTime(zero) should be defined")
	}
	if !zeroDefined.IsZero() {
		t.Errorf("OTime(zero) should report IsZero() == true")
	}
	if got := zeroDefined.Get(deflt); !got.IsZero() {
		t.Errorf("OTime(zero).Get() = %v; want zero time", got)
	}

	defined := OTime(sample)
	if !defined.IsDefined() {
		t.Errorf("OTime(sample) should be defined")
	}
	if defined.IsZero() {
		t.Errorf("OTime(sample) should report IsZero() == false")
	}
	if got := defined.Get(deflt); !got.Equal(sample) {
		t.Errorf("defined.Get() = %v; want %v", got, sample)
	}
	if got := defined.String(); got != sample.String() {
		t.Errorf("defined.String() = %q; want %q", got, sample.String())
	}
}

func TestTimeJSONRoundTrip(t *testing.T) {
	sample := time.Date(2020, 6, 15, 12, 30, 45, 123000000, time.UTC)

	tests := []struct {
		name string
		val  Time
		want string
	}{
		{name: "undefined", val: Time{}, want: "null"},
		{name: "zero_defined", val: OTime(time.Time{}), want: `"0001-01-01T00:00:00Z"`},
		{name: "defined", val: OTime(sample), want: `"2020-06-15T12:30:45.123Z"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.val.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON() error: %v", err)
			}
			if string(data) != tc.want {
				t.Fatalf("MarshalJSON() = %s; want %s", data, tc.want)
			}

			var got Time
			if err := got.UnmarshalJSON(data); err != nil {
				t.Fatalf("UnmarshalJSON() error: %v", err)
			}
			if got.Defined != tc.val.Defined || !got.V.Equal(tc.val.V) {
				t.Fatalf("UnmarshalJSON() = %+v; want %+v", got, tc.val)
			}

			var w jwriter.Writer
			tc.val.MarshalEasyJSON(&w)
			easyData, err := w.BuildBytes()
			if err != nil {
				t.Fatalf("MarshalEasyJSON() error: %v", err)
			}
			if string(easyData) != tc.want {
				t.Fatalf("MarshalEasyJSON() = %s; want %s", easyData, tc.want)
			}

			l := jlexer.Lexer{Data: easyData}
			gotEasy := OTime(sample) // verify null resets pre-existing value
			gotEasy.UnmarshalEasyJSON(&l)
			if err := l.Error(); err != nil {
				t.Fatalf("UnmarshalEasyJSON() error: %v", err)
			}
			if gotEasy.Defined != tc.val.Defined || !gotEasy.V.Equal(tc.val.V) {
				t.Fatalf("UnmarshalEasyJSON() = %+v; want %+v", gotEasy, tc.val)
			}
		})
	}
}

func TestTimeUnmarshalErrors(t *testing.T) {
	for _, input := range []string{`"not-a-time"`, `123`, `""`, `{`} {
		var v Time
		if err := v.UnmarshalJSON([]byte(input)); err == nil {
			t.Errorf("UnmarshalJSON(%s) expected error, got nil", input)
		}
		if v.Defined {
			t.Errorf("UnmarshalJSON(%s) should leave Defined == false", input)
		}
	}
}

func TestTimeCustomFormat(t *testing.T) {
	defer func(format string) { TimeFormat = format }(TimeFormat)

	tests := []struct {
		name   string
		format string
		val    time.Time
		want   string
	}{
		{"date_time", "2006-01-02 15:04:05", time.Date(2020, 6, 15, 12, 30, 45, 0, time.UTC), `"2020-06-15 12:30:45"`},
		{"date", "2006-01-02", time.Date(2020, 6, 15, 0, 0, 0, 0, time.UTC), `"2020-06-15"`},
		{"escaped", `2006"01"02`, time.Date(2020, 6, 15, 0, 0, 0, 0, time.UTC), `"2020\"06\"15"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			TimeFormat = tc.format

			data, err := OTime(tc.val).MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON() error: %v", err)
			}
			if string(data) != tc.want {
				t.Fatalf("MarshalJSON() = %s; want %s", data, tc.want)
			}

			var got Time
			if err := got.UnmarshalJSON(data); err != nil {
				t.Fatalf("UnmarshalJSON() error: %v", err)
			}
			if !got.Defined || !got.V.Equal(tc.val) {
				t.Fatalf("UnmarshalJSON() = %+v; want %v", got, tc.val)
			}

			// null doesn't depend on the format.
			if err := got.UnmarshalJSON([]byte("null")); err != nil || got.Defined {
				t.Fatalf("UnmarshalJSON(null) = %+v, %v; want undefined", got, err)
			}
			if data, err := got.MarshalJSON(); err != nil || string(data) != "null" {
				t.Fatalf("MarshalJSON() = %s, %v; want null", data, err)
			}

			// Input in any other format is rejected, including the default one.
			for _, input := range []string{`"2020-06-15T12:30:45Z"`, `"not-a-time"`, `123`, `""`} {
				var v Time
				if err := v.UnmarshalJSON([]byte(input)); err == nil {
					t.Errorf("UnmarshalJSON(%s) expected error, got nil", input)
				}
				if v.Defined {
					t.Errorf("UnmarshalJSON(%s) should leave Defined == false", input)
				}
			}
		})
	}
}
