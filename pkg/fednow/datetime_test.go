package fednow_test

import (
	"encoding"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"testing"
	"time"

	"github.com/moov-io/fednow20022/gen/camt_060_001_05"
	"github.com/moov-io/fednow20022/gen/fednow_incoming_external"
	"github.com/moov-io/fednow20022/gen/head_001_001_02"
	"github.com/moov-io/fednow20022/gen/pacs_008_001_08"
	"github.com/moov-io/fednow20022/gen/pacs_009_001_08"
	"github.com/moov-io/fednow20022/pkg/fednow"

	"github.com/stretchr/testify/require"
)

func TestISODateFormat(t *testing.T) {
	when := time.Date(2019, time.March, 21, 0, 0, 0, 123, time.UTC)
	fmt.Println(when.Format(time.RFC3339))

	out, err := fednow.ISODate(when).MarshalText()
	require.NoError(t, err)
	require.Equal(t, "2019-03-21", string(out))

	fmt.Println(out)

	bs, err := xml.Marshal(fednow.ISODate(when))
	require.NoError(t, err)
	require.Equal(t, "<ISODate>2019-03-21</ISODate>", string(bs))

	var read fednow.ISODate
	err = xml.Unmarshal([]byte("<ISODate>2019-03-21</ISODate>"), &read)
	require.NoError(t, err)
}

func TestISODateTimeFormat(t *testing.T) {
	loc, _ := time.LoadLocation("America/New_York")
	when := time.Date(2019, time.March, 21, 10, 36, 19, 0, loc)

	out, err := fednow.ISODateTime(when).MarshalText()
	require.NoError(t, err)
	require.Equal(t, "2019-03-21T10:36:19-04:00", string(out))

	bs, err := xml.Marshal(fednow.ISODateTime(when))
	require.NoError(t, err)
	require.Equal(t, "<ISODateTime>2019-03-21T10:36:19-04:00</ISODateTime>", string(bs))

	var read fednow.ISODateTime
	err = xml.Unmarshal([]byte("<ISODateTime>2019-03-21T10:36:19-04:00</ISODateTime>"), &read)
	require.NoError(t, err)

	fmt.Println(when.Format(time.RFC3339))
	fmt.Println(time.Time(read).Format(time.RFC3339))

	require.True(t, when.Equal(time.Time(read)))
}

func TestDateTimeXML(t *testing.T) {
	mountain, err := time.LoadLocation("America/Denver")
	require.NoError(t, err)

	when := time.Date(2025, time.September, 10, 12, 20, 0, 0, mountain)

	t.Run("head_001_001_02.AppHdr", func(t *testing.T) {
		write := fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowCustomerCreditTransfer: &fednow_incoming_external.FedNowCustomerCreditTransfer{
					AppHdr: head_001_001_02.BusinessApplicationHeaderV02{
						CreDt: fednow.ISODateTime(when),
					},
				},
			},
		}

		bs, err := xml.Marshal(write)
		require.NoError(t, err)

		require.Contains(t, string(bs), `<CreDt>2025-09-10T12:20:00-06:00</CreDt>`)

		var read fednow_incoming_external.FedNowIncoming
		err = xml.Unmarshal(bs, &read)
		require.NoError(t, err)

		xfer := read.FedNowIncomingMessage.FedNowCustomerCreditTransfer
		require.NotNil(t, xfer)

		require.Equal(t, "2025-09-10T12:20:00-06:00", time.Time(xfer.AppHdr.CreDt).Format(time.RFC3339))
		require.Nil(t, xfer.AppHdr.BizPrcgDt)
	})

	t.Run("empty", func(t *testing.T) {
		bs := []byte(`<FedNowIncoming><FedNowIncomingMessage><FedNowCustomerCreditTransfer><AppHdr><Fr></Fr><To></To><BizMsgIdr></BizMsgIdr><MsgDefIdr></MsgDefIdr><CreDt></CreDt></AppHdr><Document><FIToFICstmrCdtTrf><GrpHdr><MsgId></MsgId><CreDtTm>0001-01-01T00:00:00+00:00</CreDtTm><NbOfTxs></NbOfTxs><SttlmInf><SttlmMtd></SttlmMtd></SttlmInf></GrpHdr></FIToFICstmrCdtTrf></Document></FedNowCustomerCreditTransfer></FedNowIncomingMessage></FedNowIncoming>`)

		var read fednow_incoming_external.FedNowIncoming
		err = xml.Unmarshal(bs, &read)
		require.ErrorContains(t, err, `CreDt (namespace=) has no date time format found for ""`)
	})
}

