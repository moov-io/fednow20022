package fednow_test

import (
	"fmt"
	"testing"

	"github.com/moov-io/fednow20022/pkg/fednow"

	"github.com/stretchr/testify/require"
)

func TestErrorCodes(t *testing.T) {
	ec := fednow.IsError("9910")
	require.NotNil(t, ec)
	require.Equal(t, "9910", ec.Code)
	require.Equal(t, fednow.ErrTemporary, ec.Level)

	ec = fednow.IsError("be07")
	require.NotNil(t, ec)
	require.Equal(t, "BE07", ec.Code)
	require.Equal(t, fednow.ErrFatal, ec.Level)

	ec = fednow.IsError("ac03")
	require.NotNil(t, ec)
	require.Equal(t, "AC03", ec.Code)
	require.Equal(t, fednow.ErrAccountFatal, ec.Level)

	ec = fednow.IsError("AM13")
	require.NotNil(t, ec)
	require.Equal(t, "AM13", ec.Code)
	require.Equal(t, fednow.ErrTemporary, ec.Level)

	ec = fednow.IsError("AM09")
	require.NotNil(t, ec)
	require.Equal(t, "AM09", ec.Code)
	require.Equal(t, fednow.ErrLogic, ec.Level)

	ec = fednow.IsError("")
	require.Nil(t, ec)

	ec = fednow.IsError("9999")
	require.Nil(t, ec)
}

func TestErrorLevel(t *testing.T) {
	// just make sure .Error() doesn't recusively panic
	level := fednow.ErrNetwork
	require.Equal(t, "Network issue", level.Error())
	require.Equal(t, "Network issue", fmt.Sprintf("%v", level))
	require.Equal(t, "Network issue", fmt.Errorf("%w", level).Error())
}

func TestErrorCodes_Source(t *testing.T) {
	// Proprietary TCH RTP codes, some of them for Zelle. FedNow does not
	// define them.
	for _, code := range []string{"1100", "9909", "9910", "9914", "9954", "9964"} {
		ec := fednow.IsError(code)
		require.NotNil(t, ec, code)
		require.Equal(t, fednow.SourceTCHRTP, ec.Source, code)
	}

	// ISO 20022 external status reason codes.
	for _, code := range []string{"AC03", "am04", "NARR", "DS0H", "TK01"} {
		ec := fednow.IsError(code)
		require.NotNil(t, ec, code)
		require.Equal(t, fednow.SourceISO20022, ec.Source, code)
	}

	// The table does not have FedNow-specific codes.
	require.Nil(t, fednow.IsError("E990"))
}
