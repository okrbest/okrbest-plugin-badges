package main

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

var parseValues = []*sqlstore.CompanyValue{
	{ID: "v-own", Name: "주도성"},
	{ID: "v-cust", Name: "고객"},
	{ID: "v-custfocus", Name: "고객 중심"},
	{ID: "v-speed", Name: "Speed"},
}

func TestParseOneLine(t *testing.T) {
	cases := map[string]struct {
		in   string
		want oneLine
	}{
		"empty": {"   ", oneLine{}},
		"recipients and message": {
			"@minji @junho 배포 장애를 막아 줘서 고마워요",
			oneLine{usernames: []string{"minji", "junho"}, message: "배포 장애를 막아 줘서 고마워요"},
		},
		"recipients only": {"@minji  @junho ", oneLine{usernames: []string{"minji", "junho"}}},
		"values with spaces, longest match": {
			"@minji #고객 중심 #주도성 고마워요 정말로",
			oneLine{usernames: []string{"minji"}, valueIDs: []string{"v-custfocus", "v-own"}, message: "고마워요 정말로"},
		},
		"shorter value when the longer does not fit": {
			"@minji #고객 중요한 일을 해 줘서",
			oneLine{usernames: []string{"minji"}, valueIDs: []string{"v-cust"}, message: "중요한 일을 해 줘서"},
		},
		"value case and repeats": {
			"@a #speed #SPEED 빨라요 정말 빨라요",
			oneLine{usernames: []string{"a"}, valueIDs: []string{"v-speed"}, message: "빨라요 정말 빨라요"},
		},
		"unknown value": {
			"@a #없는가치 메시지예요 메시지",
			oneLine{usernames: []string{"a"}, unknownValues: []string{"없는가치"}, message: "메시지예요 메시지"},
		},
		"value glued to text is unknown": {
			"@a #주도성이 좋아요 정말로요",
			oneLine{usernames: []string{"a"}, unknownValues: []string{"주도성이"}, message: "좋아요 정말로요"},
		},
		"hash inside the message": {
			"@a 이번 #주도성 사례가 좋았어요",
			oneLine{usernames: []string{"a"}, message: "이번 #주도성 사례가 좋았어요"},
		},
		"values without recipients": {
			"#주도성 고마워요 여러분",
			oneLine{valueIDs: []string{"v-own"}, message: "고마워요 여러분"},
		},
		"source post": {
			"--post abc123",
			oneLine{sourcePostID: "abc123"},
		},
		"source post with recipient": {
			"--post abc123 @minji",
			oneLine{sourcePostID: "abc123", usernames: []string{"minji"}},
		},
		"multi-line message": {
			"@a 첫 줄이에요\n둘째 줄이에요",
			oneLine{usernames: []string{"a"}, message: "첫 줄이에요\n둘째 줄이에요"},
		},
		"bare at sign": {
			"@ 고마워요 고마워요",
			oneLine{message: "@ 고마워요 고마워요"},
		},
		"points before values": {
			"@minji @junho +10 #주도성 고마워요 정말로",
			oneLine{usernames: []string{"minji", "junho"}, points: intPtr(10), valueIDs: []string{"v-own"}, message: "고마워요 정말로"},
		},
		"points after values": {
			"@minji #주도성 +10 고마워요 정말로",
			oneLine{usernames: []string{"minji"}, valueIDs: []string{"v-own"}, points: intPtr(10), message: "고마워요 정말로"},
		},
		"points without values": {
			"@minji +5 고마워요 정말로",
			oneLine{usernames: []string{"minji"}, points: intPtr(5), message: "고마워요 정말로"},
		},
		"zero points": {
			"@minji +0 고마워요 정말로",
			oneLine{usernames: []string{"minji"}, points: intPtr(0), message: "고마워요 정말로"},
		},
		"points twice": {
			"@minji +10 #주도성 +20 고마워요 정말로",
			oneLine{usernames: []string{"minji"}, points: intPtr(10), valueIDs: []string{"v-own"}, pointsTwice: true, message: "고마워요 정말로"},
		},
		"points twice in a row": {
			"@minji +10 +20 고마워요 정말로",
			oneLine{usernames: []string{"minji"}, points: intPtr(10), pointsTwice: true, message: "고마워요 정말로"},
		},
		"points twice after values": {
			"@minji #주도성 +10 +20 고마워요 정말로",
			oneLine{usernames: []string{"minji"}, valueIDs: []string{"v-own"}, points: intPtr(10), pointsTwice: true, message: "고마워요 정말로"},
		},
		"plus without a number starts the message": {
			"@minji +abc 고마워요 정말로",
			oneLine{usernames: []string{"minji"}, message: "+abc 고마워요 정말로"},
		},
		"bare plus starts the message": {
			"@minji + 고마워요 정말로",
			oneLine{usernames: []string{"minji"}, message: "+ 고마워요 정말로"},
		},
		"plus glued to text starts the message": {
			"@minji +10점 고마워요 정말로",
			oneLine{usernames: []string{"minji"}, message: "+10점 고마워요 정말로"},
		},
		"points inside the message": {
			"@minji 고마워요 +10 정말로",
			oneLine{usernames: []string{"minji"}, message: "고마워요 +10 정말로"},
		},
		"points too large to count": {
			"@minji +99999999999999999999999 고마워요",
			oneLine{usernames: []string{"minji"}, points: intPtr(math.MaxInt), message: "고마워요"},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, c.want, parseOneLine(c.in, parseValues))
		})
	}
}

func intPtr(n int) *int { return &n }