var (
	_ encoding.TextMarshaler   = fednow.ISODate{}
	_ encoding.TextUnmarshaler = (*fednow.ISODate)(nil)
	_ encoding.TextMarshaler   = fednow.ISODateTime{}
	_ encoding.TextUnmarshaler = (*fednow.ISODateTime)(nil)
	_ encoding.TextMarshaler   = fednow.ISOTime{}
	_ encoding.TextUnmarshaler = (*fednow.ISOTime)(nil)
)

func TestISODate_Text(t *testing.T) {
	when := time.Date(2019, time.March, 21, 0, 0, 0, 0, time.UTC)

	bs, err := json.Marshal(fednow.ISODate(when))
	require.NoError(t, err)
	require.Equal(t, `"2019-03-21"`, string(bs))

	var read fednow.ISODate
	require.NoError(t, json.Unmarshal(bs, &read))
	require.True(t, when.Equal(time.Time(read)))

	require.Error(t, read.UnmarshalText([]byte("21/03/2019")))
}

func TestISODateTime_Text(t *testing.T) {
	loc, _ := time.LoadLocation("America/New_York")
	when := time.Date(2019, time.March, 21, 10, 36, 19, 0, loc)

	bs, err := json.Marshal(fednow.ISODateTime(when))
	require.NoError(t, err)
	require.Equal(t, `"2019-03-21T10:36:19-04:00"`, string(bs))

	var read fednow.ISODateTime
	require.NoError(t, json.Unmarshal(bs, &read))
	require.True(t, when.Equal(time.Time(read)))

	require.NoError(t, read.UnmarshalText([]byte("2019-03-21T14:36:19.000Z")))
	require.True(t, when.Equal(time.Time(read)))

	require.Error(t, read.UnmarshalText([]byte("not a date")))
}

func TestISOTimeFormat(t *testing.T) {
	when := time.Date(2019, time.January, 15, 10, 51, 23, 0, time.FixedZone("EST", -5*3600))

	out, err := fednow.ISOTime(when).MarshalText()
	require.NoError(t, err)
	require.Equal(t, "10:51:23-05:00", string(out))

	bs, err := xml.Marshal(fednow.ISOTime(when))
	require.NoError(t, err)
	require.Equal(t, "<ISOTime>10:51:23-05:00</ISOTime>", string(bs))

	var read fednow.ISOTime
	require.NoError(t, xml.Unmarshal(bs, &read))
	require.Equal(t, "10:51:23-05:00", time.Time(read).Format("15:04:05-07:00"))
}

