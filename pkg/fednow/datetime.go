package fednow

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ISODate is a custom type wrapping time.Time
type ISODate time.Time

var (
	defaultDateFormat = "2006-01-02"
)

// MarshalText implements encoding.TextMarshaler. It writes the date as
// YYYY-MM-DD.
func (i ISODate) MarshalText() ([]byte, error) {
	return []byte(time.Time(i).Truncate(time.Second).Format(defaultDateFormat)), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. It reads a date as
// YYYY-MM-DD.
func (i *ISODate) UnmarshalText(text []byte) error {
	tt, err := time.Parse(defaultDateFormat, string(text))
	if err != nil {
		return fmt.Errorf("invalid ISODate format: %v", err)
	}

	*i = ISODate(tt)
	return nil
}

func (i ISODate) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	content, err := i.MarshalText()
	if err != nil {
		return err
	}
	return e.EncodeElement(content, start)
}

func (i *ISODate) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var content string
	if err := d.DecodeElement(&content, &start); err != nil {
		return err
	}
	return i.UnmarshalText([]byte(content))
}

var (
	defaultDateTimeFormat = "2006-01-02T15:04:05-07:00"

	acceptedDateTimeFormats = []string{
		defaultDateTimeFormat,
		"2006-01-02T15:04:05-0700",
		"2006-01-02T15:04:05.000",
		"2006-01-02T15:04:05.00000",
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05.00000Z",
		"2006-01-02T15:04:05.000-07:00",
		"2006-01-02T15:04:05.00000-07:00",
	}
)

type ISODateTime time.Time

// MarshalText implements encoding.TextMarshaler. It writes the date time
// as YYYY-MM-DDThh:mm:ss with the UTC offset, for example
// 2019-03-21T10:36:19-04:00.
func (i ISODateTime) MarshalText() ([]byte, error) {
	return []byte(time.Time(i).Truncate(time.Second).Format(defaultDateTimeFormat)), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. It accepts the same
// formats as UnmarshalXML.
func (i *ISODateTime) UnmarshalText(text []byte) error {
	content := string(text)
	for idx := range acceptedDateTimeFormats {
		tt, err := time.Parse(acceptedDateTimeFormats[idx], content)
		if err == nil {
			*i = ISODateTime(tt)
			return nil
		}
	}
	return fmt.Errorf("ISODateTime has no date time format found for %q", content)
}

func (i ISODateTime) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	content, err := i.MarshalText()
	if err != nil {
		return err
	}
	return e.EncodeElement(content, start)
}

func (i *ISODateTime) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var content string
	if err := d.DecodeElement(&content, &start); err != nil {
		return err
	}

	for idx := range acceptedDateTimeFormats {
		tt, err := time.Parse(acceptedDateTimeFormats[idx], content)
		if err == nil {
			*i = ISODateTime(tt)
			return nil
		}
	}

	return fmt.Errorf("%s (namespace=%s) has no date time format found for %q", start.Name.Local, start.Name.Space, content)
}

var (
	// A fractional second is accepted when the layout has none.
	// A "Z" suffix means UTC.
	acceptedTimeFormats = []string{
		"15:04:05Z07:00",
		"15:04:05Z0700",
		"15:04:05",
	}
)

// isoTimeLayout matches a time in the form h:mm:ss or hh:mm:ss, an optional
// fraction that starts with ".", and an optional UTC offset (Z, +hh:mm, -hh:mm,
// +hhmm or -hhmm). Group 1: the fraction, with the ".". Group 2: the UTC offset.
// It is used to find the fraction and the presence of the UTC offset.
// Go also accepts a comma before fractional seconds, for example "10:51:23,5".
// parseISOTime matches the layout with "." in place of the comma.
// The fallback for a value that does not match is defensive only. The Go layouts
// accept only values that match this layout, with "." or "," before the fraction.
var isoTimeLayout = regexp.MustCompile(`^[0-9]{1,2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z|[+-][0-9]{2}:?[0-9]{2})?$`)

// isoTimeFractionPattern is a fractional second with the leading ".".
var isoTimeFractionPattern = regexp.MustCompile(`^\.[0-9]+$`)

// isoTimeWrittenZonePrefix starts the name of a time.Location that keeps how an
// xs:time value was written. The name has three parts, separated by "|":
// "1" if the hour was 24, "1" if the value had no UTC offset, and the fraction.
const isoTimeWrittenZonePrefix = "isoTime|"

