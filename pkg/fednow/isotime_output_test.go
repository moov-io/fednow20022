package fednow_test

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/moov-io/fednow20022/pkg/fednow"

	"github.com/stretchr/testify/require"
)

// xsTimeOutputPattern is the lexical form of xs:time in XML Schema, without the
// "Z" form and without the "+hhmm" form of a UTC offset. ISOTime does not write
// these two forms. Hour 24 is allowed only as 24:00:00 with a fraction of zero.
// Group 1: the sign of the UTC offset. Group 2 and group 3: the hours and minutes of the UTC offset.
var xsTimeOutputPattern = regexp.MustCompile(`^(?:(?:[01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](?:\.[0-9]+)?|24:00:00(?:\.0+)?)(?:([+-])([0-9]{2}):([0-9]{2}))?$`)

// isXSTimeOutput reports whether out is a valid xs:time value in the forms that
// ISOTime writes.
func isXSTimeOutput(out string) bool {
	m := xsTimeOutputPattern.FindStringSubmatch(out)
	if m == nil {
		return false
	}
	if m[1] != "" {
		hours, _ := strconv.Atoi(m[2])
		minutes, _ := strconv.Atoi(m[3])
		if minutes > 59 || hours > 14 || (hours == 14 && minutes != 0) {
			return false
		}
	}
	return true
}

// checkXSTimeOutput fails the test if out is not a valid xs:time value.
func checkXSTimeOutput(tb testing.TB, out string) {
	tb.Helper()

	if !isXSTimeOutput(out) {
		tb.Errorf("output %q is not a valid xs:time value", out)
	}
}

func TestXSTimeOutputPattern(t *testing.T) {
	valid := []string{"24:00:00", "24:00:00.000", "24:00:00-05:00", "10:51:23", "10:51:23.50", "10:51:23+14:00", "00:00:00-14:00", "01:51:23.1234567891"}
	for _, v := range valid {
		require.True(t, isXSTimeOutput(v), v)
	}

	invalid := []string{"24:00:01", "24:00:00.001", "10:51:23Z", "10:51:23-0400", "10:51:23+15:00", "10:51:23+14:30", "1:51:23", "10:51:23.", "10:51:23,5", " 10:51:23", "25:00:00", "10:60:00", ""}
	for _, v := range invalid {
		require.False(t, isXSTimeOutput(v), v)
	}
}

// FuzzISOTimeOutput checks that every value that ISOTime reads is written in a
// form that is valid for xs:time.
func FuzzISOTimeOutput(f *testing.F) {
	for _, s := range []string{"24:00:00", "24:00:00Z", "10:51:23", "10:51:23-0400", "10:51:23.5", "1:51:23", "10:51:23,5", "24:00:00,0", "10:51:23,5-04:00", "1:51:23.5", "", "bad"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var read fednow.ISOTime
		if err := read.UnmarshalText([]byte(s)); err != nil {
			return
		}
		out, err := read.MarshalText()
		require.NoError(t, err)
		checkXSTimeOutput(t, string(out))

		// Reading the output again must succeed
		var again fednow.ISOTime
		require.NoError(t, again.UnmarshalText(out), "output %q of input %q", out, s)

		// Writing the output again must give the same output
		outAgain, err := again.MarshalText()
		require.NoError(t, err)
		require.Equal(t, string(out), string(outAgain), "input %q", s)
	})
}
