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
// Group 1 and group 2: the hours and minutes of the UTC offset.
var xsTimeOutputPattern = regexp.MustCompile(`^(?:(?:[01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](?:\.[0-9]+)?|24:00:00(?:\.0+)?)(?:([+-])([0-9]{2}):([0-9]{2}))?$`)

// checkXSTimeOutput fails the test if out is not a valid xs:time value.
func checkXSTimeOutput(tb testing.TB, out string) {
	tb.Helper()

	m := xsTimeOutputPattern.FindStringSubmatch(out)
	if m == nil {
		tb.Errorf("output %q is not a valid xs:time value", out)
		return
	}
	if m[1] != "" {
		hours, _ := strconv.Atoi(m[2])
		minutes, _ := strconv.Atoi(m[3])
		if minutes > 59 || hours > 14 || (hours == 14 && minutes != 0) {
			tb.Errorf("output %q has a UTC offset that is out of range", out)
		}
	}
}

func TestXSTimeOutputPattern(t *testing.T) {
	valid := []string{"24:00:00", "24:00:00.000", "24:00:00-05:00", "10:51:23", "10:51:23.50", "10:51:23+14:00", "00:00:00-14:00", "01:51:23.1234567891"}
	for _, v := range valid {
		checkXSTimeOutput(t, v)
	}

	invalid := []string{"24:00:01", "24:00:00.001", "10:51:23Z", "10:51:23-0400", "10:51:23+15:00", "10:51:23+14:30", "1:51:23", "10:51:23.", "10:51:23,5", " 10:51:23", "25:00:00", "10:60:00", ""}
	for _, v := range invalid {
		m := xsTimeOutputPattern.FindStringSubmatch(v)
		bad := m == nil
		if m != nil && m[1] != "" {
			hours, _ := strconv.Atoi(m[2])
			minutes, _ := strconv.Atoi(m[3])
			bad = minutes > 59 || hours > 14 || (hours == 14 && minutes != 0)
		}
		require.True(t, bad, v)
	}
}

// FuzzISOTimeOutput checks that every value that ISOTime reads is written in a
// form that is valid for xs:time.
func FuzzISOTimeOutput(f *testing.F) {
	for _, s := range []string{"24:00:00", "24:00:00Z", "10:51:23", "10:51:23-0400", "10:51:23.5", "1:51:23", "10:51:23,5", "24:00:00,0", "", "bad"} {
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
	})
}
