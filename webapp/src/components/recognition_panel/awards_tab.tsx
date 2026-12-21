import type Client from 'client/api';
import React, {useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import type {AwardCycle, AwardList, AwardResult} from 'types/recognition';

import {sitePath} from './panel_item';

import {awardDay, awardScope} from '../awards/format';
import {NominateDialog} from '../awards/nominate_dialog';
import {SelectDialog} from '../awards/select_dialog';
import {VoteDialog} from '../awards/vote_dialog';

type DialogKind = 'nominate' | 'select' | 'vote';

type Props = {
    client: Pick<Client, 'nominate' | 'withdrawNomination' | 'getAwardNominations' | 'decideAward' | 'getAwardCandidates' | 'vote' | 'withdrawVote'>;
    teamID: string;
    currentUserID: string;

    // siteURL and navigate open an award card inside the app.
    siteURL: string;
    navigate: (path: string) => void;
    awards: AwardList;

    // reload reads the awards again after a change.
    reload: () => void;
};

const nameID = (cycle: AwardCycle) => `rr-award-${cycle.id}`;

// AwardsTab is the team's open awards, with what the viewer can do in each, and its past winners
// (specs/023-award-programs/contracts/ui.md §5, specs/024-award-voting/contracts/ui.md §6).
export function AwardsTab({client, teamID, currentUserID, siteURL, navigate, awards, reload}: Props) {
    const intl = useIntl();
    const [dialog, setDialog] = useState<{kind: DialogKind; cycle: AwardCycle} | null>(null);
    const [notice, setNotice] = useState('');
    const root = useRef<HTMLDivElement>(null);
    const told = useRef<HTMLParagraphElement>(null);
    const opener = useRef<HTMLElement | null>(null);

    // The dialog keeps the focus while it is there, so it moves once the dialog is gone.
    const focusNext = useRef<HTMLElement | null>(null);
    useEffect(() => {
        if (!dialog && focusNext.current) {
            focusNext.current.focus();
            focusNext.current = null;
        }
    }, [dialog]);

    const open = (kind: DialogKind, cycle: AwardCycle) => {
        opener.current = document.activeElement as HTMLElement | null;
        setNotice('');
        setDialog({kind, cycle});
    };

    // An out of date award may lose its button once the list is read again, so the focus goes to
    // the tab then.
    const close = (stale: boolean) => {
        focusNext.current = stale ? root.current : opener.current;
        setDialog(null);
        if (stale) {
            reload();
        }
    };
    const done = (message: string, focus: HTMLElement | null) => {
        focusNext.current = focus;
        setDialog(null);
        setNotice(message);
        reload();
    };

    const cycleRow = (cycle: AwardCycle) => {
        const nominating = cycle.status === 'nominating';
        const voting = cycle.status === 'voting';
        const described = nameID(cycle);
        let fact = intl.formatMessage({id: 'rr.awards.tab.selecting', defaultMessage: 'Nominations have ended. The committee is choosing the winners.'});
        if (nominating) {
            fact = intl.formatMessage({id: 'rr.awards.card.until', defaultMessage: 'Nominate by {day}.'}, {day: awardDay(intl, cycle.ends_on)});
        } else if (voting) {
            fact = intl.formatMessage({id: 'rr.awards.tab.voting', defaultMessage: 'Voting · until {day}'}, {day: awardDay(intl, cycle.vote_ends_on ?? cycle.ends_on)});
        }
        const bonus = awards.points_enabled === true ? cycle.bonus_points ?? 0 : 0;
        const button = (label: string, kind: DialogKind) => (
            <button
                type='button'
                className='RecognitionList__retry'
                aria-describedby={described}
                onClick={() => open(kind, cycle)}
            >{label}</button>
        );
        return (
            <li
                key={cycle.id}
                className='AwardsTab__cycle'
            >
                <h4
                    id={described}
                    className='AwardsTab__name'
                >{cycle.name}</h4>
                <p className='AwardsTab__fact'>{fact}</p>
                {typeof cycle.voters === 'number' && (
                    <p className='AwardsTab__fact'>
                        {intl.formatMessage({id: 'rr.awards.tab.voters', defaultMessage: 'Voted: {count}'}, {count: intl.formatNumber(cycle.voters)})}
                    </p>
                )}
                <p className='AwardsTab__fact'>
                    {intl.formatMessage({id: 'rr.awards.card.scope', defaultMessage: 'Open to: {scope}'}, {scope: awardScope(intl, cycle.scope_unit)})}
                </p>
                {bonus > 0 && (
                    <p className='AwardsTab__fact'>
                        {intl.formatMessage({id: 'rr.awards.tab.bonus', defaultMessage: 'Winner bonus: {points}P'}, {points: intl.formatNumber(bonus)})}
                    </p>
                )}
                {cycle.description && <p className='AwardsTab__description'>{cycle.description}</p>}
                {cycle.my_nomination && (
                    <p className='AwardsTab__mine'>
                        {intl.formatMessage({id: 'rr.awards.nominated', defaultMessage: 'You nominated {name}'}, {name: cycle.my_nomination.nominee.display_name})}
                    </p>
                )}
                {cycle.my_vote && (
                    <p className='AwardsTab__mine'>
                        {intl.formatMessage({id: 'rr.awards.voted', defaultMessage: 'You voted for {name}'}, {name: cycle.my_vote.display_name})}
                    </p>
                )}
                {(cycle.can_nominate || cycle.can_vote || cycle.is_committee) && (
                    <div className='AwardsTab__actions'>
                        {cycle.can_nominate && button(cycle.my_nomination ?
                            intl.formatMessage({id: 'rr.awards.nominate.change', defaultMessage: 'Change nomination'}) :
                            intl.formatMessage({id: 'rr.awards.nominate.submit', defaultMessage: 'Nominate'}), 'nominate')}
                        {cycle.can_vote && button(cycle.my_vote ?
                            intl.formatMessage({id: 'rr.awards.vote.change', defaultMessage: 'Change vote'}) :
                            intl.formatMessage({id: 'rr.awards.vote.open', defaultMessage: 'Vote'}), 'vote')}
                        {cycle.is_committee && button(nominating || voting ?
                            intl.formatMessage({id: 'rr.awards.tab.read', defaultMessage: 'View nominations'}) :
                            intl.formatMessage({id: 'rr.awards.tab.choose', defaultMessage: 'Choose winners'}), 'select')}
                    </div>
                )}
            </li>
        );
    };

    const winner = ({user, permalink}: AwardResult['winners'][number]) => (permalink ? (
        <a
            href={permalink}
            onClick={(e) => {
                if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) {
                    return;
                }
                e.preventDefault();
                navigate(sitePath(permalink, siteURL));
            }}
        >{user.display_name}</a>
    ) : user.display_name);

    const resultRow = (result: AwardResult) => {
        const at = new Date(result.decided_at);
        const thisYear = at.getFullYear() === new Date(Date.now()).getFullYear();
        return (
            <li
                key={result.id}
                className='AwardsTab__result'
            >
                <span className='AwardsTab__name'>{result.name}</span>
                <time
                    className='AwardsTab__when'
                    dateTime={at.toISOString()}
                >
                    {intl.formatDate(at, thisYear ? {month: 'long', day: 'numeric'} : {year: 'numeric', month: 'long', day: 'numeric'})}
                </time>
                <span className='AwardsTab__winners'>
                    {result.winners.length === 0 && intl.formatMessage({id: 'rr.awards.status_no_award', defaultMessage: 'ended without a winner'})}
                    {result.winners.map((w, i) => (
                        <React.Fragment key={w.user.id}>
                            {i > 0 && ', '}
                            {winner(w)}
                        </React.Fragment>
                    ))}
                </span>
            </li>
        );
    };

    return (
        <div
            ref={root}
            className='AwardsTab'
            tabIndex={-1}
        >
            <p
                ref={told}
                className='AwardsTab__notice'
                role='status'
                tabIndex={-1}
            >{notice}</p>
            {awards.cycles.length > 0 && (
                <section aria-labelledby='rr-awards-open'>
                    <h3
                        id='rr-awards-open'
                        className='AwardsTab__heading'
                    >
                        {intl.formatMessage({id: 'rr.awards.tab.open_heading', defaultMessage: 'Open awards'})}
                    </h3>
                    <ul className='AwardsTab__list'>{awards.cycles.map(cycleRow)}</ul>
                </section>
            )}
            {awards.results.length > 0 && (
                <section aria-labelledby='rr-awards-results'>
                    <h3
                        id='rr-awards-results'
                        className='AwardsTab__heading'
                    >
                        {intl.formatMessage({id: 'rr.awards.tab.results_heading', defaultMessage: 'Past awards'})}
                    </h3>
                    <ul className='AwardsTab__list'>{awards.results.map(resultRow)}</ul>
                </section>
            )}
            {dialog?.kind === 'nominate' && (
                <NominateDialog
                    client={client}
                    teamID={teamID}
                    currentUserID={currentUserID}
                    cycle={dialog.cycle}
                    onClose={close}
                    onDone={({name}, result) => done(result === 'saved' ?
                        intl.formatMessage({id: 'rr.awards.tab.saved', defaultMessage: 'Your nomination for {name} is saved.'}, {name}) :
                        intl.formatMessage({id: 'rr.awards.tab.withdrawn', defaultMessage: 'Your nomination for {name} is withdrawn.'}, {name}), opener.current)}
                />
            )}
            {dialog?.kind === 'vote' && (
                <VoteDialog
                    client={client}
                    cycle={dialog.cycle}
                    onClose={close}
                    onDone={(next) => done(next.my_vote ?
                        intl.formatMessage({id: 'rr.awards.tab.vote_saved', defaultMessage: 'Your vote for {name} is saved.'}, {name: next.name}) :
                        intl.formatMessage({id: 'rr.awards.tab.vote_withdrawn', defaultMessage: 'Your vote for {name} is withdrawn.'}, {name: next.name}), opener.current)}
                />
            )}
            {dialog?.kind === 'select' && (
                <SelectDialog
                    client={client}
                    currentUserID={currentUserID}
                    cycle={dialog.cycle}
                    onClose={close}
                    onDone={({cycle: {name, status}, unposted}) => {
                        let message = intl.formatMessage({id: 'rr.awards.tab.decided', defaultMessage: 'The winners of {name} are announced.'}, {name});
                        if (status === 'no_award') {
                            message = intl.formatMessage({id: 'rr.awards.tab.ended', defaultMessage: '{name} ended without a winner.'}, {name});
                        } else if (unposted > 0) {
                            message = intl.formatMessage({id: 'rr.awards.tab.unposted', defaultMessage: 'The winners are chosen, but award cards not posted yet: {count}. They are tried again the next morning.'}, {count: unposted});
                        }

                        // The button that opened the dialog is about to go.
                        done(message, told.current);
                    }}
                />
            )}
        </div>
    );
}
