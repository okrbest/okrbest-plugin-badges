package main

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRewardPeriodStart(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	at := func(s string, loc *time.Location) time.Time {
		v, parseErr := time.ParseInLocation("2006-01-02 15:04", s, loc)
		require.NoError(t, parseErr)
		return v
	}

	tests := []struct {
		name   string
		period string
		now    time.Time
		loc    *time.Location
		want   time.Time
	}{
		{"month", "month", at("2026-05-17 10:00", seoul), seoul, at("2026-05-01 00:00", seoul)},
		{"last minute of a quarter", "quarter", at("2026-03-31 23:59", seoul), seoul, at("2026-01-01 00:00", seoul)},
		{"first minute of a quarter", "quarter", at("2026-04-01 00:00", seoul), seoul, at("2026-04-01 00:00", seoul)},
		{"fourth quarter", "quarter", at("2026-12-17 09:00", seoul), seoul, at("2026-10-01 00:00", seoul)},
		{"year", "year", at("2026-12-17 09:00", seoul), seoul, at("2026-01-01 00:00", seoul)},
		// 2026-04-01 03:00 in Seoul is still March 31 in UTC.
		{"team time zone decides", "quarter", at("2026-04-01 03:00", seoul), time.UTC, at("2026-01-01 00:00", time.UTC)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := rewardPeriodStart(tc.period, tc.now, tc.loc)
			require.True(t, ok)
			require.Equal(t, tc.want.UnixMilli(), got)
		})
	}

	_, ok := rewardPeriodStart("week", time.Now(), seoul)
	require.False(t, ok)
}

func TestValidateRewardInput(t *testing.T) {
	ptr := func(v int) *int { return &v }
	str := func(v string) *string { return &v }
	valid := func() rewardInput {
		return rewardInput{Name: "  Coffee  ", Price: 50}
	}

	got, rErr := validateRewardInput(valid())
	require.Nil(t, rErr)
	require.Equal(t, "Coffee", got.Name, "the name is trimmed")
	require.Nil(t, got.Emoji)

	withEmoji := valid()
	withEmoji.Emoji = str("")
	got, rErr = validateRewardInput(withEmoji)
	require.Nil(t, rErr)
	require.Nil(t, got.Emoji, "an empty emoji is none")

	limited := valid()
	limited.LimitCount, limited.LimitPeriod = ptr(100), str("year")
	limited.Stock = ptr(0)
	_, rErr = validateRewardInput(limited)
	require.Nil(t, rErr)

	tests := []struct {
		name   string
		change func(*rewardInput)
		id     string
		field  string
	}{
		{"blank name", func(in *rewardInput) { in.Name = "   " }, "rr.rewards.name_length", "name"},
		{"long name", func(in *rewardInput) { in.Name = strings.Repeat("가", 65) }, "rr.rewards.name_length", "name"},
		{"long description", func(in *rewardInput) { in.Description = strings.Repeat("a", 501) }, "rr.rewards.description_length", "description"},
		{"bad emoji", func(in *rewardInput) { in.Emoji = str("not an emoji") }, "rr.rewards.emoji_format", "emoji"},
		{"zero price", func(in *rewardInput) { in.Price = 0 }, "rr.rewards.price_range", "price"},
		{"huge price", func(in *rewardInput) { in.Price = 1_000_001 }, "rr.rewards.price_range", "price"},
		{"negative stock", func(in *rewardInput) { in.Stock = ptr(-1) }, "rr.rewards.stock_range", "stock"},
		{"huge stock", func(in *rewardInput) { in.Stock = ptr(1_000_001) }, "rr.rewards.stock_range", "stock"},
		{"count without period", func(in *rewardInput) { in.LimitCount = ptr(1) }, "rr.rewards.limit_invalid", "limit_count"},
		{"period without count", func(in *rewardInput) { in.LimitPeriod = str("month") }, "rr.rewards.limit_invalid", "limit_count"},
		{"zero count", func(in *rewardInput) { in.LimitCount, in.LimitPeriod = ptr(0), str("month") }, "rr.rewards.limit_invalid", "limit_count"},
		{"count over 100", func(in *rewardInput) { in.LimitCount, in.LimitPeriod = ptr(101), str("month") }, "rr.rewards.limit_invalid", "limit_count"},
		{"unknown period", func(in *rewardInput) { in.LimitCount, in.LimitPeriod = ptr(1), str("week") }, "rr.rewards.limit_invalid", "limit_count"},
		{"long note", func(in *rewardInput) { in.FulfillNote = strings.Repeat("a", 1001) }, "rr.rewards.note_length", "fulfill_note"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := valid()
			tc.change(&in)
			_, rErr := validateRewardInput(in)
			require.NotNil(t, rErr)
			require.Equal(t, tc.id, rErr.id)
			require.Equal(t, tc.field, rErr.field)
		})
	}
}