func TestISOTime_Text(t *testing.T) {
	tests := []struct {
		in   string
		hour int
		min  int
		sec  int
		nsec int
		zone int // offset in seconds
	}{
		{"10:51:23", 10, 51, 23, 0, 0},
		{"10:51:23Z", 10, 51, 23, 0, 0},
		{"10:51:23-04:00", 10, 51, 23, 0, -4 * 3600},
		{"10:51:23+05:30", 10, 51, 23, 0, 5*3600 + 30*60},
		{"10:51:23-0400", 10, 51, 23, 0, -4 * 3600},
		{"10:51:23.123", 10, 51, 23, 123000000, 0},
		{"10:51:23.123Z", 10, 51, 23, 123000000, 0},
		{"10:51:23+14:00", 10, 51, 23, 0, 14 * 3600},
		{"10:51:23-14:00", 10, 51, 23, 0, -14 * 3600},
		{" \n10:51:23-04:00\t", 10, 51, 23, 0, -4 * 3600},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			var read fednow.ISOTime
			require.NoError(t, read.UnmarshalText([]byte(tc.in)))

			got := time.Time(read)
			require.Equal(t, tc.hour, got.Hour())
			require.Equal(t, tc.min, got.Minute())
			require.Equal(t, tc.sec, got.Second())
			require.Equal(t, tc.nsec, got.Nanosecond())
			_, offset := got.Zone()
			require.Equal(t, tc.zone, offset)

			// Writing the value and reading it again keeps the time of day and the offset
			bs, err := json.Marshal(read)
			require.NoError(t, err)

			var again fednow.ISOTime
			require.NoError(t, json.Unmarshal(bs, &again))
			require.Equal(t, got.Hour(), time.Time(again).Hour())
			require.Equal(t, got.Minute(), time.Time(again).Minute())
			require.Equal(t, got.Second(), time.Time(again).Second())
			_, offsetAgain := time.Time(again).Zone()
			require.Equal(t, tc.zone, offsetAgain)
		})
	}

	var read fednow.ISOTime
	require.Error(t, read.UnmarshalText([]byte("")))
	require.Error(t, read.UnmarshalText([]byte("25:00:00")))
	require.Error(t, read.UnmarshalText([]byte("not a time")))
	require.Error(t, read.UnmarshalText([]byte("  ")))
	for _, bad := range []string{"10:51:23+00:60", "10:51:23-00:60", "10:51:23+14:30", "10:51:23+15:00", "10:51:23-1460", "10:51:23+1430"} {
		require.Error(t, read.UnmarshalText([]byte(bad)), bad)
	}

	require.NoError(t, xml.Unmarshal([]byte("<CLSTm> 10:51:23-04:00 </CLSTm>"), &read))
	require.Equal(t, "10:51:23-04:00", time.Time(read).Format("15:04:05-07:00"))

	err := xml.Unmarshal([]byte("<CLSTm>bad</CLSTm>"), &read)
	require.ErrorContains(t, err, `CLSTm (namespace=): ISOTime has no time format found for "bad"`)
}

func TestISOTimeXML(t *testing.T) {
	t.Run("pacs.008 SettlementTimeRequest2", func(t *testing.T) {
		in := `<SettlementTimeRequest2><CLSTm>10:51:23</CLSTm><TillTm>11:00:00-04:00</TillTm></SettlementTimeRequest2>`

		var read pacs_008_001_08.SettlementTimeRequest2
		require.NoError(t, xml.Unmarshal([]byte(in), &read))

		require.NotNil(t, read.CLSTm)
		require.Equal(t, "10:51:23", time.Time(*read.CLSTm).Format("15:04:05"))
		require.NotNil(t, read.TillTm)
		require.Equal(t, "11:00:00-04:00", time.Time(*read.TillTm).Format("15:04:05-07:00"))
		require.Nil(t, read.FrTm)
		require.Nil(t, read.RjctTm)

		bs, err := xml.Marshal(read)
		require.NoError(t, err)
		require.Contains(t, string(bs), `<CLSTm>10:51:23</CLSTm>`)
		require.Contains(t, string(bs), `<TillTm>11:00:00-04:00</TillTm>`)
		require.NotContains(t, string(bs), `<FrTm>`)
	})

	t.Run("pacs.009 SettlementTimeRequest2", func(t *testing.T) {
		in := `<SettlementTimeRequest2><FrTm>08:00:00-05:00</FrTm><RjctTm>09:30:15Z</RjctTm></SettlementTimeRequest2>`

		var read pacs_009_001_08.SettlementTimeRequest2
		require.NoError(t, xml.Unmarshal([]byte(in), &read))
		require.NotNil(t, read.FrTm)
		require.Equal(t, "08:00:00-05:00", time.Time(*read.FrTm).Format("15:04:05-07:00"))
		require.NotNil(t, read.RjctTm)
		require.Equal(t, "09:30:15", time.Time(*read.RjctTm).Format("15:04:05"))

		bs, err := xml.Marshal(read)
		require.NoError(t, err)
		require.Contains(t, string(bs), `<FrTm>08:00:00-05:00</FrTm>`)
		require.Contains(t, string(bs), `<RjctTm>09:30:15+00:00</RjctTm>`)
	})

	t.Run("camt.060 TimePeriodDetails1", func(t *testing.T) {
		in := `<TimePeriodDetails1><FrTm>06:00:00-06:00</FrTm><ToTm>18:30:00-06:00</ToTm></TimePeriodDetails1>`

		var read camt_060_001_05.TimePeriodDetails1
		require.NoError(t, xml.Unmarshal([]byte(in), &read))
		require.Equal(t, "06:00:00-06:00", time.Time(read.FrTm).Format("15:04:05-07:00"))
		require.NotNil(t, read.ToTm)
		require.Equal(t, "18:30:00-06:00", time.Time(*read.ToTm).Format("15:04:05-07:00"))

		bs, err := xml.Marshal(read)
		require.NoError(t, err)
		require.Contains(t, string(bs), `<FrTm>06:00:00-06:00</FrTm>`)
		require.Contains(t, string(bs), `<ToTm>18:30:00-06:00</ToTm>`)
	})
}

