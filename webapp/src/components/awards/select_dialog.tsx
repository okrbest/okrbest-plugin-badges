import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {useIntl} from 'react-intl';

import type {AwardCycle, AwardDecision, AwardNominee} from 'types/recognition';

import './awards.scss';

// The most winners a cycle has; the server checks it too (specs/023-award-programs/data-model.md AwardWinner).
export const MAX_WINNERS = 5;

const titleID = 'rr-award-select-title';
const reasonID = (userID: string) => `rr-award-select-${userID}`;

type Props = {
    client: Pick<Client, 'getAwardNominations' | 'decideAward'>;
    currentUserID: string;
    cycle: AwardCycle;

    // onClose says whether the cycle turned out to be out of date.
    onClose: (stale: boolean) => void;
    onDone: (decision: AwardDecision) => void;
};

// SelectDialog shows a committee member who was nominated and why. Once nominations end it also
// decides the winners (specs/023-award-programs/contracts/ui.md §6).
export function SelectDialog({client, currentUserID, cycle, onClose, onDone}: Props) {
    const intl = useIntl();
    const deciding = cycle.status === 'selecting';
    const [nominees, setNominees] = useState<AwardNominee[] | null>(null);

    // bonus is what deciding now pays each winner: the points, or null with points off (024 §7).
    const [bonus, setBonus] = useState<number | null>(0);
    const [loadFailed, setLoadFailed] = useState(false);
    const [picked, setPicked] = useState<string[]>([]);
    const [asking, setAsking] = useState<'winners' | 'none' | null>(null);
    const [sending, setSending] = useState(false);
    const [error, setError] = useState('');
    const [stale, setStale] = useState(false);
    const actions = {winners: useRef<HTMLButtonElement>(null), none: useRef<HTMLButtonElement>(null)};
    const returnTo = useRef<'winners' | 'none' | null>(null);

    const load = useCallback(async () => {
        setLoadFailed(false);
        try {
            const read = await client.getAwardNominations(cycle.id);
            const next = read.nominees;
            const points = read.cycle.bonus_points ?? 0;
            setBonus(points > 0 && read.points_enabled === false ? null : points);
            setNominees(next);
            setPicked((ids) => ids.filter((id) => next.some((n) => n.user.id === id && n.can_win)));
        } catch {
            setNominees(null);
            setLoadFailed(true);
        }
    }, [client, cycle.id]);
    useEffect(() => {
        load();
    }, [load]);

    // Going back from the question returns to the button that asked it.
    useEffect(() => {
        if (!asking && returnTo.current) {
            actions[returnTo.current].current?.focus();
            returnTo.current = null;
        }
    });

    // A decision on its way is answered before the dialog closes.
    const close = () => {
        if (!sending) {
            onClose(stale);
        }
    };
    const back = () => {
        returnTo.current = asking;
        setAsking(null);
    };
    const winners = (nominees ?? []).filter((n) => picked.includes(n.user.id));
    const send = async () => {
        setSending(true);
        setError('');
        try {
            onDone(await client.decideAward(cycle.id, asking === 'none' ? [] : winners.map((n) => n.user.id)));
        } catch (err) {
            setSending(false);
            setAsking(null);
            const body = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body : null;
            setError(body?.message || intl.formatMessage({id: 'rr.awards.select.failed', defaultMessage: "Couldn't confirm the winners. Try again."}));
            if (body?.id === 'rr.awards.winners_invalid') {
                load();
            } else {
                // Someone else decided, or the viewer may not decide now: nothing more can be sent.
                setStale(Boolean(body));
            }
        }
    };

    const title = deciding ?
        intl.formatMessage({id: 'rr.awards.select.title', defaultMessage: 'Choose winners for {name}'}, {name: cycle.name}) :
        intl.formatMessage({id: 'rr.awards.select.read_title', defaultMessage: 'Nominations for {name}'}, {name: cycle.name});

    const row = ({user, can_win: canWin, nominations, votes}: AwardNominee) => {
        const chosen = picked.includes(user.id);
        let why = '';
        if (deciding && !canWin) {
            why = user.id === currentUserID ?
                intl.formatMessage({id: 'rr.awards.select.self', defaultMessage: "You can't choose yourself"}) :
                intl.formatMessage({id: 'rr.awards.select.gone', defaultMessage: 'Not an active member of this team now'});
        }
        const name = <span className='AwardNominee__name'>{user.display_name}</span>;
        return (
            <li
                key={user.id}
                className='AwardNominee'
            >
                <div className='AwardNominee__head'>
                    {deciding ? (
                        <label className='RecognitionAdmin__check'>
                            <input
                                type='checkbox'
                                name='rr-award-winner'
                                value={user.id}
                                checked={chosen}
                                disabled={!canWin || stale || asking !== null || (!chosen && picked.length >= MAX_WINNERS)}
                                aria-describedby={why ? reasonID(user.id) : undefined}
                                onChange={() => setPicked((all) => (chosen ? all.filter((id) => id !== user.id) : [...all, user.id]))}
                            />
                            {name}
                        </label>
                    ) : name}
                    {typeof votes === 'number' && (
                        <span className='AwardNominee__votes'>
                            {intl.formatMessage({id: 'rr.awards.select.votes', defaultMessage: 'Votes: {count}'}, {count: intl.formatNumber(votes)})}
                        </span>
                    )}
                    <span className='AwardNominee__count'>
                        {intl.formatMessage({id: 'rr.awards.select.count', defaultMessage: 'Nominations: {count}'}, {count: intl.formatNumber(nominations.length)})}
                    </span>
                </div>
                {why && (
                    <p
                        id={reasonID(user.id)}
                        className='AwardNominee__why'
                    >{why}</p>
                )}
                <ul className='AwardNominee__reasons'>
                    {nominations.map((n) => (
                        <li key={n.nominator.id}>
                            <p className='AwardNominee__reason'>{n.reason}</p>
                            <p className='AwardNominee__by'>{n.nominator.display_name}</p>
                        </li>
                    ))}
                </ul>
            </li>
        );
    };

    let body: React.ReactNode;
    if (loadFailed) {
        body = (
            <div className='AwardDialog__failed'>
                <p
                    className='RecognitionAdmin__fieldError'
                    role='alert'
                >
                    {intl.formatMessage({id: 'rr.awards.select.load_failed', defaultMessage: "Couldn't load the nominations."})}
                </p>
                <button
                    type='button'
                    className='btn btn-tertiary btn-sm'
                    onClick={load}
                >
                    {intl.formatMessage({id: 'rr.panel.retry', defaultMessage: 'Try again'})}
                </button>
            </div>
        );
    } else if (!nominees) {
        body = <p className='AwardDialog__note'>{intl.formatMessage({id: 'rr.panel.loading', defaultMessage: 'Loading'})}</p>;
    } else if (nominees.length === 0) {
        body = <p className='AwardDialog__note'>{intl.formatMessage({id: 'rr.awards.select.empty', defaultMessage: 'No nominations yet.'})}</p>;
    } else {
        body = (
            <>
                {nominees.some((n) => typeof n.votes === 'number') && (
                    <p className='AwardDialog__note'>
                        {intl.formatMessage({id: 'rr.awards.select.votes_note', defaultMessage: 'Only the committee sees the votes. You may decide differently from them.'})}
                    </p>
                )}
                {deciding && (
                    <div className='AwardDialog__picked'>
                        <span>{intl.formatMessage({id: 'rr.awards.select.help', defaultMessage: 'Choose up to {max} winners.'}, {max: MAX_WINNERS})}</span>
                        <span role='status'>
                            {intl.formatMessage({id: 'rr.awards.select.picked', defaultMessage: 'Winners chosen: {count}/{max}'}, {count: picked.length, max: MAX_WINNERS})}
                        </span>
                    </div>
                )}
                <ul
                    className='AwardDialog__nominees'
                    tabIndex={0}
                    aria-label={intl.formatMessage({id: 'rr.awards.select.list_label', defaultMessage: 'People nominated'})}
                >
                    {nominees.map(row)}
                </ul>
            </>
        );
    }

    let footer: React.ReactNode;
    if (asking) {
        const none = asking === 'none';
        const names = winners.map((n) => n.user.display_name).join(', ');
        let bonusNote = '';
        if (bonus === null) {
            bonusNote = intl.formatMessage({id: 'rr.awards.select.bonus_off', defaultMessage: "Points are off, so there's no bonus."});
        } else if (bonus > 0) {
            bonusNote = intl.formatMessage({id: 'rr.awards.select.bonus', defaultMessage: 'Each winner gets a {points}P bonus.'}, {points: intl.formatNumber(bonus)});
        }
        let yes: string;
        if (none) {
            yes = sending ? intl.formatMessage({id: 'rr.awards.select.none_sending', defaultMessage: 'Ending…'}) : intl.formatMessage({id: 'rr.awards.select.none_yes', defaultMessage: 'End the cycle'});
        } else {
            yes = sending ? intl.formatMessage({id: 'rr.awards.select.sending', defaultMessage: 'Confirming…'}) : intl.formatMessage({id: 'rr.awards.select.yes', defaultMessage: 'Confirm and announce'});
        }

        // The keys keep React from turning one step's buttons into the other's, which would
        // leave the focus where it was.
        footer = (
            <React.Fragment key='ask'>
                <p
                    className='AwardDialog__ask'
                    role='status'
                >
                    {none ?
                        intl.formatMessage({id: 'rr.awards.select.none_ask', defaultMessage: "End this cycle without a winner? This can't be undone."}) :
                        [intl.formatMessage({id: 'rr.awards.select.ask', defaultMessage: "Confirm {names}? It is announced in the recognition channel right away and can't be undone."}, {names}), bonusNote].filter(Boolean).join(' ')}
                </p>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    disabled={sending}
                    autoFocus={true}
                    onClick={back}
                >
                    {intl.formatMessage({id: 'rr.awards.back', defaultMessage: 'Go back'})}
                </button>
                <button
                    type='button'
                    className='btn btn-primary'
                    disabled={sending}
                    onClick={send}
                >{yes}</button>
            </React.Fragment>
        );
    } else {
        footer = (
            <React.Fragment key='choose'>
                {deciding && nominees && (
                    <button
                        ref={actions.none}
                        type='button'
                        className='btn btn-tertiary AwardDialog__withdraw'
                        disabled={stale}
                        onClick={() => setAsking('none')}
                    >
                        {intl.formatMessage({id: 'rr.awards.select.none', defaultMessage: 'End without a winner'})}
                    </button>
                )}
                <button
                    type='button'
                    className='btn btn-tertiary'
                    onClick={close}
                >
                    {intl.formatMessage({id: 'rr.awards.select.close', defaultMessage: 'Close'})}
                </button>
                {deciding && nominees && (
                    <button
                        ref={actions.winners}
                        type='button'
                        className='btn btn-primary'
                        disabled={stale || picked.length === 0}
                        onClick={() => setAsking('winners')}
                    >
                        {intl.formatMessage({id: 'rr.awards.select.confirm', defaultMessage: 'Confirm winners'})}
                    </button>
                )}
            </React.Fragment>
        );
    }

    return (
        <Modal
            show={true}
            onHide={close}
            restoreFocus={false}
            aria-labelledby={titleID}
            dialogClassName='RecognitionAdmin__modal AwardDialog'
        >
            <Modal.Header closeButton={true}>
                <Modal.Title id={titleID}>{title}</Modal.Title>
            </Modal.Header>
            <Modal.Body>
                {body}
                {error && (
                    <p
                        className='RecognitionAdmin__fieldError AwardDialog__error'
                        role='alert'
                    >{error}</p>
                )}
            </Modal.Body>
            <Modal.Footer>{footer}</Modal.Footer>
        </Modal>
    );
}
