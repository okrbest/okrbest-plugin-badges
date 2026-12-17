package main

import (
	"bytes"
	"image"
	_ "image/jpeg" // registers JPEG for image.DecodeConfig
	_ "image/png"  // registers PNG for image.DecodeConfig
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// Error IDs of the reward API (specs/018-reward-redemption/contracts/api.md).
const (
	rrErrRewardNameLength        = "rr.rewards.name_length"
	rrErrRewardNameTaken         = "rr.rewards.name_taken"
	rrErrRewardNotFound          = "rr.rewards.not_found"
	rrErrRewardDescriptionLength = "rr.rewards.description_length"
	rrErrRewardEmojiFormat       = "rr.rewards.emoji_format"
	rrErrRewardPriceRange        = "rr.rewards.price_range"
	rrErrRewardStockRange        = "rr.rewards.stock_range"
	rrErrRewardLimitInvalid      = "rr.rewards.limit_invalid"
	rrErrRewardNoteLength        = "rr.rewards.note_length"
	rrErrRewardImageTooLarge     = "rr.rewards.image_too_large"
	rrErrRewardImageType         = "rr.rewards.image_type"

	rrErrRedemptionPointsDisabled  = "rr.redemptions.points_disabled"
	rrErrRedemptionSoldOut         = "rr.redemptions.sold_out"
	rrErrRedemptionLimitReached    = "rr.redemptions.limit_reached"
	rrErrRedemptionNotEnoughPoints = "rr.redemptions.not_enough_points"
	rrErrRedemptionPriceChanged    = "rr.redemptions.price_changed"
	rrErrRedemptionNoHandler       = "rr.redemptions.no_handler"
	rrErrRedemptionReasonRequired  = "rr.redemptions.reason_required"
	rrErrRedemptionNoteLength      = "rr.redemptions.note_length"
	rrErrRedemptionNotFound        = "rr.redemptions.not_found"
	rrErrRedemptionAlreadyDecided  = "rr.redemptions.already_decided"
	rrErrRedemptionOwnRequest      = "rr.redemptions.own_request"
	rrErrRewardManagersInvalid     = "rr.settings.reward_managers_invalid"
)

// Limits of a reward item and a redemption (specs/018-reward-redemption/data-model.md).
const (
	maxRewardNameLength        = 64
	maxRewardDescriptionLength = 500
	maxRewardPrice             = 1_000_000
	maxRewardStock             = 1_000_000
	maxRewardLimitCount        = 100
	maxRewardFulfillNoteLength = 1000
	maxRedemptionNoteLength    = 500
	maxRewardImageBytes        = 1_048_576
	maxRewardImageSide         = 4096
)

// Periods a per person limit counts over.
const (
	rewardPeriodMonth   = "month"
	rewardPeriodQuarter = "quarter"
	rewardPeriodYear    = "year"
)

// rewardPeriodStart is midnight on the first day of now's month, quarter or year in the team's
// time zone, in Unix milliseconds (research R7). It returns false for an unknown period.
func rewardPeriodStart(period string, now time.Time, loc *time.Location) (int64, bool) {
	local := now.In(loc)
	month := local.Month()
	switch period {
	case rewardPeriodMonth:
	case rewardPeriodQuarter:
		month = time.Month((int(month)-1)/3*3 + 1)
	case rewardPeriodYear:
		month = time.January
	default:
		return 0, false
	}
	return time.Date(local.Year(), month, 1, 0, 0, 0, 0, loc).UnixMilli(), true
}

// rewardInput is a reward item as an admin wrote it. Emoji, Stock, LimitCount and LimitPeriod
// are nil when not set.
type rewardInput struct {
	Name        string
	Description string
	Emoji       *string
	Price       int
	Stock       *int
	LimitCount  *int
	LimitPeriod *string
	FulfillNote string
}

// validateRewardInput checks a whole reward item and returns it with the name trimmed and an
// empty emoji as none.
func validateRewardInput(in rewardInput) (rewardInput, *recognitionError) {
	in.Name = strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(in.Name); n < 1 || n > maxRewardNameLength {
		return in, badField(rrErrRewardNameLength, "name")
	}
	if utf8.RuneCountInString(in.Description) > maxRewardDescriptionLength {
		return in, badField(rrErrRewardDescriptionLength, "description")
	}
	if in.Emoji != nil && *in.Emoji == "" {
		in.Emoji = nil
	}
	if in.Emoji != nil && !valueEmojiPattern.MatchString(*in.Emoji) {
		return in, badField(rrErrRewardEmojiFormat, "emoji")
	}
	if in.Price < 1 || in.Price > maxRewardPrice {
		return in, badField(rrErrRewardPriceRange, "price")
	}
	if in.Stock != nil && (*in.Stock < 0 || *in.Stock > maxRewardStock) {
		return in, badField(rrErrRewardStockRange, "stock")
	}
	if !validRewardLimit(in.LimitCount, in.LimitPeriod) {
		return in, badField(rrErrRewardLimitInvalid, "limit_count")
	}
	if utf8.RuneCountInString(in.FulfillNote) > maxRewardFulfillNoteLength {
		return in, badField(rrErrRewardNoteLength, "fulfill_note")
	}
	return in, nil
}

// validRewardLimit says the count and period are both unset, or a count of 1 to 100 per known period.
func validRewardLimit(count *int, period *string) bool {
	if count == nil && period == nil {
		return true
	}
	if count == nil || period == nil || *count < 1 || *count > maxRewardLimitCount {
		return false
	}
	_, ok := rewardPeriodStart(*period, time.Now(), time.UTC)
	return ok
}

// validateRedemptionNote checks an approval note, fulfill memo or rejection reason. A reason is
// required and must not be blank.
func validateRedemptionNote(note string, required bool) *recognitionError {
	if utf8.RuneCountInString(note) > maxRedemptionNoteLength {
		return badField(rrErrRedemptionNoteLength, "note")
	}
	if required && strings.TrimSpace(note) == "" {
		return badField(rrErrRedemptionReasonRequired, "reason")
	}
	return nil
}

// checkRewardImage checks an uploaded item image by its content, not its name: at most 1MB, a
// PNG or JPEG that opens, and at most 4,096px a side (research R10). It returns the content type.
func checkRewardImage(data []byte) (string, *recognitionError) {
	if len(data) > maxRewardImageBytes {
		return "", &recognitionError{id: rrErrRewardImageTooLarge, status: http.StatusRequestEntityTooLarge, field: "image"}
	}
	badType := &recognitionError{id: rrErrRewardImageType, status: http.StatusUnsupportedMediaType, field: "image"}
	if len(data) == 0 {
		return "", badType
	}
	contentType := http.DetectContentType(data)
	if contentType != "image/png" && contentType != "image/jpeg" {
		return "", badType
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || "image/"+format != contentType {
		return "", badType
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxRewardImageSide || cfg.Height > maxRewardImageSide {
		return "", badType
	}
	return contentType, nil
}
