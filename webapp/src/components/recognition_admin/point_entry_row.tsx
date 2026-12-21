import React from 'react';
import {useIntl} from 'react-intl';

import type {AdminPointEntry} from 'types/recognition';

import CardLink from './card_link';

// A ledger line as a team admin sees it, used for a member and for someone who left
// (specs/019-audit-adjustment/contracts/ui.md §1, specs/022-departed-points/contracts/ui.md).

// showsName says whether an entry's line names its actor: an admin's change, or a recognition
// or its cancel when it is not a thank-you message (019 FR-004).
const showsName = (e: AdminPointEntry) => e.kind === 'adjustment' || e.kind === 'departed_settlement' ||
    ((e.kind === 'recognition' || e.kind === 'recognition_cancel') && !e.private);

// entryNames lists, sorted, the people the entries' lines name.
export const entryNames = (entries: AdminPointEntry[]): string[] => Array.from(
    new Set(entries.filter(showsName).map((e) => e.actor_id).filter((id): id is string => Boolean(id))),
).sort();

type Props = {
    entry: AdminPointEntry;

    // nameFor names a person, also one no one knows.
    nameFor: (userID: string | null) => string;
};

const PointEntryRow = ({entry: e, nameFor}: Props) => {
    const intl = useIntl();

    const text = (): string => {
        switch (e.kind) {
        case 'redemption':
            return intl.formatMessage({id: 'rr.points.entry_redemption', defaultMessage: 'Reward: {name}'}, {name: e.reward_name ?? ''});
        case 'redemption_refund':
            return intl.formatMessage({id: 'rr.points.entry_refund', defaultMessage: 'Refund: {name}'}, {name: e.reward_name ?? ''});
        case 'adjustment':
            return intl.formatMessage({id: 'rr.points_admin.entry_adjustment', defaultMessage: 'Admin adjustment · {name}'}, {name: nameFor(e.actor_id)});
        case 'departed_settlement':
            return intl.formatMessage({id: 'rr.points_admin.entry_departed', defaultMessage: 'Departed member settlement · {name}'}, {name: nameFor(e.actor_id)});
        case 'award_bonus':
            return intl.formatMessage({id: 'rr.points.entry_award_bonus', defaultMessage: 'Award bonus · {name}'}, {name: e.award_name ?? ''});
        case 'recognition_cancel':
            if (e.private) {
                return intl.formatMessage({id: 'rr.points_admin.entry_thanks_cancel', defaultMessage: 'Thank-you message canceled'});
            }
            return intl.formatMessage({id: 'rr.points_admin.entry_cancel', defaultMessage: 'Recognition canceled · {name}'}, {name: nameFor(e.actor_id)});
        default:
            if (e.private) {
                return intl.formatMessage({id: 'rr.points_admin.entry_thanks', defaultMessage: 'Thank-you message'});
            }
            return intl.formatMessage({id: 'rr.points_admin.entry_recognition', defaultMessage: 'Recognition · {name}'}, {name: nameFor(e.actor_id)});
        }
    };

    const sign = e.delta < 0 ? '\u2212' : '+';
    return (
        <li className='PointsAdminTab__entry'>
            <time
                className='PointsAdminTab__time'
                dateTime={new Date(e.created_at).toISOString()}
            >
                {intl.formatDate(e.created_at, {month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit'})}
            </time>
            <span className='PointsAdminTab__what'>
                <span>{text()}</span>
                {e.permalink && (
                    <CardLink link={e.permalink}/>
                )}
                {e.kind === 'adjustment' && e.reason && (
                    <span className='PointsAdminTab__reason'>
                        {intl.formatMessage({id: 'rr.points_admin.reason', defaultMessage: 'Reason: {reason}'}, {reason: e.reason})}
                    </span>
                )}
            </span>
            <span className='PointsAdminTab__delta'>
                {sign + intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(Math.abs(e.delta))})}
            </span>
        </li>
    );
};

export default PointEntryRow;