func TestISOTime_RoundTrip(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		// Hour 24 is midnight at the end of the day
		{"24:00:00", "24:00:00"},
		{"24:00:00Z", "24:00:00+00:00"},
		{"24:00:00-05:00", "24:00:00-05:00"},
		{"24:00:00+0530", "24:00:00+05:30"},
		{"24:00:00.000", "24:00:00.000"},
		{"24:00:00.0-04:00", "24:00:00.0-04:00"},
		{"24:00:00.0000000000", "24:00:00.0000000000"},
		{"24:00:00.0000000000-05:00", "24:00:00.0000000000-05:00"},
		{" \n24:00:00Z\t", "24:00:00+00:00"},
		// No UTC offset
		{"10:51:23", "10:51:23"},
		{"00:00:00", "00:00:00"},
		// UTC offset
		{"10:51:23Z", "10:51:23+00:00"},
		{"10:51:23+00:00", "10:51:23+00:00"},
		{"10:51:23-04:00", "10:51:23-04:00"},
		{"10:51:23-0400", "10:51:23-04:00"},
		{"10:51:23+05:45", "10:51:23+05:45"},
		{"10:51:23+14:00", "10:51:23+14:00"},
		{"10:51:23-14:00", "10:51:23-14:00"},
		// Fractional seconds
		{"10:51:23.5", "10:51:23.5"},
		{"10:51:23.50", "10:51:23.50"},
		{"10:51:23.000", "10:51:23.000"},
		{"10:51:23.123456789Z", "10:51:23.123456789+00:00"},
		{"10:51:23.1234567891-04:00", "10:51:23.1234567891-04:00"},
		{"10:51:23.25-0400", "10:51:23.25-04:00"},
		// A one-digit hour, which Go accepts
		{"1:51:23", "01:51:23"},
		{"1:51:23.5", "01:51:23.5"},
		{"1:51:23Z", "01:51:23+00:00"},
		// A comma before the fractional seconds, which Go accepts
		{"10:51:23,5", "10:51:23.5"},
		{"10:51:23,50-04:00", "10:51:23.50-04:00"},
		{"24:00:00,0", "24:00:00.0"},
		{"24:00:00,000", "24:00:00.000"},
		{"24:00:00,0-05:00", "24:00:00.0-05:00"},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%q", tc.in), func(t *testing.T) {
			var read fednow.ISOTime
			require.NoError(t, read.UnmarshalText([]byte(tc.in)))

			out, err := read.MarshalText()
			require.NoError(t, err)
			require.Equal(t, tc.want, string(out))
			checkXSTimeOutput(t, string(out))

			bs, err := xml.Marshal(read)
			require.NoError(t, err)
			require.Equal(t, "<ISOTime>"+tc.want+"</ISOTime>", string(bs))

			// Reading the output again gives the same output
			var again fednow.ISOTime
			require.NoError(t, xml.Unmarshal(bs, &again))
			outAgain, err := again.MarshalText()
			require.NoError(t, err)
			require.Equal(t, tc.want, string(outAgain))
			require.True(t, time.Time(read).Equal(time.Time(again)))
		})
	}
}