func TestValidateRedemptionNote(t *testing.T) {
	require.Nil(t, validateRedemptionNote("", false))
	require.Nil(t, validateRedemptionNote(strings.Repeat("가", 500), false))
	require.Nil(t, validateRedemptionNote(" out of stock ", true))

	rErr := validateRedemptionNote("   ", true)
	require.NotNil(t, rErr)
	require.Equal(t, "rr.redemptions.reason_required", rErr.id)
	require.Equal(t, "reason", rErr.field)

	rErr = validateRedemptionNote(strings.Repeat("a", 501), false)
	require.NotNil(t, rErr)
	require.Equal(t, "rr.redemptions.note_length", rErr.id)

	rErr = validateRedemptionNote(strings.Repeat("a", 501), true)
	require.NotNil(t, rErr)
	require.Equal(t, "rr.redemptions.note_length", rErr.id)
}

func encodedImage(t *testing.T, format string, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	switch format {
	case "png":
		require.NoError(t, png.Encode(&buf, img))
	case "jpeg":
		require.NoError(t, jpeg.Encode(&buf, img, nil))
	case "gif":
		require.NoError(t, gif.Encode(&buf, img, nil))
	}
	return buf.Bytes()
}

// pngHeaderSized is a PNG signature and header claiming the size, with no pixel data.
func pngHeaderSized(w, h uint32) []byte {
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], w)
	binary.BigEndian.PutUint32(ihdr[4:], h)
	ihdr[8], ihdr[9] = 8, 2 // 8-bit RGB
	chunk := append([]byte("IHDR"), ihdr...)
	out := []byte("\x89PNG\r\n\x1a\n")
	out = binary.BigEndian.AppendUint32(out, 13)
	out = append(out, chunk...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(chunk))
}

func TestCheckRewardImage(t *testing.T) {
	contentType, rErr := checkRewardImage(encodedImage(t, "png", 8, 8))
	require.Nil(t, rErr)
	require.Equal(t, "image/png", contentType)

	contentType, rErr = checkRewardImage(encodedImage(t, "jpeg", 8, 8))
	require.Nil(t, rErr)
	require.Equal(t, "image/jpeg", contentType)

	_, rErr = checkRewardImage(pngHeaderSized(4096, 4096))
	require.Nil(t, rErr, "4096px is allowed")

	bigButSmall := append(encodedImage(t, "png", 8, 8), make([]byte, 1_048_576)...)
	tests := []struct {
		name   string
		data   []byte
		id     string
		status int
	}{
		{"over 1MB", bigButSmall, "rr.rewards.image_too_large", http.StatusRequestEntityTooLarge},
		{"empty", nil, "rr.rewards.image_type", http.StatusUnsupportedMediaType},
		{"text named .png", []byte("this is not a picture at all"), "rr.rewards.image_type", http.StatusUnsupportedMediaType},
		{"gif", encodedImage(t, "gif", 8, 8), "rr.rewards.image_type", http.StatusUnsupportedMediaType},
		{"png signature, broken body", []byte("\x89PNG\r\n\x1a\nbroken"), "rr.rewards.image_type", http.StatusUnsupportedMediaType},
		{"too wide", pngHeaderSized(4097, 10), "rr.rewards.image_type", http.StatusUnsupportedMediaType},
		{"too tall", pngHeaderSized(10, 4097), "rr.rewards.image_type", http.StatusUnsupportedMediaType},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, rErr := checkRewardImage(tc.data)
			require.NotNil(t, rErr)
			require.Equal(t, tc.id, rErr.id)
			require.Equal(t, tc.status, rErr.status)
		})
	}
}