// ISOTime is an xs:time value, for example 10:51:23-04:00. It is a time.Time value,
// so a conversion such as time.Time(v) or fednow.ISOTime(t) works.
// Only the time of day is used. The date part is the zero date.
//
// XML Schema lets an xs:time be 24:00:00 (midnight at the end of the day), have
// fractional seconds, and have no UTC offset. ISOTime keeps these three things
// in the name of the time.Location of the value, and MarshalText writes them again:
//   - "24:00:00" is written as "24:00:00", not as "00:00:00". The time.Time value is 00:00:00
//     on the zero date, so it is equal to a value read from "00:00:00" and before a later time.
//   - A value with no UTC offset is written with no UTC offset.
//   - The fractional seconds are written as they were read.
//
// A "+hhmm" offset is written as "+hh:mm", and "Z" is written as "+00:00".
// The FedNow XSD files define ISOTime as xs:time with no pattern or other facet.
// XML Schema allows 24:00:00, fractional seconds and a missing UTC offset in
// xs:time. XML Schema does not allow the "+hhmm" form of an offset.
// A value that is not read from text is written as hh:mm:ss with its UTC offset.
// The time.Time methods that change the location, such as UTC, Local and In,
// remove this information. MarshalText then writes hh:mm:ss with the UTC offset.
//
// Side effects of keeping this information in the location:
//   - A value that had no UTC offset does not have the UTC location. A comparison
//     with "==" or reflect.DeepEqual against a UTC time.Time can fail.
//   - Zone() returns the name that keeps the information.
//   - String(), and a format that uses MST, show the name that keeps the information.
//   - gob and MarshalBinary keep only the offset. After a gob round trip, a value
//     that had no UTC offset is written with "+00:00".
//
// MarshalText returns an error if it writes a UTC offset outside -14:00 to +14:00.
type ISOTime time.Time

// MarshalText implements encoding.TextMarshaler.
func (i ISOTime) MarshalText() ([]byte, error) {
	t := time.Time(i)

	if w, ok := readISOTimeWritten(t); ok {
		hour := t.Format("15")
		if w.endOfDay {
			hour = "24"
		}
		out := hour + t.Format(":04:05") + w.fraction
		if w.noOffset {
			return []byte(out), nil
		}
		return appendOffset(out, t)
	}
	return appendOffset(t.Truncate(time.Second).Format("15:04:05"), t)
}

// appendOffset adds the UTC offset of t to out.
// XML Schema allows UTC offsets from -14:00 to +14:00. A value that is built in
// code can have an offset outside this range. appendOffset returns an error for it.
func appendOffset(out string, t time.Time) ([]byte, error) {
	if _, offset := t.Zone(); offset > 14*3600 || offset < -14*3600 {
		return nil, fmt.Errorf("ISOTime offset %s is out of range", t.Format("-07:00"))
	}
	return []byte(out + t.Format("-07:00")), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. It accepts the same
// formats as UnmarshalXML.
func (i *ISOTime) UnmarshalText(text []byte) error {
	tt, err := parseISOTime(string(text))
	if err != nil {
		return err
	}
	*i = ISOTime(tt)
	return nil
}

func (i ISOTime) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	content, err := i.MarshalText()
	if err != nil {
		return err
	}
	return e.EncodeElement(content, start)
}

func (i *ISOTime) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var content string
	if err := d.DecodeElement(&content, &start); err != nil {
		return err
	}

	tt, err := parseISOTime(content)
	if err != nil {
		return fmt.Errorf("%s (namespace=%s): %w", start.Name.Local, start.Name.Space, err)
	}
	*i = ISOTime(tt)
	return nil
}

// isoTimeWritten is how an xs:time value was written.
type isoTimeWritten struct {
	endOfDay bool
	noOffset bool
	fraction string
}

func (w isoTimeWritten) zoneName() string {
	flag := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	return isoTimeWrittenZonePrefix + flag(w.endOfDay) + "|" + flag(w.noOffset) + "|" + w.fraction
}

// withISOTimeWritten returns t with a location that keeps w and the UTC offset of t.
func withISOTimeWritten(t time.Time, w isoTimeWritten) time.Time {
	_, offset := t.Zone()
	return t.In(time.FixedZone(w.zoneName(), offset))
}