func TestISOTime_EndOfDayValue(t *testing.T) {
	var read fednow.ISOTime
	require.NoError(t, read.UnmarshalText([]byte("24:00:00-05:00")))

	// The time.Time value is 00:00:00 with the offset of the input
	require.Equal(t, "00:00:00-05:00", time.Time(read).Format("15:04:05-07:00"))

	for _, bad := range []string{"24:00:01", "24:01:00", "24:00:00.001", "24:00:00.0001Z", "24:30:00-05:00", "24:00:00+15:00", "24:00:00+00:60", "24:00", "25:00:00", "24:00:00.", "10:51:23.", "24:00:00,5", "24:00:00,0001", "10:51:23,"} {
		var r fednow.ISOTime
		require.Error(t, r.UnmarshalText([]byte(bad)), bad)
	}
}

func TestISOTime_GeneratedFieldsRoundTrip(t *testing.T) {
	t.Run("camt.060 TimePeriodDetails1", func(t *testing.T) {
		in := `<TimePeriodDetails1><FrTm>06:00:00-06:00</FrTm><ToTm>24:00:00Z</ToTm></TimePeriodDetails1>`

		var read camt_060_001_05.TimePeriodDetails1
		require.NoError(t, xml.Unmarshal([]byte(in), &read))
		require.NotNil(t, read.ToTm)

		bs, err := xml.Marshal(read)
		require.NoError(t, err)
		require.Equal(t, `<TimePeriodDetails1><FrTm>06:00:00-06:00</FrTm><ToTm>24:00:00+00:00</ToTm></TimePeriodDetails1>`, string(bs))
	})

	t.Run("pacs.008 SettlementTimeRequest2", func(t *testing.T) {
		in := `<SettlementTimeRequest2><CLSTm>10:51:23</CLSTm><TillTm>24:00:00</TillTm><FrTm>08:00:00.250-05:00</FrTm><RjctTm>09:30:15Z</RjctTm></SettlementTimeRequest2>`

		var read pacs_008_001_08.SettlementTimeRequest2
		require.NoError(t, xml.Unmarshal([]byte(in), &read))

		bs, err := xml.Marshal(read)
		require.NoError(t, err)
		require.Equal(t, `<SettlementTimeRequest2><CLSTm>10:51:23</CLSTm><TillTm>24:00:00</TillTm><FrTm>08:00:00.250-05:00</FrTm><RjctTm>09:30:15+00:00</RjctTm></SettlementTimeRequest2>`, string(bs))
	})

	t.Run("pacs.009 SettlementTimeRequest2", func(t *testing.T) {
		in := `<SettlementTimeRequest2><CLSTm>24:00:00-05:00</CLSTm><FrTm>08:00:00</FrTm></SettlementTimeRequest2>`

		var read pacs_009_001_08.SettlementTimeRequest2
		require.NoError(t, xml.Unmarshal([]byte(in), &read))

		bs, err := xml.Marshal(read)
		require.NoError(t, err)
		require.Equal(t, in, string(bs))
	})
}

