package fednowtest

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/moov-io/fednow20022/gen/fednow_incoming_external"
	"github.com/moov-io/fednow20022/gen/fednow_outgoing_external"
	"github.com/stretchr/testify/require"
)

func TestFlipMessageContents(t *testing.T) {
	cases := []struct {
		messageFilepath string
		containsBefore  []string
		containsAfter   []string
	}{
		{
			messageFilepath: filepath.Join("..", "..", "testdata", "sample-participant-to-fednow-message.xml"),
			containsBefore:  []string{"FedNowIncoming", "FedNowCustomerCreditTransfer"},
			containsAfter:   []string{"FedNowOutgoing", "FedNowCustomerCreditTransfer"},
		},
		{
			messageFilepath: filepath.Join("..", "..", "testdata", "fednow-sample-message-outgoing-pacs002.xml"),
			containsBefore:  []string{"FedNowOutgoing", "FedNowPaymentStatus"},
			containsAfter:   []string{"FedNowIncoming", "FedNowPaymentStatus"},
		},
		{
			messageFilepath: filepath.Join("..", "..", "testdata", "fednow-sample-message-pacs002.xml"),
			containsBefore:  []string{"FedNowIncoming", "FedNowPaymentStatus"},
			containsAfter:   []string{"FedNowOutgoing", "FedNowPaymentStatus"},
		},
		{
			messageFilepath: filepath.Join("..", "..", "testdata", "admi004-ping.xml"),
			containsBefore:  []string{"FedNowIncoming", "FedNowParticipantBroadcast"},
			containsAfter:   []string{"FedNowOutgoing", "FedNowBroadcast"},
		},
	}

	for _, tc := range cases {
		t.Run(filepath.Base(tc.messageFilepath), func(t *testing.T) {
			bs, err := os.ReadFile(tc.messageFilepath)
			require.NoError(t, err)

			// Verify before
			for _, needle := range tc.containsBefore {
				require.Contains(t, string(bs), needle)
			}

			// flip direction and verify
			flipped, err := FlipMessageDirection(bs)
			require.NoError(t, err)

			for _, needle := range tc.containsAfter {
				require.Contains(t, string(flipped), needle)
			}

			// flip back and verify before
			flipped, err = FlipMessageDirection(flipped)
			require.NoError(t, err)
			require.NotEmpty(t, flipped)

			// read the final as a message
			var fednowOutgoingDoc fednow_outgoing_external.FedNowOutgoing
			outgoingErr := xml.Unmarshal(flipped, &fednowOutgoingDoc)

			var fednowIncomingDoc fednow_incoming_external.FedNowIncoming
			incomingErr := xml.Unmarshal(flipped, &fednowIncomingDoc)

			if outgoingErr != nil && incomingErr != nil {
				t.Fatal(errors.Join(
					fmt.Errorf("outgoing: %w", outgoingErr),
					fmt.Errorf("incoming: %w", incomingErr),
				))
			}

			if outgoingErr != nil {
				require.True(t, verifyUnmarshaled(fednowIncomingDoc))
			}
			if incomingErr != nil {
				require.True(t, verifyUnmarshaled(fednowOutgoingDoc))
			}
		})
	}
}

// verifyUnmarshaled checks that the unmarshaled document has at least one non-nil member
func verifyUnmarshaled(doc interface{}) bool {
	v := reflect.ValueOf(doc)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return false
	}
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if field.IsValid() && !field.IsZero() {
			return true
		}
	}
	return false
}

func TestFlipMessageDirectionEnhancedMessages(t *testing.T) {
	names := []string{
		"FedNowPaymentReturnV2",
		"FedNowCustomerCreditTransferV2",
		"FedNowRequestForPaymentV2",
		"FedNowRequestForPaymentResponseV2",
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			outgoing := "<FedNowOutgoing><FedNowOutgoingMessage><" + name + "><AppHdr><BizMsgIdr>id-1</BizMsgIdr></AppHdr><Document></Document></" + name + "></FedNowOutgoingMessage></FedNowOutgoing>"

			flipped, err := FlipMessageDirection([]byte(outgoing))
			require.NoError(t, err)

			var incomingDoc fednow_incoming_external.FedNowIncoming
			require.NoError(t, xml.Unmarshal(flipped, &incomingDoc))
			require.Equal(t, []string{name}, presentMessages(incomingDoc.FedNowIncomingMessage))
			require.Equal(t, "id-1", appHdrID(incomingDoc.FedNowIncomingMessage, name))

			flippedBack, err := FlipMessageDirection(flipped)
			require.NoError(t, err)

			var outgoingDoc fednow_outgoing_external.FedNowOutgoing
			require.NoError(t, xml.Unmarshal(flippedBack, &outgoingDoc))
			require.Equal(t, []string{name}, presentMessages(outgoingDoc.FedNowOutgoingMessage))
			require.Equal(t, "id-1", appHdrID(outgoingDoc.FedNowOutgoingMessage, name))
		})
	}
}

