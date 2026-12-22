package fednowtest

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"

	"github.com/moov-io/fednow20022/gen/fednow_incoming_external"
	"github.com/moov-io/fednow20022/gen/fednow_outgoing_external"
)

// ErrUnsupportedMessage is the error that FlipMessageDirection returns when
// the root element is not FedNowIncoming or FedNowOutgoing, or when the
// envelope has a message that FlipMessageDirection does not support.
var ErrUnsupportedMessage = errors.New("unsupported message")

// FlipMessageDirection will attempt to switch XML messages from incoming to outgoing and vice-versa.
// This is needed so we can receive out own originated messages (e.g. pacs.008)
//
// FlipMessageDirection supports these messages in both directions:
// FedNowMessageReject, FedNowParticipantBroadcast (FedNowBroadcast in the
// outgoing envelope), FedNowReceiptAcknowledgement, FedNowInformationRequest,
// FedNowAdditionalPaymentInformation, FedNowInformationRequestResponse,
// FedNowRequestForPaymentCancellationRequestResponse,
// FedNowReturnRequestResponse, FedNowRequestForPaymentCancellationRequest,
// FedNowReturnRequest, FedNowPaymentStatus, FedNowPaymentReturn,
// FedNowCustomerCreditTransfer, FedNowInstitutionCreditTransfer,
// FedNowPaymentStatusRequest, FedNowRequestForPayment,
// FedNowRequestForPaymentResponse, FedNowPaymentReturnV2,
// FedNowCustomerCreditTransferV2, FedNowRequestForPaymentV2 and
// FedNowRequestForPaymentResponseV2.
//
// For other messages, for example the camt.052 reports, the camt.054
// notification, admi.011, admi.998, admi.006, camt.060 and the key exchange
// messages, and for input whose root element is not FedNowIncoming or
// FedNowOutgoing, FlipMessageDirection returns nil and an error that matches
// ErrUnsupportedMessage.
//
// If the root element cannot be read, or if a FedNowIncoming or
// FedNowOutgoing envelope does not decode, FlipMessageDirection returns nil
// and a decode error.
func FlipMessageDirection(input []byte) ([]byte, error) {
	root, err := rootElement(input)
	if err != nil {
		return nil, fmt.Errorf("FlipMessageDirection: %w", err)
	}

	switch root {
	case "FedNowOutgoing":
		return flipOutgoing(input)
	case "FedNowIncoming":
		return flipIncoming(input)
	}
	return nil, fmt.Errorf("%w: the root element is %s, not FedNowIncoming or FedNowOutgoing", ErrUnsupportedMessage, root)
}

// rootElement returns the local name of the root element of input.
func rootElement(input []byte) (string, error) {
	dec := xml.NewDecoder(bytes.NewReader(input))
	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return "", errors.New("no root element")
			}
			return "", err
		}
		if start, ok := tok.(xml.StartElement); ok {
			return start.Name.Local, nil
		}
	}
}

