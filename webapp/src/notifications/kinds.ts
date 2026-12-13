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
