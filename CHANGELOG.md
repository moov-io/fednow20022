## Unreleased

## v0.8.0 (Released 2026-12-22)

BREAKING CHANGES

- `fednowtest.FlipMessageDirection` returns `nil` and an error that matches the new `fednowtest.ErrUnsupportedMessage` when the message is not supported, or when the root element is not `FedNowIncoming` or `FedNowOutgoing`. If the root element cannot be read, or if a `FedNowIncoming` or `FedNowOutgoing` envelope does not decode, it returns a decode error. Before, it returned the input without a change and no error. (#83)

BUG FIXES

- Write the `xmlns="urn:fednow:outgoing:v001"` attribute on the `FedNowOutgoing` root element. Before, the encoder wrote `<FedNowOutgoing>` with no namespace, so the XML did not validate against `xsd/fednow-outgoing_external.xsd`. `scripts/fixup_imports.go` now writes `gen/fednow_outgoing_external/marshal.go`, and it also writes the `marshal.go` files of `gen/fednow_incoming_external` and `gen/head_001_001_02`, so a clean generation keeps them. (#81)
- Keep the content of the `<Data>` element in admi.998. `SupplementaryDataEnvelope1` in `gen/admi_998_001_02` has a new `InnerXML` field, so the participant file is not lost when the message is decoded and written again. Decode `InnerXML` with `xml.Unmarshal` into `sup_FedNowParticipantFile_admi_998_001_02.Document` to read the participant file. (#81)


## v0.7.1 (Released 2026-12-22)

BUG FIXES

- Write the `xmlns` attribute on the `Document` element of the enhanced messages (pacs.008.001.13, pacs.004.001.14, pain.013.001.11 and pain.014.001.11). Their `Document` was written without the `xmlns` attribute, so the message was not in the ISO 20022 namespace. It is now written with the namespace, like the other messages. (#79)
- `fednowtest.FlipMessageDirection` flips the FedNowPaymentReturnV2, FedNowCustomerCreditTransferV2, FedNowRequestForPaymentV2 and FedNowRequestForPaymentResponseV2 messages. Before, it returned these messages without a change. (#80)

BUILD

- Update the GitHub Actions workflow dependencies. (#78)

## v0.7.0 (Released 2026-12-15)

IMPROVEMENTS

- Add the enhanced (V2) messages to the incoming and outgoing envelopes: FedNowCustomerCreditTransferV2 (pacs.008.001.13), FedNowPaymentReturnV2 (pacs.004.001.14), FedNowRequestForPaymentV2 (pain.013.001.11) and FedNowRequestForPaymentResponseV2 (pain.014.001.11). The original message types do not change. (#77)

## v0.6.0 (Released 2026-12-10)

BREAKING CHANGES

- The `ISOTime` types in `gen/camt_060_001_05`, `gen/pacs_008_001_08` and `gen/pacs_009_001_08` are removed. The `xs:time` fields now use the new `fednow.ISOTime` type. Code that converts to the old `ISOTime` types must use `fednow.ISOTime`. (#75)

BUG FIXES

- Fix `xs:time` values that were lost when decoding and written as empty elements when encoding. The fields are `TimePeriodDetails1.FrTm` and `ToTm` in camt.060, and `SettlementTimeRequest2.CLSTm`, `TillTm`, `FrTm` and `RjctTm` in pacs.008 and pacs.009. (#75)
- `fednow.ISOTime` has `MarshalText`, `UnmarshalText`, `MarshalXML` and `UnmarshalXML`. It writes `hh:mm:ss` with the UTC offset of the value, like `fednow.ISODateTime`. It removes the white space around a value, and it rejects an offset that is out of range (more than 14:00, or more than 59 minutes). (#75)
- `fednow.ISOTime` accepts `24:00:00` (midnight at the end of the day), with or without a UTC offset. It accepts hour 24 only when the minutes, the seconds and the fraction are zero. Before, a message with this value did not decode. It writes `00:00:00` with the UTC offset of the value. The XML for other `xs:time` values does not change: `hh:mm:ss` with a UTC offset and with no fractional seconds. (#76)

BUILD

- `scripts/fixup_imports.go` fails when a text replacement matches no file in `gen/`. (#75)
- Use Dependabot for GitHub Actions updates, and update the zizmor workflow pin. (#73, #74)

## v0.5.0 (Released 2026-12-02)

BREAKING CHANGES

- `fednow.ISODate` and `fednow.ISODateTime`: `MarshalText` now returns `([]byte, error)`, not `(string, error)`, so these types implement `encoding.TextMarshaler`. Code that uses the result as a `string` must convert it with `string(...)`. (#70)

IMPROVEMENTS

- `fednow.ISODate` and `fednow.ISODateTime` have `UnmarshalText`, so they also implement `encoding.TextUnmarshaler`. The XML output does not change. `encoding/json` now writes these types as strings (for example `"2019-03-21"`), not `{}`. (#70)
- `fednow.ErrorCode` has a `Source` field. The numeric TCH RTP codes (1100 and 9909 to 9964) are `SourceTCHRTP`. The other codes are `SourceISO20022`. These codes are not FedNow codes, and `IsError` returns nil for FedNow-specific codes. No codes were removed or renamed. (#71)

BUILD

- Pin the code generator (`moovio_xsd2go`) and `goimports` in the makefile and in `scripts/generate.sh`, so that `make generate` makes the committed `gen/` code. (#67)
- Add `make check-generate` and a "Generated code" CI job. The job fails if `make generate` changes `gen/`. (#67)
- Generation removes the unused, unexported `innerXml` fields from `gen/`, so `go vet ./...` passes. Decoding and encoding do not change. (#68)
- Update the Go dependencies to their latest versions

DOCUMENTATION

- README: add installation, a quick start, the supported messages, the envelopes, the helpers, validation with the bundled XSD files and the steps to generate the Go code. (#69)
- Add tested examples that build a pacs.008 and parse a pacs.002 and an admi.002. (#69)

For v0.2.0 to v0.4.1, see the [GitHub releases](https://github.com/moov-io/fednow20022/releases).

## v0.1.0 (Released 2024-11-22)

INITIAL RELEASE

This is the first release of moov-io/fednow20022 so please try it out and give us some feedback! Let us know what works and doesn't for your usecase.
Join our slack channel (`#fednow`) on the [moov-io slack](https://slack.moov.io/) to have an interactive discussion about the development of the project.
