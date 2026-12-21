// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package tests

import (
	"encoding/xml"
	"testing"

	"github.com/moov-io/fednow20022/gen/fednow_incoming_external"
	"github.com/moov-io/fednow20022/gen/fednow_outgoing_external"
	"github.com/moov-io/fednow20022/gen/pacs_004_001_14"
	"github.com/moov-io/fednow20022/gen/pacs_008_001_13"
	"github.com/moov-io/fednow20022/gen/pain_013_001_11"
	"github.com/moov-io/fednow20022/gen/pain_014_001_11"

	"github.com/stretchr/testify/require"
)

func TestEnhancedMessageDocuments(t *testing.T) {
	cases := []struct {
		name      string
		namespace string
		element   string
		document  func() any
		msgID     func(any) string
	}{
		{
			name:      "pacs.008.001.13",
			namespace: "urn:iso:std:iso:20022:tech:xsd:pacs.008.001.13",
			element:   "FIToFICstmrCdtTrf",
			document:  func() any { return &pacs_008_001_13.Document{} },
			msgID: func(d any) string {
				return string(d.(*pacs_008_001_13.Document).FIToFICstmrCdtTrf.GrpHdr.MsgId)
			},
		},
		{
			name:      "pacs.004.001.14",
			namespace: "urn:iso:std:iso:20022:tech:xsd:pacs.004.001.14",
			element:   "PmtRtr",
			document:  func() any { return &pacs_004_001_14.Document{} },
			msgID: func(d any) string {
				return string(d.(*pacs_004_001_14.Document).PmtRtr.GrpHdr.MsgId)
			},
		},
		{
			name:      "pain.013.001.11",
			namespace: "urn:iso:std:iso:20022:tech:xsd:pain.013.001.11",
			element:   "CdtrPmtActvtnReq",
			document:  func() any { return &pain_013_001_11.Document{} },
			msgID: func(d any) string {
				return string(d.(*pain_013_001_11.Document).CdtrPmtActvtnReq.GrpHdr.MsgId)
			},
		},
		{
			name:      "pain.014.001.11",
			namespace: "urn:iso:std:iso:20022:tech:xsd:pain.014.001.11",
			element:   "CdtrPmtActvtnReqStsRpt",
			document:  func() any { return &pain_014_001_11.Document{} },
			msgID: func(d any) string {
				return string(d.(*pain_014_001_11.Document).CdtrPmtActvtnReqStsRpt.GrpHdr.MsgId)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := `<Document xmlns="` + tc.namespace + `"><` + tc.element + `><GrpHdr><MsgId>msg-1</MsgId></GrpHdr></` + tc.element + `></Document>`

			doc := tc.document()
			require.NoError(t, xml.Unmarshal([]byte(input), doc))
			require.Equal(t, "msg-1", tc.msgID(doc))

			bs, err := xml.Marshal(doc)
			require.NoError(t, err)
			require.Contains(t, string(bs), `<Document xmlns="`+tc.namespace+`"><`+tc.element+`>`)
			require.NotContains(t, string(bs), `<`+tc.element+` xmlns=`)

			again := tc.document()
			require.NoError(t, xml.Unmarshal(bs, again))
			require.Equal(t, "msg-1", tc.msgID(again))
		})
	}
}

func TestEnhancedMessageEnvelopes(t *testing.T) {
	const ns = `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:pacs.008.001.13"><FIToFICstmrCdtTrf>`

	incoming := fednow_incoming_external.FedNowIncoming{
		FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
			FedNowCustomerCreditTransferV2: &fednow_incoming_external.FedNowCustomerCreditTransferV2{
				Document: pacs_008_001_13.Document{
					FIToFICstmrCdtTrf: pacs_008_001_13.FIToFICustomerCreditTransferV13{
						GrpHdr: pacs_008_001_13.GroupHeader131{MsgId: "msg-1"},
					},
				},
			},
		},
	}
	bs, err := xml.Marshal(incoming)
	require.NoError(t, err)
	require.Contains(t, string(bs), ns)

	var decodedIncoming fednow_incoming_external.FedNowIncoming
	require.NoError(t, xml.Unmarshal(bs, &decodedIncoming))
	require.Equal(t, "msg-1", string(decodedIncoming.FedNowIncomingMessage.FedNowCustomerCreditTransferV2.Document.FIToFICstmrCdtTrf.GrpHdr.MsgId))

	outgoing := fednow_outgoing_external.FedNowOutgoing{
		FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
			FedNowCustomerCreditTransferV2: &fednow_outgoing_external.FedNowCustomerCreditTransferV2{
				Document: pacs_008_001_13.Document{
					FIToFICstmrCdtTrf: pacs_008_001_13.FIToFICustomerCreditTransferV13{
						GrpHdr: pacs_008_001_13.GroupHeader131{MsgId: "msg-2"},
					},
				},
			},
		},
	}
	bs, err = xml.Marshal(outgoing)
	require.NoError(t, err)
	require.Contains(t, string(bs), ns)
}