// readISOTimeWritten returns how the value was written, if the location keeps it.
// If the time of day changed after the value was read, it removes the hour 24
// flag and the fraction, but it keeps the no-offset flag.
func readISOTimeWritten(t time.Time) (isoTimeWritten, bool) {
	name := t.Location().String()
	if !strings.HasPrefix(name, isoTimeWrittenZonePrefix) {
		return isoTimeWritten{}, false
	}
	parts := strings.Split(strings.TrimPrefix(name, isoTimeWrittenZonePrefix), "|")
	if len(parts) != 3 || (parts[0] != "0" && parts[0] != "1") || (parts[1] != "0" && parts[1] != "1") {
		return isoTimeWritten{}, false
	}
	w := isoTimeWritten{
		endOfDay: parts[0] == "1",
		noOffset: parts[1] == "1",
		fraction: parts[2],
	}
	// XML Schema allows hour 24 only with a fraction of zero, including the
	// digits after the ninth digit that Go does not keep.
	if w.endOfDay && (t.Hour() != 0 || t.Minute() != 0 || t.Second() != 0 || t.Nanosecond() != 0 || strings.Trim(w.fraction, ".0") != "") {
		w.endOfDay = false
	}
	if w.fraction != "" && (!isoTimeFractionPattern.MatchString(w.fraction) || !fractionMatches(w.fraction, t.Nanosecond())) {
		w.fraction = ""
	}
	return w, true
}

// fractionMatches reports whether the fractional seconds agree with nsec.
// Go keeps nanoseconds, so only the first nine digits are compared.
func fractionMatches(fraction string, nsec int) bool {
	digits := strings.TrimPrefix(fraction, ".")
	if len(digits) > 9 {
		digits = digits[:9]
	}
	for len(digits) < 9 {
		digits += "0"
	}
	n, err := strconv.Atoi(digits)
	return err == nil && n == nsec
}

// timeOffsetPattern finds a UTC offset at the end of a time: +hh:mm, -hh:mm, +hhmm or -hhmm.
var timeOffsetPattern = regexp.MustCompile(`[+-]([0-9]{2}):?([0-9]{2})$`)

func parseISOTime(content string) (time.Time, error) {
	// xs:time collapses white space, so remove the white space around the value.
	content = strings.Trim(content, " \t\r\n")

	var fraction, offset string
	layoutKnown := false
	// Go accepts a comma before fractional seconds. XML Schema uses ".".
	// Match the layout with "." so that the fraction and the offset are found,
	// and write the fraction with ".".
	if m := isoTimeLayout.FindStringSubmatch(strings.Replace(content, ",", ".", 1)); m != nil {
		fraction, offset, layoutKnown = m[1], m[2], true
	}

	// time.Parse changes an offset such as +00:60 to +01:00. Check the offset first.
	// XSD allows offsets from -14:00 to +14:00, and minutes from 00 to 59.
	if om := timeOffsetPattern.FindStringSubmatch(content); om != nil {
		hours, _ := strconv.Atoi(om[1])
		minutes, _ := strconv.Atoi(om[2])
		if minutes > 59 || hours > 14 || (hours == 14 && minutes != 0) {
			return time.Time{}, fmt.Errorf("ISOTime offset is out of range in %q", content)
		}
	}

	// XML Schema allows hour 24 only as 24:00:00, with a fraction of zero.
	// Read it as 00:00:00 and keep hour 24 for the output.
	endOfDay := false
	parseContent := content
	if strings.HasPrefix(content, "24:") {
		// Reject hour 24 when the value does not match isoTimeLayout.
		if !layoutKnown || !strings.HasPrefix(content, "24:00:00") || strings.Trim(fraction, ".0") != "" {
			return time.Time{}, fmt.Errorf("ISOTime has no time format found for %q", content)
		}
		endOfDay = true
		parseContent = "00" + content[2:]
	}

	for idx := range acceptedTimeFormats {
		tt, err := time.Parse(acceptedTimeFormats[idx], parseContent)
		if err != nil {
			continue
		}

		w := isoTimeWritten{
			endOfDay: endOfDay,
			noOffset: layoutKnown && offset == "",
			fraction: fraction,
		}
		// A usual value that can be written from the time.Time value keeps no extra information.
		if !w.endOfDay && !w.noOffset && w.fraction == "" {
			return tt, nil
		}
		return withISOTimeWritten(tt, w), nil
	}
	return time.Time{}, fmt.Errorf("ISOTime has no time format found for %q", content)
}
