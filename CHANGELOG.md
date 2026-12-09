## Unreleased

BREAKING CHANGES

- The `ISOTime` types in `gen/camt_060_001_05`, `gen/pacs_008_001_08` and `gen/pacs_009_001_08` are removed. The `xs:time` fields now use the new `fednow.ISOTime` type. Code that converts to the old `ISOTime` types must use `fednow.ISOTime`.

BUG FIXES

- Fix `xs:time` values that were lost when decoding and written as empty elements when encoding. The fields are `TimePeriodDetails1.FrTm` and `ToTm` in camt.060, and `SettlementTimeRequest2.CLSTm`, `TillTm`, `FrTm` and `RjctTm` in pacs.008 and pacs.009.
- `fednow.ISOTime` has `MarshalText`, `UnmarshalText`, `MarshalXML` and `UnmarshalXML`. It writes `hh:mm:ss` with the UTC offset of the value, like `fednow.ISODateTime`. It removes the white space around a value, and it rejects an offset that is out of range (more than 14:00, or more than 59 minutes).
- `fednow.ISOTime` accepts `24:00:00` (midnight at the end of the day), with or without a UTC offset, and writes it back as `24:00:00`. It accepts hour 24 only when the minutes, the seconds and the fraction are zero. Before, a message with this value did not decode.
- `fednow.ISOTime` writes a value that had no UTC offset with no UTC offset. Before, it wrote `+00:00`.
- `fednow.ISOTime` writes the fractional seconds of a value that it read. Before, it did not write them.
- `fednow.ISOTime` returns an error from `MarshalText` if it writes a UTC offset outside -14:00 to +14:00. XML Schema does not allow such an offset.
- `fednow.ISOTime` writes a comma before fractional seconds as a dot, for example `10:51:23,5` is written as `10:51:23.5`. XML Schema uses a dot.
- `fednow.ISOTime` keeps how a value was written in the name of its `time.Location`. A value that is read from text with no UTC offset, with fractional seconds, or with hour 24 has a location that is not `time.UTC`. A comparison with `==`, or `reflect.DeepEqual` against a UTC `time.Time`, can fail for these values. `Zone()` and `String()` show the name.

BUILD

- `scripts/fixup_imports.go` fails when a text replacement matches no file in `gen/`.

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
