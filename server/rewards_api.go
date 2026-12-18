package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

func (p *Plugin) initializeRewardAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/rewards", p.extractUserMiddleWare(p.listRewards, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/rewards", p.extractUserMiddleWare(p.createReward, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/rewards/{id}", p.extractUserMiddleWare(p.updateReward, ResponseTypeJSON)).Methods(http.MethodPatch)
	apiRouter.HandleFunc("/rewards/{id}/image", p.extractUserMiddleWare(p.putRewardImage, ResponseTypeJSON)).Methods(http.MethodPut)
	apiRouter.HandleFunc("/rewards/{id}/image", p.extractUserMiddleWare(p.deleteRewardImage, ResponseTypeJSON)).Methods(http.MethodDelete)
	apiRouter.HandleFunc("/rewards/{id}/image", p.extractUserMiddleWare(p.getRewardImage, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/redemptions", p.extractUserMiddleWare(p.requestRedemption, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/redemptions", p.extractUserMiddleWare(p.listRedemptions, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/redemptions/{id}/{action:approve|reject|fulfill}", p.extractUserMiddleWare(p.handleRedemption, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/redemptions/{id}/cancel", p.extractUserMiddleWare(p.cancelRedemption, ResponseTypeJSON)).Methods(http.MethodPost)
}

// rewardUploadSlack is room for the multipart boundaries and headers around a 1MB image.
const rewardUploadSlack = 64 * 1024

// rewardBody is a reward item in API responses (contracts/api.md, catalog).
type rewardBody struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Emoji       *string `json:"emoji"`
	ImageURL    *string `json:"image_url"`
	Price       int     `json:"price"`
	Stock       *int    `json:"stock"`
	LimitCount  *int    `json:"limit_count"`
	LimitPeriod *string `json:"limit_period"`
	FulfillNote string  `json:"fulfill_note"`
	Active      bool    `json:"active"`
	// MyPeriodCount is how many of the requester's requests count toward the limit this period.
	// Only the catalog list has it.
	MyPeriodCount *int `json:"my_period_count,omitempty"`
}

type rewardListBody struct {
	KRWValue *int          `json:"krw_value"`
	Items    []*rewardBody `json:"items"`
}

// rewardImagePath is the versioned address of an item's image, or nil when it has none.
func rewardImagePath(r *sqlstore.Reward) *string {
	if r.ImageUpdatedAt == nil {
		return nil
	}
	path := "/plugins/" + manifest.Id + "/api/v1/rewards/" + r.ID + "/image?team_id=" + r.TeamID +
		"&v=" + strconv.FormatInt(*r.ImageUpdatedAt, 10)
	return &path
}

func newRewardBody(r *sqlstore.Reward) *rewardBody {
	return &rewardBody{
		ID: r.ID, Name: r.Name, Description: r.Description, Emoji: r.Emoji, ImageURL: rewardImagePath(r),
		Price: r.Price, Stock: r.Stock, LimitCount: r.LimitCount, LimitPeriod: r.LimitPeriod,
		FulfillNote: r.FulfillNote, Active: r.Active,
	}
}

// rewardTeam reads and checks team_id. It answers the request itself when it returns false.
func (p *Plugin) rewardTeam(w http.ResponseWriter, r *http.Request, userID string) (string, rewardAccess, bool) {
	teamID := r.URL.Query().Get("team_id")
	if !model.IsValidId(teamID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return "", rewardAccess{}, false
	}
	access, err := p.rewardAccessFor(userID, teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return "", rewardAccess{}, false
	}
	if !access.member {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return "", rewardAccess{}, false
	}
	return teamID, access, true
}

func (p *Plugin) listRewards(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, access, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	includeInactive := r.URL.Query().Get("include_inactive") == "1"
	if includeInactive && !access.manage {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	ps, loc, ok := p.pointsSettings(teamID)
	if !ok {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrInternal, status: http.StatusInternalServerError})
		return
	}
	body := rewardListBody{KRWValue: ps.KRWValue, Items: []*rewardBody{}}
	// Members of a team with points off see no catalog; managers still keep it.
	if ps.Enabled || access.manage {
		rewards, err := p.store.ListRewards(teamID, includeInactive)
		if err != nil {
			p.writeRecognitionInternalError(w, userID, err)
			return
		}
		counts, err := p.store.MyRedemptionPeriodCounts(teamID, userID, rewardPeriodStarts(time.Now(), loc))
		if err != nil {
			p.writeRecognitionInternalError(w, userID, err)
			return
		}
		for _, reward := range rewards {
			item := newRewardBody(reward)
			count := counts[reward.ID]
			item.MyPeriodCount = &count
			body.Items = append(body.Items, item)
		}
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

func (p *Plugin) createReward(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, access, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	if !access.manage {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	fields, ok := decodeRewardFields(r)
	if !ok {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	in, active := rewardInput{}, true
	if !applyRewardFields(&in, &active, fields) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	in, rErr := validateRewardInput(in)
	if rErr != nil {
		p.writeRecognitionError(w, userID, *rErr)
		return
	}
	now := model.GetMillis()
	created, err := p.store.CreateReward(&sqlstore.Reward{
		TeamID: teamID, Name: in.Name, Description: in.Description, Emoji: in.Emoji, Price: in.Price,
		Stock: in.Stock, LimitCount: in.LimitCount, LimitPeriod: in.LimitPeriod, FulfillNote: in.FulfillNote,
		Active: active, CreatedAt: now, UpdatedAt: now,
	}, userID)
	if err != nil {
		p.writeRewardStoreError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusCreated, newRewardBody(created))
}

func (p *Plugin) updateReward(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, access, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	if !access.manage {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	fields, ok := decodeRewardFields(r)
	if !ok {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	current, err := p.store.GetReward(teamID, mux.Vars(r)["id"])
	if err != nil {
		p.writeRewardStoreError(w, userID, err)
		return
	}
	// The item as it would be after the change is checked as a whole.
	in := rewardInput{
		Name: current.Name, Description: current.Description, Emoji: current.Emoji, Price: current.Price,
		Stock: current.Stock, LimitCount: current.LimitCount, LimitPeriod: current.LimitPeriod, FulfillNote: current.FulfillNote,
	}
	active := current.Active
	if !applyRewardFields(&in, &active, fields) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	in, rErr := validateRewardInput(in)
	if rErr != nil {
		p.writeRecognitionError(w, userID, *rErr)
		return
	}
	updated, err := p.store.UpdateReward(teamID, current.ID, rewardPatchFor(fields, in, active), model.GetMillis(), userID)
	if err != nil {
		p.writeRewardStoreError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, newRewardBody(updated))
}

// decodeRewardFields reads a reward request body, keeping which fields were sent.
func decodeRewardFields(r *http.Request) (map[string]json.RawMessage, bool) {
	fields := map[string]json.RawMessage{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		return nil, false
	}
	return fields, true
}

// applyRewardFields copies the sent fields onto in and active. Name, description, note, price
// and active may not be null; emoji, stock and the limit may, which means none.
func applyRewardFields(in *rewardInput, active *bool, fields map[string]json.RawMessage) bool {
	set := func(key string, dst any) bool {
		raw, ok := fields[key]
		if !ok {
			return true
		}
		return json.Unmarshal(raw, dst) == nil
	}
	setRequired := func(key string, dst any) bool {
		if raw, ok := fields[key]; ok && string(raw) == "null" {
			return false
		}
		return set(key, dst)
	}
	return setRequired("name", &in.Name) &&
		setRequired("description", &in.Description) &&
		setRequired("fulfill_note", &in.FulfillNote) &&
		setRequired("price", &in.Price) &&
		setRequired("active", active) &&
		setNullable(fields, "emoji", &in.Emoji) &&
		setNullable(fields, "stock", &in.Stock) &&
		setNullable(fields, "limit_count", &in.LimitCount) &&
		setNullable(fields, "limit_period", &in.LimitPeriod)
}

// setNullable sets *dst from a sent field; null sets it to nil.
func setNullable[T any](fields map[string]json.RawMessage, key string, dst **T) bool {
	raw, ok := fields[key]
	if !ok {
		return true
	}
	var v *T
	if err := json.Unmarshal(raw, &v); err != nil {
		return false
	}
	*dst = v
	return true
}

// rewardPatchFor turns the sent fields into a patch with the checked values.
func rewardPatchFor(fields map[string]json.RawMessage, in rewardInput, active bool) sqlstore.RewardPatch {
	var patch sqlstore.RewardPatch
	sent := func(key string) bool {
		_, ok := fields[key]
		return ok
	}
	if sent("name") {
		patch.Name = &in.Name
	}
	if sent("description") {
		patch.Description = &in.Description
	}
	if sent("emoji") {
		emoji := ""
		if in.Emoji != nil {
			emoji = *in.Emoji
		}
		patch.Emoji = &emoji
	}
	if sent("price") {
		patch.Price = &in.Price
	}
	if sent("stock") {
		patch.Stock = &sqlstore.OptionalInt{Value: in.Stock}
	}
	if sent("limit_count") || sent("limit_period") {
		patch.Limit = &sqlstore.RewardLimit{Count: in.LimitCount, Period: in.LimitPeriod}
	}
	if sent("fulfill_note") {
		patch.FulfillNote = &in.FulfillNote
	}
	if sent("active") {
		patch.Active = &active
	}
	return patch
}

// writeRewardStoreError answers a failed reward change: an expected conflict, or an internal error.
func (p *Plugin) writeRewardStoreError(w http.ResponseWriter, userID string, err error) {
	switch {
	case errors.Is(err, sqlstore.ErrRewardNameTaken):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRewardNameTaken, status: http.StatusConflict, field: "name"})
	case errors.Is(err, sqlstore.ErrRewardNotFound):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRewardNotFound, status: http.StatusNotFound})
	default:
		p.writeRecognitionInternalError(w, userID, err)
	}
}

type rewardImageBody struct {
	ImageURL *string `json:"image_url"`
}

func (p *Plugin) putRewardImage(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, access, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	if !access.manage {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	data, rErr := readRewardUpload(w, r)
	if rErr != nil {
		p.writeRecognitionError(w, userID, *rErr)
		return
	}
	contentType, rErr := checkRewardImage(data)
	if rErr != nil {
		p.writeRecognitionError(w, userID, *rErr)
		return
	}
	id := mux.Vars(r)["id"]
	if err := p.store.PutRewardImage(teamID, id, contentType, data, model.GetMillis(), userID); err != nil {
		p.writeRewardStoreError(w, userID, err)
		return
	}
	reward, err := p.store.GetReward(teamID, id)
	if err != nil {
		p.writeRewardStoreError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, rewardImageBody{ImageURL: rewardImagePath(reward)})
}

// readRewardUpload reads the "image" file of a multipart body of at most about 1MB.
func readRewardUpload(w http.ResponseWriter, r *http.Request) ([]byte, *recognitionError) {
	tooLarge := &recognitionError{id: rrErrRewardImageTooLarge, status: http.StatusRequestEntityTooLarge, field: "image"}
	invalid := &recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest}
	r.Body = http.MaxBytesReader(w, r.Body, maxRewardImageBytes+rewardUploadSlack)
	file, _, err := r.FormFile("image")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, tooLarge
		}
		return nil, invalid
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, maxRewardImageBytes+1))
	if err != nil {
		return nil, invalid
	}
	return data, nil
}

func (p *Plugin) deleteRewardImage(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, access, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	if !access.manage {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	if err := p.store.DeleteRewardImage(teamID, mux.Vars(r)["id"], model.GetMillis(), userID); err != nil {
		p.writeRewardStoreError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, rewardImageBody{})
}

// getRewardImage sends the stored bytes with the stored type. The address carries the version,
// so the browser may keep it (research R10).
func (p *Plugin) getRewardImage(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, _, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	img, err := p.store.GetRewardImage(teamID, mux.Vars(r)["id"])
	if errors.Is(err, sqlstore.ErrRewardImageNotFound) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRewardNotFound, status: http.StatusNotFound})
		return
	}
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", img.ContentType)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'")
	h.Set("Cache-Control", "private, max-age=31536000, immutable")
	w.WriteHeader(http.StatusOK)
	// The bytes were checked as PNG or JPEG on upload, and nosniff and the CSP keep the browser
	// from reading them as anything else.
	_, _ = w.Write(img.Data) //nolint:gosec // checked image bytes, sent with nosniff and CSP
}
