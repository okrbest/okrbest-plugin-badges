// Kinds of scheduled notifications a person can turn on or off in the host's settings.
// Each kind's ID must match the server list in server/notification_kinds.go
// (specs/013-notification-foundation/contracts/notification.md "알림 종류 더하기").

export type MessageDescriptor = {id: string; defaultMessage: string};

export type NotificationKind = {
    id: string;
    title: MessageDescriptor;
    helpText: MessageDescriptor;
};

// 013 ships no kinds; 014 adds the first.
export const NOTIFICATION_KINDS: NotificationKind[] = [];