func flipOutgoing(input []byte) ([]byte, error) {
	var fednowOutgoingDoc fednow_outgoing_external.FedNowOutgoing
	if err := xml.Unmarshal(input, &fednowOutgoingDoc); err != nil {
		return nil, fmt.Errorf("FlipMessageDirection: %w", err)
	}
	// Convert the message into a FedNowIncomingMessage
	switch {
	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowMessageReject != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowMessageReject
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowMessageReject: &fednow_incoming_external.FedNowMessageReject{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowBroadcast != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowBroadcast
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowParticipantBroadcast: &fednow_incoming_external.FedNowParticipantBroadcast{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowReceiptAcknowledgement != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowReceiptAcknowledgement
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowReceiptAcknowledgement: &fednow_incoming_external.FedNowReceiptAcknowledgement{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowInformationRequest != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowInformationRequest
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowInformationRequest: &fednow_incoming_external.FedNowInformationRequest{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowAdditionalPaymentInformation != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowAdditionalPaymentInformation
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowAdditionalPaymentInformation: &fednow_incoming_external.FedNowAdditionalPaymentInformation{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowInformationRequestResponse != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowInformationRequestResponse
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowInformationRequestResponse: &fednow_incoming_external.FedNowInformationRequestResponse{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPaymentCancellationRequestResponse != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPaymentCancellationRequestResponse
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowRequestForPaymentCancellationRequestResponse: &fednow_incoming_external.FedNowRequestForPaymentCancellationRequestResponse{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowReturnRequestResponse != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowReturnRequestResponse
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowReturnRequestResponse: &fednow_incoming_external.FedNowReturnRequestResponse{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPaymentCancellationRequest != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPaymentCancellationRequest
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowRequestForPaymentCancellationRequest: &fednow_incoming_external.FedNowRequestForPaymentCancellationRequest{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowReturnRequest != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowReturnRequest
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowReturnRequest: &fednow_incoming_external.FedNowReturnRequest{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowPaymentStatus != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowPaymentStatus
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowPaymentStatus: &fednow_incoming_external.FedNowPaymentStatus{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowPaymentReturn != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowPaymentReturn
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowPaymentReturn: &fednow_incoming_external.FedNowPaymentReturn{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowCustomerCreditTransfer != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowCustomerCreditTransfer
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowCustomerCreditTransfer: &fednow_incoming_external.FedNowCustomerCreditTransfer{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowInstitutionCreditTransfer != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowInstitutionCreditTransfer
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowInstitutionCreditTransfer: &fednow_incoming_external.FedNowInstitutionCreditTransfer{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowPaymentStatusRequest != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowPaymentStatusRequest
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowPaymentStatusRequest: &fednow_incoming_external.FedNowPaymentStatusRequest{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPayment != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPayment
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowRequestForPayment: &fednow_incoming_external.FedNowRequestForPayment{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPaymentResponse != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPaymentResponse
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowRequestForPaymentResponse: &fednow_incoming_external.FedNowRequestForPaymentResponse{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowPaymentReturnV2 != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowPaymentReturnV2
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowPaymentReturnV2: &fednow_incoming_external.FedNowPaymentReturnV2{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowCustomerCreditTransferV2 != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowCustomerCreditTransferV2
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowCustomerCreditTransferV2: &fednow_incoming_external.FedNowCustomerCreditTransferV2{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPaymentV2 != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPaymentV2
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowRequestForPaymentV2: &fednow_incoming_external.FedNowRequestForPaymentV2{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPaymentResponseV2 != nil:
		msg := fednowOutgoingDoc.FedNowOutgoingMessage.FedNowRequestForPaymentResponseV2
		return xml.Marshal(fednow_incoming_external.FedNowIncoming{
			FedNowIncomingMessage: fednow_incoming_external.FedNowIncomingMessage{
				FedNowRequestForPaymentResponseV2: &fednow_incoming_external.FedNowRequestForPaymentResponseV2{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})
	}

	return nil, fmt.Errorf("%w: FlipMessageDirection cannot flip this outgoing message", ErrUnsupportedMessage)
}

func flipIncoming(input []byte) ([]byte, error) {
	var fednowIncomingDoc fednow_incoming_external.FedNowIncoming
	if err := xml.Unmarshal(input, &fednowIncomingDoc); err != nil {
		return nil, fmt.Errorf("FlipMessageDirection: %w", err)
	}
	// Convert the message into a FedNowOutgoing
	switch {
	case fednowIncomingDoc.FedNowIncomingMessage.FedNowMessageReject != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowMessageReject
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowMessageReject: &fednow_outgoing_external.FedNowMessageReject{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowParticipantBroadcast != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowParticipantBroadcast
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowBroadcast: &fednow_outgoing_external.FedNowBroadcast{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowReceiptAcknowledgement != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowReceiptAcknowledgement
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowReceiptAcknowledgement: &fednow_outgoing_external.FedNowReceiptAcknowledgement{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowInformationRequest != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowInformationRequest
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowInformationRequest: &fednow_outgoing_external.FedNowInformationRequest{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowAdditionalPaymentInformation != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowAdditionalPaymentInformation
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowAdditionalPaymentInformation: &fednow_outgoing_external.FedNowAdditionalPaymentInformation{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowInformationRequestResponse != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowInformationRequestResponse
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowInformationRequestResponse: &fednow_outgoing_external.FedNowInformationRequestResponse{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPaymentCancellationRequestResponse != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPaymentCancellationRequestResponse
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowRequestForPaymentCancellationRequestResponse: &fednow_outgoing_external.FedNowRequestForPaymentCancellationRequestResponse{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowReturnRequestResponse != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowReturnRequestResponse
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowReturnRequestResponse: &fednow_outgoing_external.FedNowReturnRequestResponse{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPaymentCancellationRequest != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPaymentCancellationRequest
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowRequestForPaymentCancellationRequest: &fednow_outgoing_external.FedNowRequestForPaymentCancellationRequest{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowReturnRequest != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowReturnRequest
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowReturnRequest: &fednow_outgoing_external.FedNowReturnRequest{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowPaymentStatus != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowPaymentStatus
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowPaymentStatus: &fednow_outgoing_external.FedNowPaymentStatus{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowPaymentReturn != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowPaymentReturn
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowPaymentReturn: &fednow_outgoing_external.FedNowPaymentReturn{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowCustomerCreditTransfer != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowCustomerCreditTransfer
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowCustomerCreditTransfer: &fednow_outgoing_external.FedNowCustomerCreditTransfer{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowInstitutionCreditTransfer != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowInstitutionCreditTransfer
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowInstitutionCreditTransfer: &fednow_outgoing_external.FedNowInstitutionCreditTransfer{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowPaymentStatusRequest != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowPaymentStatusRequest
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowPaymentStatusRequest: &fednow_outgoing_external.FedNowPaymentStatusRequest{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPayment != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPayment
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowRequestForPayment: &fednow_outgoing_external.FedNowRequestForPayment{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPaymentResponse != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPaymentResponse
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowRequestForPaymentResponse: &fednow_outgoing_external.FedNowRequestForPaymentResponse{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowPaymentReturnV2 != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowPaymentReturnV2
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowPaymentReturnV2: &fednow_outgoing_external.FedNowPaymentReturnV2{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowCustomerCreditTransferV2 != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowCustomerCreditTransferV2
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowCustomerCreditTransferV2: &fednow_outgoing_external.FedNowCustomerCreditTransferV2{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPaymentV2 != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPaymentV2
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowRequestForPaymentV2: &fednow_outgoing_external.FedNowRequestForPaymentV2{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})

	case fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPaymentResponseV2 != nil:
		msg := fednowIncomingDoc.FedNowIncomingMessage.FedNowRequestForPaymentResponseV2
		return xml.Marshal(fednow_outgoing_external.FedNowOutgoing{
			FedNowOutgoingMessage: fednow_outgoing_external.FedNowOutgoingMessage{
				FedNowRequestForPaymentResponseV2: &fednow_outgoing_external.FedNowRequestForPaymentResponseV2{
					AppHdr:   msg.AppHdr,
					Document: msg.Document,
				},
			},
		})
	}

	return nil, fmt.Errorf("%w: FlipMessageDirection cannot flip this incoming message", ErrUnsupportedMessage)
}
