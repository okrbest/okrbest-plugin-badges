import type {IntlShape} from 'react-intl';

import type {AuditChange, AuditLine} from 'types/recognition';

// Sentences of the audit log (specs/019-audit-adjustment/contracts/ui.md §1). Each action has a
// sentence key rr.audit.action.<action>, filled from detail (data-model.md) and the subject's
// name. A changed value reads "old → new". The log says what happened in words, not colors.

type NameOf = (userID: string) => string;

const SEP = ' · ';

const str = (v: unknown) => (typeof v === 'string' ? v : '');
const num = (v: unknown) => (typeof v === 'number' ? v : 0);

function personName(id: string | null, intl: IntlShape, nameOf: NameOf): string {
    return (id && nameOf(id)) || intl.formatMessage({id: 'rr.points.unknown_person', defaultMessage: 'Unknown user'});
}

// auditActorName is who made the change: a person, or "System" when no one in particular did.
export function auditActorName(line: AuditLine, intl: IntlShape, nameOf: NameOf): string {
    if (!line.actor_id) {
        return intl.formatMessage({id: 'rr.audit.system', defaultMessage: 'System'});
    }
    return personName(line.actor_id, intl, nameOf);
}

function formatters(intl: IntlShape) {
    const none = () => intl.formatMessage({id: 'rr.audit.value.none', defaultMessage: 'None'});
    const points = (v: unknown) => intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(num(v))});
    const won = (v: unknown) => (typeof v === 'number' ? intl.formatMessage({id: 'rr.audit.value.won', defaultMessage: '₩{won}'}, {won: intl.formatNumber(v)}) : none());
    const onOff = (v: unknown) => intl.formatMessage(v ? {id: 'rr.audit.value.on', defaultMessage: 'On'} : {id: 'rr.audit.value.off', defaultMessage: 'Off'});
    const stock = (v: unknown) => (typeof v === 'number' ? intl.formatMessage({id: 'rr.audit.value.stock', defaultMessage: '{count} left'}, {count: intl.formatNumber(v)}) : intl.formatMessage({id: 'rr.audit.value.unlimited', defaultMessage: 'Unlimited'}));
    const limit = (v: unknown) => {
        const l = v as {count?: number; period?: string} | null;
        if (!l || typeof l.count !== 'number' || !l.period) {
            return none();
        }
        return intl.formatMessage({id: `rr.rewards.limit_${l.period}`, defaultMessage: '{count} per {period}'}, {count: l.count, period: l.period});
    };
    const text = (v: unknown) => str(v) || none();
    const shown = (v: unknown) => intl.formatMessage(v ? {id: 'rr.audit.value.shown', defaultMessage: 'Shown'} : {id: 'rr.audit.value.hidden', defaultMessage: 'Hidden'});
    return {none, points, won, onOff, stock, limit, text, shown};
}

// Fields of the point settings and of a reward item, in the order a line lists them.
const SETTINGS_FIELDS = ['enabled', 'monthly_allowance', 'per_recipient_max', 'won_per_point', 'show_on_card'] as const;
const REWARD_FIELDS = ['name', 'description', 'emoji', 'price', 'stock', 'limit', 'fulfill_note', 'active'] as const;

function changeList(
    changes: unknown,
    fields: readonly string[],
    prefix: string,
    format: (field: string, v: unknown) => string,
    intl: IntlShape,
): string {
    const c = (changes ?? {}) as Record<string, AuditChange>;
    return fields.filter((f) => f in c).map((f) => intl.formatMessage(
        {id: 'rr.audit.change', defaultMessage: '{field} {from} → {to}'},
        {field: intl.formatMessage({id: `${prefix}.${f}`}), from: format(f, c[f].from), to: format(f, c[f].to)},
    )).join(', ');
}

// auditLineText is the one-line description of an audit line.
export function auditLineText(line: AuditLine, intl: IntlShape, nameOf: NameOf): string {
    const d = line.detail ?? {};
    const f = formatters(intl);
    const subject = personName(line.subject_id, intl, nameOf);
    const say = (values: Record<string, string>, action: string = line.action) => intl.formatMessage({id: `rr.audit.action.${action}`}, {subject, ...values});
    const withNote = (main: string) => {
        const parts = [main];
        if (typeof d.won_per_point === 'number') {
            // What a point was worth when a reward was delivered (specs/020-krw-settlement).
            parts.push(intl.formatMessage({id: 'rr.audit.won_per_point', defaultMessage: '{won} per point'}, {won: f.won(d.won_per_point)}));
        }
        if (str(d.note)) {
            parts.push(intl.formatMessage({id: 'rr.audit.note', defaultMessage: 'Note: {note}'}, {note: str(d.note)}));
        }
        if (str(d.reason)) {
            parts.push(intl.formatMessage({id: 'rr.points_admin.reason', defaultMessage: 'Reason: {reason}'}, {reason: str(d.reason)}));
        }
        return parts.join(SEP);
    };

    switch (line.action) {
    case 'points_adjusted': {
        const delta = num(d.delta);
        const sign = delta < 0 ? '\u2212' : '+';
        return withNote(say({delta: sign + f.points(Math.abs(delta))}));
    }
    case 'points_settings_changed':
        return changeList(d.changes, SETTINGS_FIELDS, 'rr.audit.settings_field', (field, v) => {
            switch (field) {
            case 'enabled':
            case 'show_on_card':
                return f.onOff(v);
            case 'won_per_point':
                return f.won(v);
            default:
                return f.points(v);
            }
        }, intl);
    case 'reward_created': {
        const parts = [say({}), str(d.name), f.points(d.price), intl.formatMessage({id: 'rr.audit.stock', defaultMessage: 'Stock {stock}'}, {stock: f.stock(d.stock)})];
        if (d.limit) {
            parts.push(f.limit(d.limit));
        }
        return parts.join(SEP);
    }
    case 'reward_updated':
        return [say({}), str(d.name), changeList(d.changes, REWARD_FIELDS, 'rr.audit.reward_field', (field, v) => {
            switch (field) {
            case 'price':
                return f.points(v);
            case 'stock':
                return f.stock(v);
            case 'limit':
                return f.limit(v);
            case 'active':
                return f.shown(v);
            default:
                return f.text(v);
            }
        }, intl)].join(SEP);
    case 'reward_hidden':
    case 'reward_shown':
    case 'reward_image_set':
    case 'reward_image_removed':
        return [say({}), str(d.name)].join(SEP);
    case 'redemption_requested':
    case 'redemption_approved':
    case 'redemption_rejected':
    case 'redemption_fulfilled':
    case 'redemption_cancelled':
        return withNote(say({reward: str(d.reward_name), price: f.points(d.price)}));
    case 'mutual_reviewed':
        // The line is about two people: the subject and the entity (specs/021-abuse-review).
        return withNote(say({other: personName(line.entity_id, intl, nameOf), count: intl.formatNumber(num(d.count_ab) + num(d.count_ba))}));
    case 'departed_settled':
        // Paid or closed without paying, each with its own sentence (specs/022-departed-points).
        return withNote(say({points: f.points(d.points)}, d.outcome === 'paid' ? 'departed_settled_paid' : 'departed_settled_none'));
    case 'award_bonus_paid':
        // Who decided is the line's actor (specs/024-award-voting).
        return say({points: f.points(d.points), program: str(d.program)});
    default:
        // reward_manager_* and settlement_manager_*, recognition_hidden
        return say({});
    }
}
