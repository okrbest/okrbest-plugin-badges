package main

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Error IDs of the points admin API (specs/019-audit-adjustment/contracts/api.md).
const (
	rrErrAdjustAmountInvalid       = "rr.adjust.amount_invalid"
	rrErrAdjustReasonRequired      = "rr.adjust.reason_required"
	rrErrAdjustReasonLength        = "rr.adjust.reason_length"
	rrErrAdjustSelf                = "rr.adjust.self"
	rrErrAdjustNotEnoughRedeemable = "rr.adjust.not_enough_redeemable"
	rrErrPointsPersonNotFound      = "rr.points.person_not_found"
)

// Adjustment limits (specs/019-audit-adjustment/data-model.md, 조정 규칙).
const (
	maxAdjustmentPoints       = 100000
	maxAdjustmentReasonLength = 500
)

// adjustmentKeyPattern: the request key the adjust dialog makes when it opens, 26 to 64 characters
// (contracts/api.md). The audit log column holds 64.
var adjustmentKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{26,64}$`)

// validateAdjustment checks an adjustment request and returns the reason without surrounding
// spaces. The amount is checked before the reason; a bad request key is a bad request.
func validateAdjustment(delta int, reason, requestKey string) (string, *recognitionError) {
	if !adjustmentKeyPattern.MatchString(requestKey) {
		return "", badField(rrErrRequestInvalid, "")
	}
	if delta == 0 || delta > maxAdjustmentPoints || delta < -maxAdjustmentPoints {
		return "", badField(rrErrAdjustAmountInvalid, "delta")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return "", badField(rrErrAdjustReasonRequired, "reason")
	}
	if utf8.RuneCountInString(reason) > maxAdjustmentReasonLength {
		return "", badField(rrErrAdjustReasonLength, "reason")
	}
	return reason, nil
}
