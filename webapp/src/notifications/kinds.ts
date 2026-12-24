// Kinds of scheduled notifications a person can turn on or off in the host's settings.
// Each kind's ID must match the server list in server/notification_kinds.go
// (specs/013-notification-foundation/contracts/notification.md "알림 종류 더하기").

export type MessageDescriptor = {id: string; defaultMessage: string};

export type NotificationKind = {
    id: string;
    title: MessageDescriptor;
    helpText: MessageDescriptor;
};

// Only personal notifications are listed. Channel posts such as the weekly thanks time are not.
export const NOTIFICATION_KINDS: NotificationKind[] = [
    {
        id: 'weekly_summary',
        title: {id: 'rr.notify.weekly_summary.title', defaultMessage: 'Weekly summary'},
        helpText: {id: 'rr.notify.weekly_summary.help', defaultMessage: "Get last week's recognition as a DM on Monday morning."},
    },
    {
        id: 'leader_nudge',
        title: {id: 'rr.notify.leader_nudge.title', defaultMessage: 'Leader nudge'},
        helpText: {id: 'rr.notify.leader_nudge.help', defaultMessage: 'Sent to leaders only. Every other Monday, it lists teammates who have not been recognized.'},
    },
];

// SettingChoice is an on/off section stored under its own preference name, with its own default.
export type SettingChoice = {
    name: string;
    title: MessageDescriptor;
    helpText: MessageDescriptor;
    default: 'on' | 'off';
};

// Each person's celebration cards (specs/016-celebrations/data-model.md "본인 축하 설정"). The
// names must match the server's preference reads; a birthday card needs the person to turn it on.
export const CELEBRATION_CHOICES: SettingChoice[] = [
    {
        name: 'celebrate_birthday',
        title: {id: 'rr.notify.celebrate.birthday.title', defaultMessage: 'My birthday card'},
        helpText: {id: 'rr.notify.celebrate.birthday.help', defaultMessage: 'Celebrate my birthday in the recognition channel. HR enters the date.'},
        default: 'off',
    },
    {
        name: 'celebrate_anniversary',
        title: {id: 'rr.notify.celebrate.anniversary.title', defaultMessage: 'My work anniversary card'},
        helpText: {id: 'rr.notify.celebrate.anniversary.help', defaultMessage: 'Celebrate my work anniversary in the recognition channel, with my years here.'},
        default: 'on',
    },
];
