package fednow20022_test

import (
	"bytes"
	"encoding/xml"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/moov-io/fednow20022/gen/fednow_incoming_external"
	"github.com/moov-io/fednow20022/gen/fednow_outgoing_external"
	"github.com/moov-io/fednow20022/gen/pacs_008_001_08"
	"github.com/moov-io/fednow20022/pkg/fednow"
	"github.com/moov-io/fednow20022/pkg/fednowtest"
)

// validateWithXSD checks bs with xmllint against the XSD file.
func validateWithXSD(t *testing.T, bs []byte, xsd string) {
	t.Helper()

	xmllint, err := exec.LookPath("xmllint")
	if err != nil {
		t.Skip("xmllint is not installed")
	}

	path := filepath.Join(t.TempDir(), "message.xml")
	if err := os.WriteFile(path, bs, 0600); err != nil {
		t.Fatal(err)
	}

	out, err := exec.Command(xmllint, "--noout", "--schema", filepath.Join("xsd", xsd), path).CombinedOutput()
	if err != nil {
		t.Fatalf("xmllint: %v\n%s\n%s", err, out, bs)
	}
}

// TestSampleFilesValidateAfterEncoding reads each sample file in testdata,
// writes it again, and validates the output against the XSD files.
// The files in tests/testdata are not included. They are fragments, and they do
// not validate against the XSD files before encoding.
func TestSampleFilesValidateAfterEncoding(t *testing.T) {
	incoming := []string{
		"admi004-ping.xml",
		"fednow-sample-message-pacs002.xml",
		"sample-participant-to-fednow-message.xml",
	}
	for _, name := range incoming {
		t.Run(name, func(t *testing.T) {
			bs, err := os.ReadFile(filepath.Join("testdata", name))
			if err != nil {
				t.Fatal(err)
			}
			var doc fednow_incoming_external.FedNowIncoming
			if err := xml.Unmarshal(bs, &doc); err != nil {
				t.Fatal(err)
			}
			out, err := xml.MarshalIndent(doc, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			validateWithXSD(t, out, "fednow-incoming_external.xsd")
		})
	}

	outgoing := []string{
		"fednow-sample-message-admi002.xml",
		"fednow-sample-message-admi998.xml",
		"fednow-sample-message-outgoing-pacs002.xml",
	}
	for _, name := range outgoing {
		t.Run(name, func(t *testing.T) {
			bs, err := os.ReadFile(filepath.Join("testdata", name))
			if err != nil {
				t.Fatal(err)
			}
			var doc fednow_outgoing_external.FedNowOutgoing
			if err := xml.Unmarshal(bs, &doc); err != nil {
				t.Fatal(err)
			}
			out, err := xml.MarshalIndent(doc, "", "  ")
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.HasPrefix(out, []byte(`<FedNowOutgoing xmlns="urn:fednow:outgoing:v001">`)) {
				t.Fatalf("unexpected root element: %.60s", out)
			}
			validateWithXSD(t, out, "fednow-outgoing_external.xsd")

			if name == "fednow-sample-message-admi998.xml" && !bytes.Contains(out, []byte("<PtcptFile>")) {
				t.Fatal("the participant file content in <Data> was lost")
			}
		})
	}
}

// TestISOTimeOutputValidates reads each ISOTime input, puts it in all the
// xs:time fields of a pacs.008, and validates the output against the XSD files.
// camt.060 and pacs.009 use the same xs:time type, with no other facets.
func TestISOTimeOutputValidates(t *testing.T) {
	read := func(in string) fednow.ISOTime {
		var tm fednow.ISOTime
		if err := tm.UnmarshalText([]byte(in)); err != nil {
			t.Fatal(err)
		}
		return tm
	}

	tests := []struct {
		name  string
		value func() fednow.ISOTime
		want  string
	}{
		{"24:00:00", func() fednow.ISOTime { return read("24:00:00") }, "00:00:00+00:00"},
		{"24:00:00Z", func() fednow.ISOTime { return read("24:00:00Z") }, "00:00:00+00:00"},
		{"24:00:00-05:00", func() fednow.ISOTime { return read("24:00:00-05:00") }, "00:00:00-05:00"},
		{"24:00:00+0530", func() fednow.ISOTime { return read("24:00:00+0530") }, "00:00:00+05:30"},
		{"24:00:00.000", func() fednow.ISOTime { return read("24:00:00.000") }, "00:00:00+00:00"},
		{"24:00:00.0000000000", func() fednow.ISOTime { return read("24:00:00.0000000000") }, "00:00:00+00:00"},
		{"24:00:00.0000000000-05:00", func() fednow.ISOTime { return read("24:00:00.0000000000-05:00") }, "00:00:00-05:00"},
		{"10:51:23", func() fednow.ISOTime { return read("10:51:23") }, "10:51:23+00:00"},
		{"10:51:23Z", func() fednow.ISOTime { return read("10:51:23Z") }, "10:51:23+00:00"},
		{"10:51:23-04:00", func() fednow.ISOTime { return read("10:51:23-04:00") }, "10:51:23-04:00"},
		{"10:51:23-0400", func() fednow.ISOTime { return read("10:51:23-0400") }, "10:51:23-04:00"},
		{"10:51:23+14:00", func() fednow.ISOTime { return read("10:51:23+14:00") }, "10:51:23+14:00"},
		{"10:51:23.5", func() fednow.ISOTime { return read("10:51:23.5") }, "10:51:23+00:00"},
		{"10:51:23.1234567891-04:00", func() fednow.ISOTime { return read("10:51:23.1234567891-04:00") }, "10:51:23-04:00"},
		{"1:51:23", func() fednow.ISOTime { return read("1:51:23") }, "01:51:23+00:00"},
		// Values that are built in code are written with the UTC offset of the value.
		{"built in code, UTC", func() fednow.ISOTime {
			return fednow.ISOTime(time.Date(2026, time.December, 9, 10, 51, 23, 0, time.UTC))
		}, "10:51:23+00:00"},
		{"built in code, -05:00", func() fednow.ISOTime {
			return fednow.ISOTime(time.Date(2026, time.December, 9, 10, 51, 23, 0, time.FixedZone("EST", -5*3600)))
		}, "10:51:23-05:00"},
		{"built in code, +05:45", func() fednow.ISOTime {
			return fednow.ISOTime(time.Date(2026, time.December, 9, 10, 51, 23, 500, time.FixedZone("NPT", 5*3600+45*60)))
		}, "10:51:23+05:45"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tm := tc.value()

			doc := buildCustomerCreditTransfer()
			xfer := doc.FedNowIncomingMessage.FedNowCustomerCreditTransfer
			xfer.Document.FIToFICstmrCdtTrf.CdtTrfTxInf[0].SttlmTmReq = &pacs_008_001_08.SettlementTimeRequest2{
				CLSTm:  &tm,
				TillTm: &tm,
				FrTm:   &tm,
				RjctTm: &tm,
			}
			out, err := xml.MarshalIndent(doc, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			for _, element := range []string{"CLSTm", "TillTm", "FrTm", "RjctTm"} {
				if !bytes.Contains(out, []byte("<"+element+">"+tc.want+"</"+element+">")) {
					t.Errorf("output does not contain <%s>%s</%s>:\n%s", element, tc.want, element, out)
				}
			}
			validateWithXSD(t, out, "fednow-incoming_external.xsd")
		})
	}
}

// TestOutgoingEnvelopeNamespace checks that a FedNowOutgoing message that is
// made in code, and a message that FlipMessageDirection changes to the
// outgoing envelope, are written with the urn:fednow:outgoing:v001 namespace
// and validate against the XSD.
func TestOutgoingEnvelopeNamespace(t *testing.T) {
	t.Run("from scratch", func(t *testing.T) {
		doc := fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowSystemResponse: &fednow_outgoing_external.FedNowSystemResponse{},
			},
		}
		out, err := xml.MarshalIndent(doc, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(out, []byte(`<FedNowOutgoing xmlns="urn:fednow:outgoing:v001">`)) {
			t.Fatalf("unexpected root element: %.60s", out)
		}
	})

	t.Run("flipped", func(t *testing.T) {
		bs, err := os.ReadFile(filepath.Join("testdata", "sample-participant-to-fednow-message.xml"))
		if err != nil {
			t.Fatal(err)
		}
		out, err := fednowtest.FlipMessageDirection(bs)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(out, []byte(`<FedNowOutgoing xmlns="urn:fednow:outgoing:v001">`)) {
			t.Fatalf("unexpected root element: %.60s", out)
		}
		validateWithXSD(t, out, "fednow-outgoing_external.xsd")
	})
}
