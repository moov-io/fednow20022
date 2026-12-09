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
	// defaultTimeFormat writes the UTC offset of the value, like ISODateTime does.
	defaultTimeFormat = "15:04:05-07:00"

	// A fractional second is accepted when the layout has none.
	// A "Z" suffix means UTC. A value with no offset is read as UTC.
	acceptedTimeFormats = []string{
		"15:04:05Z07:00",
		"15:04:05Z0700",
		"15:04:05",
	}
)

// ISOTime is a custom type wrapping time.Time for xs:time values, for example 10:51:23-04:00.
// Only the time of day is used. The date part is the zero date.
type ISOTime time.Time

// MarshalText implements encoding.TextMarshaler. It writes the time as
// hh:mm:ss with the UTC offset, for example 10:51:23-04:00.
func (i ISOTime) MarshalText() ([]byte, error) {
	return []byte(time.Time(i).Truncate(time.Second).Format(defaultTimeFormat)), nil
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

// timeOffsetPattern finds a UTC offset at the end of a time: +hh:mm, -hh:mm, +hhmm or -hhmm.
var timeOffsetPattern = regexp.MustCompile(`[+-]([0-9]{2}):?([0-9]{2})$`)

func parseISOTime(content string) (time.Time, error) {
	// xs:time collapses white space, so remove the white space around the value.
	content = strings.Trim(content, " \t\r\n")

	// time.Parse changes an offset such as +00:60 to +01:00. Check the offset first.
	// XSD allows offsets from -14:00 to +14:00, and minutes from 00 to 59.
	if m := timeOffsetPattern.FindStringSubmatch(content); m != nil {
		hours, _ := strconv.Atoi(m[1])
		minutes, _ := strconv.Atoi(m[2])
		if minutes > 59 || hours > 14 || (hours == 14 && minutes != 0) {
			return time.Time{}, fmt.Errorf("ISOTime offset is out of range in %q", content)
		}
	}

	for idx := range acceptedTimeFormats {
		tt, err := time.Parse(acceptedTimeFormats[idx], content)
		if err == nil {
			return tt, nil
		}
	}
	return time.Time{}, fmt.Errorf("ISOTime has no time format found for %q", content)
}