func presentMessages(message any) []string {
	v := reflect.ValueOf(message)
	var present []string
	for i := 0; i < v.NumField(); i++ {
		if v.Field(i).Kind() == reflect.Ptr && !v.Field(i).IsNil() {
			present = append(present, v.Type().Field(i).Name)
		}
	}
	return present
}

func appHdrID(message any, name string) string {
	return reflect.ValueOf(message).FieldByName(name).Elem().FieldByName("AppHdr").FieldByName("BizMsgIdr").String()
}

func TestFlipMessageDirectionUnsupportedMessages(t *testing.T) {
	envelope := func(root, name string) string {
		return "<" + root + "><" + root + "Message><" + name + "><AppHdr><BizMsgIdr>id-1</BizMsgIdr></AppHdr><Document></Document></" + name + "></" + root + "Message></" + root + ">"
	}

	cases := []struct {
		name  string
		input string
	}{
		{"outgoing camt.052 details report", envelope("FedNowOutgoing", "FedNowAccountActivityDetailsReport")},
		{"outgoing camt.052 totals report", envelope("FedNowOutgoing", "FedNowAccountActivityTotalsReport")},
		{"outgoing camt.052 balance report", envelope("FedNowOutgoing", "FedNowAccountBalanceReport")},
		{"outgoing camt.054 notification", envelope("FedNowOutgoing", "AccountDebitCreditNotification")},
		{"outgoing admi.011", envelope("FedNowOutgoing", "FedNowSystemResponse")},
		{"outgoing admi.998", envelope("FedNowOutgoing", "FedNowParticipantFile")},
		{"incoming admi.006", envelope("FedNowIncoming", "FedNowRetrievalRequest")},
		{"incoming camt.060", envelope("FedNowIncoming", "FedNowAccountReportingRequest")},
		{"empty outgoing envelope", "<FedNowOutgoing><FedNowOutgoingMessage></FedNowOutgoingMessage></FedNowOutgoing>"},
		{"not a FedNow envelope", "<Document></Document>"},
		{"outgoing key exchange", envelope("FedNowOutgoing", "FedNowOutgoingMessageSignatureManagement")},
		{"incoming key exchange", envelope("FedNowIncoming", "FedNowIncomingMessageSignatureManagement")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := FlipMessageDirection([]byte(tc.input))
			require.ErrorIs(t, err, ErrUnsupportedMessage)
			require.Nil(t, out)
		})
	}

	// The admi.998 sample is an outgoing message that is not supported.
	bs, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fednow-sample-message-admi998.xml"))
	require.NoError(t, err)
	out, err := FlipMessageDirection(bs)
	require.ErrorIs(t, err, ErrUnsupportedMessage)
	require.Nil(t, out)

	// A supported message with a namespace prefix still flips.
	bs, err = os.ReadFile(filepath.Join("..", "..", "testdata", "fednow-sample-message-outgoing-pacs002.xml"))
	require.NoError(t, err)
	prefixed := strings.Replace(string(bs), `<FedNowOutgoing xmlns="urn:fednow:outgoing:v001"`, `<f:FedNowOutgoing xmlns:f="urn:fednow:outgoing:v001"`, 1)
	prefixed = strings.Replace(prefixed, "</FedNowOutgoing>", "</f:FedNowOutgoing>", 1)
	require.NotEqual(t, string(bs), prefixed)
	out, err = FlipMessageDirection([]byte(prefixed))
	require.NoError(t, err)
	var incomingDoc fednow_incoming_external.FedNowIncoming
	require.NoError(t, xml.Unmarshal(out, &incomingDoc))
	require.NotNil(t, incomingDoc.FedNowIncomingMessage.FedNowPaymentStatus)
}

// TestFlipMessageDirectionDecodeErrors checks that input whose root element
// cannot be read, and a supported message that does not decode, return the
// decode error, and not ErrUnsupportedMessage.
func TestFlipMessageDirectionDecodeErrors(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("..", "..", "testdata", "sample-participant-to-fednow-message.xml"))
	require.NoError(t, err)
	s := string(bs)
	start := strings.Index(s, "<CreDt>")
	end := strings.Index(s, "</CreDt>")
	require.True(t, start >= 0 && end > start)

	for _, input := range []string{
		"not xml",
		"",
		"<FedNowIncoming><a>",
		s[:len(s)/2],
		s[:start] + "<CreDt>not-a-date" + s[end:],
	} {
		out, err := FlipMessageDirection([]byte(input))
		require.Error(t, err, "%.40s", input)
		require.NotErrorIs(t, err, ErrUnsupportedMessage, "%.40s", input)
		require.Nil(t, out)
	}
}