// TestISOTime_ChangedValue checks a value that is changed after it was read.
// The output then uses the time of day of the changed value. A missing UTC
// offset stays missing.
func TestISOTime_ChangedValue(t *testing.T) {
	tests := []struct {
		in   string
		mod  func(time.Time) time.Time
		want string
	}{
		{"10:51:23.50", func(t time.Time) time.Time { return t.Add(250 * time.Millisecond) }, "10:51:23"},
		{"10:51:23.50", func(t time.Time) time.Time { return t.Truncate(time.Second) }, "10:51:23"},
		{"24:00:00", func(t time.Time) time.Time { return t.Add(time.Hour) }, "01:00:00"},
		{"24:00:00-05:00", func(t time.Time) time.Time { return t.Add(time.Hour) }, "01:00:00-05:00"},
		{"10:51:23.5-04:00", func(t time.Time) time.Time { return t.UTC() }, "14:51:23+00:00"},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%q", tc.in), func(t *testing.T) {
			var read fednow.ISOTime
			require.NoError(t, read.UnmarshalText([]byte(tc.in)))

			out, err := fednow.ISOTime(tc.mod(time.Time(read))).MarshalText()
			require.NoError(t, err)
			require.Equal(t, tc.want, string(out))
		})
	}
}

func TestISOTime_OtherZoneName(t *testing.T) {
	for _, name := range []string{"isoTime|x", "isoTime|2|0|", "isoTime|0|0|.5|x", "isoTime|a|b|", "isoTime|0|0|5", "isoTime|0|0|.", "isoTime|0|0|.+5"} {
		for _, nsec := range []int{0, 500000000, 50000000} {
			v := fednow.ISOTime(time.Date(0, 1, 1, 10, 51, 23, nsec, time.FixedZone(name, 0)))
			out, err := v.MarshalText()
			require.NoError(t, err)
			require.Equal(t, "10:51:23+00:00", string(out), name)
		}
	}
}

func TestISOTime_OutputOffsetOutOfRange(t *testing.T) {
	for _, offset := range []int{15 * 3600, -15 * 3600, 14*3600 + 60, -14*3600 - 1} {
		v := fednow.ISOTime(time.Date(2026, time.December, 9, 10, 51, 23, 0, time.FixedZone("", offset)))
		_, err := v.MarshalText()
		require.ErrorContains(t, err, "ISOTime offset", offset)

		_, err = xml.Marshal(v)
		require.Error(t, err, offset)
	}

	// The limits are valid
	for _, offset := range []int{14 * 3600, -14 * 3600} {
		v := fednow.ISOTime(time.Date(2026, time.December, 9, 10, 51, 23, 0, time.FixedZone("", offset)))
		_, err := v.MarshalText()
		require.NoError(t, err, offset)
	}

	// A value with no UTC offset does not write the offset
	var read fednow.ISOTime
	require.NoError(t, read.UnmarshalText([]byte("10:51:23")))
	v := fednow.ISOTime(time.Time(read).In(time.FixedZone(time.Time(read).Location().String(), 15*3600)))
	out, err := v.MarshalText()
	require.NoError(t, err)
	require.Equal(t, "01:51:23", string(out))
}

func TestISOTime_EndOfDayWithNanoseconds(t *testing.T) {
	var read fednow.ISOTime
	require.NoError(t, read.UnmarshalText([]byte("24:00:00")))

	out, err := fednow.ISOTime(time.Time(read).Add(500 * time.Millisecond)).MarshalText()
	require.NoError(t, err)
	require.Equal(t, "00:00:00", string(out))
}

// TestISOTime_ZoneNameEndOfDayFraction checks a location name that is not made by
// ISOTime and that keeps hour 24 with a fraction that is not zero.
// XML Schema does not allow hour 24 with such a fraction, so the output uses 00.
func TestISOTime_ZoneNameEndOfDayFraction(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"isoTime|1|1|.0000000001", "00:00:00.0000000001"},
		{"isoTime|1|0|.0000000001", "00:00:00.0000000001+00:00"},
		{"isoTime|1|1|.0000000000", "24:00:00.0000000000"},
	}
	for _, tc := range tests {
		v := fednow.ISOTime(time.Date(0, 1, 1, 0, 0, 0, 0, time.FixedZone(tc.name, 0)))
		out, err := v.MarshalText()
		require.NoError(t, err)
		require.Equal(t, tc.want, string(out), tc.name)
		checkXSTimeOutput(t, string(out))
	}
}
