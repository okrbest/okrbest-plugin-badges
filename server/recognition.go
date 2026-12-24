package main

import (
	"net/http"

	"github.com/mattermost/mattermost/server/public/model"
)

// recognitionAccess is what a user may do with one team's recognition settings and values.
type recognitionAccess struct {
	// member may read the settings and the active values.
	member bool
	// admin may change the settings and manage values. Team admins and system admins hold
	// manage_team; system admins do even when they are not members of the team.
	admin bool
}

func (p *Plugin) recognitionAccessFor(userID, teamID string) recognitionAccess {
	if userID == "" || teamID == "" {
		return recognitionAccess{}
	}
	// A deactivated account has no access, whatever roles it still holds (specs/030-security-privacy).
	if !p.accountInUse(userID) {
		return recognitionAccess{}
	}
	if p.API.HasPermissionToTeam(userID, teamID, model.PermissionManageTeam) {
		return recognitionAccess{member: true, admin: true}
	}
	tm, appErr := p.API.GetTeamMember(teamID, userID)
	if appErr != nil || tm == nil || tm.DeleteAt != 0 {
		return recognitionAccess{}
	}
	return recognitionAccess{member: true}
}

// accountInUse reports whether the account exists and is not deactivated. When the host cannot
// say, the answer is no.
func (p *Plugin) accountInUse(userID string) bool {
	u, appErr := p.API.GetUser(userID)
	return appErr == nil && u != nil && u.DeleteAt == 0
}

// Error IDs of the recognition API (specs/007-recognition-foundation/contracts/api.md).
const (
	rrErrRequestInvalid    = "rr.request.invalid"
	rrErrChannelInvalid    = "rr.settings.channel_invalid"
	rrErrTimezoneInvalid   = "rr.settings.timezone_invalid"
	rrErrNameLength        = "rr.values.name_length"
	rrErrDescriptionLength = "rr.values.description_length"
	rrErrEmojiFormat       = "rr.values.emoji_format"
	rrErrForbidden         = "rr.forbidden"
	rrErrValueNotFound     = "rr.values.not_found"
	rrErrNameTaken         = "rr.values.name_taken"
	rrErrActiveLimit       = "rr.values.active_limit"
	rrErrTotalLimit        = "rr.values.total_limit"
	rrErrOrderMismatch     = "rr.values.order_mismatch"
	rrErrInternal          = "rr.internal"

	rrErrRecognitionNotFound = "rr.recognitions.not_found"
	rrErrCosignNotAllowed    = "rr.recognitions.cosign_not_allowed"
	rrErrNotSender           = "rr.recognitions.not_sender"
	rrErrEditWindowClosed    = "rr.recognitions.edit_window_closed"

	rrErrLeaderDutyInvalid = "rr.leader_duty.invalid"

	rrErrThanksTimeInvalid = "rr.settings.thanks_time_invalid"
	rrErrThanksTimeOrder   = "rr.settings.thanks_time_order"

	rrErrCelebrationsCSVHeader   = "rr.celebrations.csv_header"
	rrErrCelebrationsCSVTooLarge = "rr.celebrations.csv_too_large"
	rrErrNotFound                = "rr.not_found"
	rrErrCelebrationsCannotCheer = "rr.celebrations.cannot_cheer"
	rrErrCelebrationsOwnCard     = "rr.celebrations.own_card"
	rrErrCelebrationsMessage     = "rr.celebrations.message"
	rrErrCelebrationsCannotPost  = "rr.celebrations.cannot_post"
)

