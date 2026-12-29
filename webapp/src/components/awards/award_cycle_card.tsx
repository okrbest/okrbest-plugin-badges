import type Client from 'client/api';
import React, {useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import type {Post} from '@mattermost/types/posts';

import {Notice} from 'components/utils/announcer';
import {useKeepFocus} from 'components/utils/keep_focus';

import type {AwardCycle} from 'types/recognition';

import {awardDay, awardScope} from './format';
import {NominateDialog} from './nominate_dialog';
import {VoteDialog} from './vote_dialog';

import {PostText} from '../recognition_card/recognition_card';

import '../celebration_card/celebration_card.scss';
import './awards.scss';

type Props = {
    post: Post;
    teamID: string;
    currentUserID: string;
    client: Pick<Client, 'getAwardCycle' | 'nominate' | 'withdrawNomination' | 'getAwardCandidates' | 'vote' | 'withdrawVote'>;
};

// AwardCycleCard draws the channel post that opens, reminds of or puts to a vote a cycle, with the
// viewer's own nomination or vote (specs/023-award-programs/contracts/ui.md §3,
// specs/024-award-voting/contracts/ui.md §3). It has the celebration card's frame.
export function AwardCycleCard({post, teamID, currentUserID, client}: Props) {
    const root = useRef<HTMLElement>(null);
    useKeepFocus(root);
    const intl = useIntl();
    const id = String(post.props?.rr_award_cycle_id ?? '');
    const [cycle, setCycle] = useState<AwardCycle | null>(null);
    const [reads, setReads] = useState(0);
    const [dialog, setDialog] = useState<'' | 'nominate' | 'vote'>('');
    const opener = useRef<HTMLElement | null>(null);

    // The dialog keeps the focus while it is there, so it goes back once the dialog is gone.
    useEffect(() => {
        if (!dialog) {
            opener.current?.focus();
            opener.current = null;
        }
    }, [dialog]);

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

    const scope = awardScope(intl, cycle.scope_unit);
    const kind = post.props?.rr_award_kind;
    const voteCard = kind === 'vote';
    const reminder = kind === 'reminder';
    const day = awardDay(intl, voteCard ? cycle.vote_ends_on ?? cycle.ends_on : cycle.ends_on);
    let headline = intl.formatMessage({id: 'rr.awards.card.started', defaultMessage: 'Nominations for {name} are open'}, {name: cycle.name});
    if (reminder) {
        headline = intl.formatMessage({id: 'rr.awards.card.ending', defaultMessage: 'Nominations for {name} end on {day}'}, {name: cycle.name, day});
    } else if (voteCard) {
        headline = intl.formatMessage({id: 'rr.awards.card.vote_started', defaultMessage: 'Voting for {name} is open'}, {name: cycle.name});
    }
    const open = cycle.status === (voteCard ? 'voting' : 'nominating');
    const can = voteCard ? Boolean(cycle.can_vote) : cycle.can_nominate;
    const mine = cycle.my_nomination;
    const myVote = cycle.my_vote;

    let state: React.ReactNode = null;
    if (voteCard) {
        if (!open) {
            state = intl.formatMessage({id: 'rr.awards.card.vote_closed', defaultMessage: 'Voting has ended'});
        } else if (!can) {
            state = cycle.scope_unit && intl.formatMessage({id: 'rr.awards.card.vote_not_open', defaultMessage: 'Only people in {scope} can vote'}, {scope});
        } else if (myVote) {
            state = intl.formatMessage({id: 'rr.awards.voted', defaultMessage: 'You voted for {name}'}, {name: myVote.display_name});
        }
    } else if (!open) {
        state = intl.formatMessage({id: 'rr.awards.card.closed', defaultMessage: 'Nominations have ended'});
    } else if (!can) {
        state = cycle.scope_unit && intl.formatMessage({id: 'rr.awards.card.not_open', defaultMessage: 'Only people in {scope} can nominate'}, {scope});
    } else if (mine) {
        state = intl.formatMessage({id: 'rr.awards.nominated', defaultMessage: 'You nominated {name}'}, {name: mine.nominee.display_name});
    }
    let action = mine ? intl.formatMessage({id: 'rr.awards.nominate.change', defaultMessage: 'Change nomination'}) : intl.formatMessage({id: 'rr.awards.nominate.submit', defaultMessage: 'Nominate'});
    if (voteCard) {
        action = myVote ? intl.formatMessage({id: 'rr.awards.vote.change', defaultMessage: 'Change vote'}) : intl.formatMessage({id: 'rr.awards.vote.open', defaultMessage: 'Vote'});
    }
    const closeDialog = () => setDialog('');
    const closeStale = (stale: boolean) => {
        closeDialog();
        if (stale) {
            setReads((n) => n + 1);
        }
    };

    return (
        <article
            ref={root}
            className='CelebrationCard'
            aria-label={headline}
        >
            <div className='CelebrationCard__headline'>
                <span
                    className='CelebrationCard__emoji'
                    aria-hidden='true'
                >{voteCard ? '🗳' : '🏆'}</span>
                <span>{headline}</span>
            </div>
            {voteCard && open && (
                <p className='CelebrationCard__sub'>
                    {intl.formatMessage({id: 'rr.awards.card.vote_until', defaultMessage: 'Until {day}'}, {day})}
                </p>
            )}
            {!reminder && !voteCard && open && (
                <p className='CelebrationCard__sub'>
                    {intl.formatMessage({id: 'rr.awards.card.until', defaultMessage: 'Nominate by {day}.'}, {day})}
                    {cycle.scope_unit && ` ${intl.formatMessage({id: 'rr.awards.card.scope', defaultMessage: 'Open to: {scope}'}, {scope})}`}
                    {cycle.selection === 'vote' && ` ${intl.formatMessage({id: 'rr.awards.card.vote_follows', defaultMessage: 'A vote follows the nominations.'})}`}
                </p>
            )}
            {!reminder && !voteCard && cycle.description && <p className='CelebrationCard__sub AwardCard__description'>{cycle.description}</p>}
            {(state || can) && (
                <div className='CelebrationCard__footer'>
                    {can && (
                        <button
                            type='button'
                            className='CelebrationCard__cheer'
                            onClick={() => {
                                opener.current = document.activeElement as HTMLElement | null;
                                setDialog(voteCard ? 'vote' : 'nominate');
                            }}
                        >
                            {action}
                        </button>
                    )}
                    <Notice
                        text={typeof state === 'string' ? state : ''}
                        className='CelebrationCard__count'
                        as='span'
                    />
                </div>
            )}
            {dialog === 'nominate' && (
                <NominateDialog
                    client={client}
                    teamID={teamID}
                    currentUserID={currentUserID}
                    cycle={cycle}
                    onClose={closeStale}
                    onDone={(next) => {
                        setCycle(next);
                        closeDialog();
                    }}
                />
            )}
            {dialog === 'vote' && (
                <VoteDialog
                    client={client}
                    cycle={cycle}
                    onClose={closeStale}
                    onDone={(next) => {
                        setCycle(next);
                        closeDialog();
                    }}
                />
            )}
        </article>
    );
}
