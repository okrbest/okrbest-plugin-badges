package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

func testTranslatorsKoEn(t *testing.T) (ko, en i18n.Func) {
	t.Helper()
	tr, err := i18n.New()
	require.NoError(t, err)
	return tr.For("ko"), tr.For("en")
}

var testValues = []*sqlstore.CompanyValue{
	{Name: "주도성", Emoji: "fire"},
	{Name: "협업"},
}

func TestPublicPostMessage(t *testing.T) {
	ko, en := testTranslatorsKoEn(t)

	got := publicPostMessage(ko, []string{"minji", "junho"}, "배포 장애를\n밤새 막아 줘서 고마워요", testValues, "https://chat/t/pl/src", 0)
	require.Equal(t, "@minji @junho 님을 칭찬했어요\n"+
		"> 배포 장애를\n> 밤새 막아 줘서 고마워요\n"+
		":fire: 주도성 · 협업\n"+
		"↪ 원본 메시지: https://chat/t/pl/src", got)

	got = publicPostMessage(en, []string{"minji"}, "Thanks for the late night", nil, "", 0)
	require.Equal(t, "Recognized @minji\n> Thanks for the late night", got, "value and source lines only when there are any")
}

func TestPublicRecipientDM(t *testing.T) {
	ko, en := testTranslatorsKoEn(t)

	got := publicRecipientDM(ko, "지훈", "https://chat/t/pl/p1", "고마워요 정말로요", false, 0)
	require.Equal(t, "지훈 님이 칭찬했어요: https://chat/t/pl/p1\n> 고마워요 정말로요", got)

	got = publicRecipientDM(en, "Jihoon", "https://chat/t/pl/p1", "Thanks a lot, really", true, 0)
	require.Equal(t, "Jihoon recognized you: https://chat/t/pl/p1\n> Thanks a lot, really\n"+
		"Join that channel to see the post.", got)
}

func TestSendConfirmation(t *testing.T) {
	ko, en := testTranslatorsKoEn(t)
	require.Equal(t, "칭찬을 보냈어요: https://chat/t/pl/p1", publicConfirmation(ko, "https://chat/t/pl/p1", false))
	require.Equal(t, "Recognition sent: https://chat/t/pl/p1 Some notifications couldn't be sent.",
		publicConfirmation(en, "https://chat/t/pl/p1", true))
}

func TestPermalinkAndDisplayName(t *testing.T) {
	env := newSendEnv(t)
	env.api.On("GetTeam", rrTeam).Return(&model.Team{Id: rrTeam, Name: "dev"}, nil).Maybe()
	siteURL := "https://chat.example.com/"
	display := model.ShowNicknameFullName
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "GetConfig")
	env.api.On("GetConfig").Return(&model.Config{
		ServiceSettings:      model.ServiceSettings{SiteURL: &siteURL},
		TeamSettings:         model.TeamSettings{TeammateNameDisplay: &display},
		LocalizationSettings: model.LocalizationSettings{DefaultServerLocale: model.NewPointer("ko")},
	}).Maybe()

	require.Equal(t, "https://chat.example.com/dev/pl/post1", env.p.permalink(rrTeam, "post1"))
	require.Equal(t, "Junho", env.p.displayName(&model.User{Username: "junho", FirstName: "Junho"}))
	require.Equal(t, "Jun", env.p.displayName(&model.User{Username: "junho", FirstName: "Junho", Nickname: "Jun"}))
	require.Equal(t, "junho", env.p.displayName(&model.User{Username: "junho"}))
}

func TestPrivateRecipientDM(t *testing.T) {
	ko, en := testTranslatorsKoEn(t)

	got := privateRecipientDM(ko, "지훈", "배포 장애를 밤새 막아 줘서 고마워요", testValues, "https://chat/t/pl/src", 0)
	require.Equal(t, "지훈 님이 감사 메시지를 보냈어요(채널에는 올라가지 않아요)\n"+
		"> 배포 장애를 밤새 막아 줘서 고마워요\n"+
		":fire: 주도성 · 협업\n"+
		"↪ 원본 메시지: https://chat/t/pl/src", got)

	got = privateRecipientDM(en, "Jihoon", "Thanks for the late night", nil, "", 0)
	require.Equal(t, "Jihoon sent you a thank-you message (it isn't posted in any channel)\n> Thanks for the late night", got)
}

func TestPrivateConfirmation(t *testing.T) {
	ko, en := testTranslatorsKoEn(t)
	require.Equal(t, "2명에게 감사 메시지를 보냈어요.", privateConfirmation(ko, 2, false))
	require.Equal(t, "Thank-you message sent to 1 recipient(s). Some notifications couldn't be sent.", privateConfirmation(en, 1, true))
}

func TestMessagesWithPoints(t *testing.T) {
	ko, en := testTranslatorsKoEn(t)

	require.Equal(t, "@minji @junho 님을 칭찬했어요\n"+
		"> 고마워요 정말로요\n"+
		":fire: 주도성 · 협업\n"+
		"한 사람에게 10P\n"+
		"↪ 원본 메시지: https://chat/t/pl/src",
		publicPostMessage(ko, []string{"minji", "junho"}, "고마워요 정말로요", testValues, "https://chat/t/pl/src", 10))
	require.Equal(t, "Recognized @minji\n> Thanks a lot\n10P each", publicPostMessage(en, []string{"minji"}, "Thanks a lot", nil, "", 10))

	require.Equal(t, "지훈 님이 칭찬했어요: https://chat/t/pl/p1\n> 고마워요 정말로요\n포인트 10P를 받았어요.\n"+
		"그 채널에 들어가야 게시물을 볼 수 있어요.",
		publicRecipientDM(ko, "지훈", "https://chat/t/pl/p1", "고마워요 정말로요", true, 10))

	require.Equal(t, "Jihoon sent you a thank-you message (it isn't posted in any channel)\n> Thanks a lot\n"+
		"You received 10P.\n:fire: 주도성 · 협업",
		privateRecipientDM(en, "Jihoon", "Thanks a lot", testValues, "", 10))

	require.Equal(t, "You sent Minji a thank-you message (it isn't posted in any channel)\n> Thanks a lot\n:fire: 주도성 · 협업\n10P each",
		privateSenderCopy(en, []string{"Minji"}, "Thanks a lot", testValues, "", 10))
}