// recognitionErrorKeys maps each API error ID to its server message key.
var recognitionErrorKeys = map[string]string{
	rrErrRequestInvalid:    "badges.server.rr.request_invalid",
	rrErrChannelInvalid:    "badges.server.rr.channel_invalid",
	rrErrTimezoneInvalid:   "badges.server.rr.timezone_invalid",
	rrErrNameLength:        "badges.server.rr.name_length",
	rrErrDescriptionLength: "badges.server.rr.description_length",
	rrErrEmojiFormat:       "badges.server.rr.emoji_format",
	rrErrForbidden:         "badges.server.rr.forbidden",
	rrErrValueNotFound:     "badges.server.rr.value_not_found",
	rrErrNameTaken:         "badges.server.rr.name_taken",
	rrErrActiveLimit:       "badges.server.rr.active_limit",
	rrErrTotalLimit:        "badges.server.rr.total_limit",
	rrErrOrderMismatch:     "badges.server.rr.order_mismatch",
	rrErrInternal:          "badges.server.rr.internal",

	rrErrRecognitionNotFound: "badges.server.rr.recognition_not_found",
	rrErrCosignNotAllowed:    "badges.server.rr.cosign_not_allowed",
	rrErrNotSender:           "badges.server.rr.not_sender",
	rrErrEditWindowClosed:    "badges.server.rr.edit_window_closed",

	rrErrLeaderDutyInvalid: "badges.server.rr.leader_duty_invalid",

	rrErrThanksTimeInvalid: "badges.server.rr.thanks_time_invalid",
	rrErrThanksTimeOrder:   "badges.server.rr.thanks_time_order",

	rrErrCelebrationsCSVHeader:   "badges.server.rr.celebrations_csv_header",
	rrErrCelebrationsCSVTooLarge: "badges.server.rr.celebrations_csv_too_large",
	rrErrNotFound:                "badges.server.rr.not_found",
	rrErrCelebrationsCannotCheer: "badges.server.rr.celebrations_cannot_cheer",
	rrErrCelebrationsOwnCard:     "badges.server.rr.celebrations_own_card",
	rrErrCelebrationsMessage:     "badges.server.rr.celebrations_message",
	rrErrCelebrationsCannotPost:  "badges.server.rr.celebrations_cannot_post",

	rrErrRewardNameLength:          "badges.server.rr.rewards_name_length",
	rrErrRewardNameTaken:           "badges.server.rr.rewards_name_taken",
	rrErrRewardDescriptionLength:   "badges.server.rr.rewards_description_length",
	rrErrRewardEmojiFormat:         "badges.server.rr.rewards_emoji_format",
	rrErrRewardPriceRange:          "badges.server.rr.rewards_price_range",
	rrErrRewardStockRange:          "badges.server.rr.rewards_stock_range",
	rrErrRewardLimitInvalid:        "badges.server.rr.rewards_limit_invalid",
	rrErrRewardNoteLength:          "badges.server.rr.rewards_note_length",
	rrErrRewardNotFound:            "badges.server.rr.rewards_not_found",
	rrErrRewardImageTooLarge:       "badges.server.rr.rewards_image_too_large",
	rrErrRewardImageType:           "badges.server.rr.rewards_image_type",
	rrErrRedemptionPointsDisabled:  "badges.server.rr.redemptions_points_disabled",
	rrErrRedemptionSoldOut:         "badges.server.rr.redemptions_sold_out",
	rrErrRedemptionLimitReached:    "badges.server.rr.redemptions_limit_reached",
	rrErrRedemptionNotEnoughPoints: "badges.server.rr.redemptions_not_enough_points",
	rrErrRedemptionPriceChanged:    "badges.server.rr.redemptions_price_changed",
	rrErrRedemptionNoHandler:       "badges.server.rr.redemptions_no_handler",
	rrErrRedemptionReasonRequired:  "badges.server.rr.redemptions_reason_required",
	rrErrRedemptionNoteLength:      "badges.server.rr.redemptions_note_length",
	rrErrRedemptionNotFound:        "badges.server.rr.redemptions_not_found",
	rrErrRedemptionAlreadyDecided:  "badges.server.rr.redemptions_already_decided",
	rrErrSettlementEmpty:           "badges.server.rr.settlement_empty",
	rrErrSettlementManagersInvalid: "badges.server.rr.settings_settlement_managers_invalid",
	rrErrRedemptionOwnRequest:      "badges.server.rr.redemptions_own_request",
	rrErrRewardManagersInvalid:     "badges.server.rr.settings_reward_managers_invalid",

	rrErrAdjustAmountInvalid:       "badges.server.rr.adjust_amount_invalid",
	rrErrAdjustReasonRequired:      "badges.server.rr.adjust_reason_required",
	rrErrAdjustReasonLength:        "badges.server.rr.adjust_reason_length",
	rrErrAdjustSelf:                "badges.server.rr.adjust_self",
	rrErrAdjustNotEnoughRedeemable: "badges.server.rr.adjust_not_enough_redeemable",
	rrErrPointsPersonNotFound:      "badges.server.rr.points_person_not_found",
	rrErrReviewNoteLength:          "badges.server.rr.reviews_note_length",
	rrErrReviewSelf:                "badges.server.rr.reviews_self",
	rrErrReviewAlreadyReviewed:     "badges.server.rr.reviews_already_reviewed",
	rrErrReviewNotListed:           "badges.server.rr.reviews_not_listed",
	rrErrDepartedReturned:          "badges.server.rr.departed_returned",
	rrErrDepartedChanged:           "badges.server.rr.departed_changed",
	rrErrDepartedRecent:            "badges.server.rr.departed_recent",
	rrErrDepartedSelf:              "badges.server.rr.departed_self",

	rrErrAwardNotFound:          "badges.server.rr.awards.error.not_found",
	rrErrAwardNameLength:        "badges.server.rr.awards.error.name_length",
	rrErrAwardDescriptionLength: "badges.server.rr.awards.error.description_length",
	rrErrAwardPeriodInvalid:     "badges.server.rr.awards.error.period_invalid",
	rrErrAwardStartPast:         "badges.server.rr.awards.error.start_past",
	rrErrAwardScopeInvalid:      "badges.server.rr.awards.error.scope_invalid",
	rrErrAwardBadgeInvalid:      "badges.server.rr.awards.error.badge_invalid",
	rrErrAwardCommitteeInvalid:  "badges.server.rr.awards.error.committee_invalid",
	rrErrAwardEnded:             "badges.server.rr.awards.error.ended",
	rrErrAwardClosed:            "badges.server.rr.awards.error.closed",
	rrErrAwardNotEligible:       "badges.server.rr.awards.error.not_eligible",
	rrErrAwardNomineeSelf:       "badges.server.rr.awards.error.nominee_self",
	rrErrAwardNomineeInvalid:    "badges.server.rr.awards.error.nominee_invalid",
	rrErrAwardReasonLength:      "badges.server.rr.awards.error.reason_length",
	rrErrAwardStillOpen:         "badges.server.rr.awards.error.still_open",
	rrErrAwardAlreadyDecided:    "badges.server.rr.awards.error.already_decided",
	rrErrAwardWinnerSelf:        "badges.server.rr.awards.error.winner_self",
	rrErrAwardWinnersInvalid:    "badges.server.rr.awards.error.winners_invalid",
	rrErrAwardChannelRequired:   "badges.server.rr.awards.error.channel_required",
	rrErrAwardVoteDaysInvalid:   "badges.server.rr.awards.error.vote_days_invalid",
	rrErrAwardBonusInvalid:      "badges.server.rr.awards.error.bonus_invalid",
	rrErrAwardBonusPointsOff:    "badges.server.rr.awards.error.bonus_points_off",
	rrErrAwardNotVoting:         "badges.server.rr.awards.error.not_voting",
	rrErrAwardVoteSelf:          "badges.server.rr.awards.error.vote_self",
	rrErrAwardCandidateInvalid:  "badges.server.rr.awards.error.candidate_invalid",
	rrErrDepartedNoteLength:     "badges.server.rr.departed_note_length",
	rrErrFeedbackNotFound:       "badges.server.rr.feedback.error.not_found",
	rrErrFeedbackTopicLength:    "badges.server.rr.feedback.error.topic_length",
	rrErrFeedbackAsksInvalid:    "badges.server.rr.feedback.error.asks_invalid",
	rrErrFeedbackAskNotAllowed:  "badges.server.rr.feedback.error.ask_not_allowed",
	rrErrFeedbackDueInvalid:     "badges.server.rr.feedback.error.due_invalid",
	rrErrFeedbackSourceInvalid:  "badges.server.rr.feedback.error.source_invalid",
	rrErrFeedbackTooManyOpen:    "badges.server.rr.feedback.error.too_many_open",
	rrErrFeedbackStrengths:      "badges.server.rr.feedback.error.strengths_length",
	rrErrFeedbackSuggestions:    "badges.server.rr.feedback.error.suggestions_length",
	rrErrFeedbackClosed:         "badges.server.rr.feedback.error.closed",
	rrErrFeedbackAnswered:       "badges.server.rr.feedback.error.answered",
	rrErrFeedbackReceiver:       "badges.server.rr.feedback.error.receiver_invalid",
	rrErrFeedbackPublishDone:    "badges.server.rr.feedback.error.publish_done",
	rrErrFeedbackNoChannel:      "badges.server.rr.feedback.error.no_channel",
	rrErrFeedbackGiverGone:      "badges.server.rr.feedback.error.giver_inactive",
	rrErrFeedbackReceiverGone:   "badges.server.rr.feedback.error.receiver_inactive",
	rrErrFeedbackPublishFailed:  "badges.server.rr.feedback.error.publish_failed",
	rrErrAnalyticsRange:         "badges.server.rr.analytics.error.range_invalid",
	rrErrAnalyticsUnit:          "badges.server.rr.analytics.error.unit_invalid",
	rrErrAnalyticsTooFew:        "badges.server.rr.analytics.error.too_few",
}

// recognitionError is an expected failure of a recognition API request.
type recognitionError struct {
	id     string
	status int
	// field names the request field at fault, for input errors.
	field string
	// existing is the value that already has the requested name, for rr.values.name_taken.
	existing any
}

func (p *Plugin) writeRecognitionError(w http.ResponseWriter, userID string, e recognitionError) {
	key, ok := recognitionErrorKeys[e.id]
	if !ok {
		key = recognitionErrorKeys[rrErrInternal]
	}
	p.writeAPIError(w, &APIErrorResponse{
		ID:            e.id,
		Message:       p.userT(userID)(key),
		StatusCode:    e.status,
		Field:         e.field,
		ExistingValue: e.existing,
	})
}

// writeRecognitionInternalError logs the cause and answers without it.
func (p *Plugin) writeRecognitionInternalError(w http.ResponseWriter, userID string, err error) {
	p.mm.Log.Error("Recognition request failed", "error", err.Error())
	p.writeRecognitionError(w, userID, recognitionError{id: rrErrInternal, status: http.StatusInternalServerError})
}
