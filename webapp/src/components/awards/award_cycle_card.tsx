import type Client from 'client/api';
import React, {useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import type {Post} from '@mattermost/types/posts';

import type {AwardCycle} from 'types/recognition';

import {awardDay, awardScope} from './format';
import {NominateDialog} from './nominate_dialog';

import {PostText} from '../recognition_card/recognition_card';

import '../celebration_card/celebration_card.scss';
import './awards.scss';

type Props = {
    post: Post;
    teamID: string;
    currentUserID: string;
    client: Pick<Client, 'getAwardCycle' | 'nominate' | 'withdrawNomination'>;
};

// AwardCycleCard draws the channel post that opens or reminds of a cycle, with the viewer's own
// nomination (specs/023-award-programs/contracts/ui.md §3). It has the celebration card's frame.
export function AwardCycleCard({post, teamID, currentUserID, client}: Props) {
    const intl = useIntl();
    const id = String(post.props?.rr_award_cycle_id ?? '');
    const [cycle, setCycle] = useState<AwardCycle | null>(null);
    const [reads, setReads] = useState(0);
    const [nominating, setNominating] = useState(false);
    const opener = useRef<HTMLElement | null>(null);

    // The dialog keeps the focus while it is there, so it goes back once the dialog is gone.
    useEffect(() => {
        if (!nominating) {
            opener.current?.focus();
            opener.current = null;
        }
    }, [nominating]);

    useEffect(() => {
        let live = true;
        client.getAwardCycle(id).then(
            (next) => live && setCycle(next),
            () => live && setCycle(null),
        );
        return () => {
            live = false;
        };
    }, [client, id, reads]);

    if (!cycle) {
        return <PostText message={post.message}/>;
    }

    const day = awardDay(intl, cycle.ends_on);
    const scope = awardScope(intl, cycle.scope_unit);
    const reminder = post.props?.rr_award_kind === 'reminder';
    const headline = reminder ?
        intl.formatMessage({id: 'rr.awards.card.ending', defaultMessage: 'Nominations for {name} end on {day}'}, {name: cycle.name, day}) :
        intl.formatMessage({id: 'rr.awards.card.started', defaultMessage: 'Nominations for {name} are open'}, {name: cycle.name});
    const open = cycle.status === 'nominating';
    const mine = cycle.my_nomination;

    let state: React.ReactNode = null;
    if (!open) {
        state = intl.formatMessage({id: 'rr.awards.card.closed', defaultMessage: 'Nominations have ended'});
    } else if (!cycle.can_nominate) {
        state = cycle.scope_unit && intl.formatMessage({id: 'rr.awards.card.not_open', defaultMessage: 'Only people in {scope} can nominate'}, {scope});
    } else if (mine) {
        state = intl.formatMessage({id: 'rr.awards.nominated', defaultMessage: 'You nominated {name}'}, {name: mine.nominee.display_name});
    }
    const closeDialog = () => setNominating(false);

    return (
        <article
            className='CelebrationCard'
            aria-label={headline}
        >
            <div className='CelebrationCard__headline'>
                <span
                    className='CelebrationCard__emoji'
                    aria-hidden='true'
                >{'🏆'}</span>
                <span>{headline}</span>
            </div>
            {!reminder && open && (
                <p className='CelebrationCard__sub'>
                    {intl.formatMessage({id: 'rr.awards.card.until', defaultMessage: 'Nominate by {day}.'}, {day})}
                    {cycle.scope_unit && ` ${intl.formatMessage({id: 'rr.awards.card.scope', defaultMessage: 'Open to: {scope}'}, {scope})}`}
                </p>
            )}
            {!reminder && cycle.description && <p className='CelebrationCard__sub AwardCard__description'>{cycle.description}</p>}
            {(state || cycle.can_nominate) && (
                <div className='CelebrationCard__footer'>
                    {cycle.can_nominate && (
                        <button
                            type='button'
                            className='CelebrationCard__cheer'
                            onClick={() => {
                                opener.current = document.activeElement as HTMLElement | null;
                                setNominating(true);
                            }}
                        >
                            {mine ? intl.formatMessage({id: 'rr.awards.nominate.change', defaultMessage: 'Change nomination'}) : intl.formatMessage({id: 'rr.awards.nominate.submit', defaultMessage: 'Nominate'})}
                        </button>
                    )}
                    {state && (
                        <span
                            className='CelebrationCard__count'
                            role='status'
                        >{state}</span>
                    )}
                </div>
            )}
            {nominating && (
                <NominateDialog
                    client={client}
                    teamID={teamID}
                    currentUserID={currentUserID}
                    cycle={cycle}
                    onClose={(stale) => {
                        closeDialog();
                        if (stale) {
                            setReads((n) => n + 1);
                        }
                    }}
                    onDone={(next) => {
                        setCycle(next);
                        closeDialog();
                    }}
                />
            )}
        </article>
    );
}
