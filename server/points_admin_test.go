package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateAdjustment(t *testing.T) {
	key := strings.Repeat("k", 26)
	for _, tc := range []struct {
		name   string
		delta  int
		reason string
		key    string
		id     string
		field  string
	}{
		{name: "smallest increase", delta: 1, reason: "r", key: key},
		{name: "largest increase", delta: 100000, reason: "r", key: key},
		{name: "largest decrease", delta: -100000, reason: "r", key: key},
		{name: "zero", delta: 0, reason: "r", key: key, id: rrErrAdjustAmountInvalid, field: "delta"},
		{name: "too large", delta: 100001, reason: "r", key: key, id: rrErrAdjustAmountInvalid, field: "delta"},
		{name: "too small", delta: -100001, reason: "r", key: key, id: rrErrAdjustAmountInvalid, field: "delta"},
		{name: "empty reason", delta: 1, reason: "", key: key, id: rrErrAdjustReasonRequired, field: "reason"},
		{name: "blank reason", delta: 1, reason: " \n\t", key: key, id: rrErrAdjustReasonRequired, field: "reason"},
		{name: "500 characters", delta: 1, reason: strings.Repeat("가", 500), key: key},
		{name: "500 characters after trimming", delta: 1, reason: "  " + strings.Repeat("가", 500) + "  ", key: key},
		{name: "501 characters", delta: 1, reason: strings.Repeat("가", 501), key: key, id: rrErrAdjustReasonLength, field: "reason"},
		{name: "no request key", delta: 1, reason: "r", key: "", id: rrErrRequestInvalid},
		{name: "25 character key", delta: 1, reason: "r", key: strings.Repeat("k", 25), id: rrErrRequestInvalid},
		{name: "26 character key", delta: 1, reason: "r", key: strings.Repeat("k", 26)},
		{name: "64 character key", delta: 1, reason: "r", key: strings.Repeat("k", 64)},
		{name: "65 character key", delta: 1, reason: "r", key: strings.Repeat("k", 65), id: rrErrRequestInvalid},
		{name: "key with a space", delta: 1, reason: "r", key: strings.Repeat("k", 25) + " ", id: rrErrRequestInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reason, e := validateAdjustment(tc.delta, tc.reason, tc.key)
			if tc.id == "" {
				require.Nil(t, e)
				require.Equal(t, strings.TrimSpace(tc.reason), reason)
				return
			}
			require.NotNil(t, e)
			require.Equal(t, tc.id, e.id)
			require.Equal(t, 400, e.status)
			require.Equal(t, tc.field, e.field)
		})
	}
}
