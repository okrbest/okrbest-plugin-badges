import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useEffect, useState} from 'react';
import {useIntl} from 'react-intl';

import {Modal} from 'components/utils/dialog';

import type {AwardCycle, AwardPerson} from 'types/recognition';

import {awardDay} from './format';

import {SubmitHint, submitHintFor} from '../recognition_admin/submit_hint';

const ids = {
    title: 'rr-vote-title',
    notice: 'rr-vote-notice',
    error: 'rr-vote-error',
};

type Props = {
    client: Pick<Client, 'getAwardCandidates' | 'vote' | 'withdrawVote'>;
    cycle: AwardCycle;

    // onClose says whether the cycle turned out to be out of date.
    onClose: (stale: boolean) => void;
    onDone: (cycle: AwardCycle) => void;
};

// VoteDialog casts, changes or withdraws the viewer's one vote in a cycle. It shows names only:
// never a reason or a count (specs/024-award-voting/contracts/ui.md §4).
export function VoteDialog({client, cycle, onClose, onDone}: Props) {
    const intl = useIntl();
    const mine = cycle.my_vote ?? null;
    const [candidates, setCandidates] = useState<AwardPerson[] | null>(null);
    const [loadFailed, setLoadFailed] = useState(false);
    const [chosen, setChosen] = useState(mine?.id ?? '');
    const [fieldError, setFieldError] = useState('');
    const [formError, setFormError] = useState('');
    const [sending, setSending] = useState<'' | 'vote' | 'withdraw'>('');
    const [stale, setStale] = useState(false);

    useEffect(() => {
        let live = true;
        client.getAwardCandidates(cycle.id).then(
            (found) => live && setCandidates(found.candidates),
            () => live && setLoadFailed(true),
        );
        return () => {
            live = false;
        };
    }, [client, cycle.id]);

    // A vote on its way is answered before the dialog closes.
    const close = () => {
        if (!sending) {
            onClose(stale);
        }
    };
    const send = async (request: () => Promise<AwardCycle>, what: 'vote' | 'withdraw') => {
        setSending(what);
        setFieldError('');
        setFormError('');
        try {
            onDone(await request());
        } catch (err) {
            setSending('');
            const body = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body : null;
            if (body?.field === 'nominee_id') {
                setFieldError(body.message);
                return;
            }

            // The vote closed, or is no longer open to the viewer: nothing more can be sent.
            setStale(Boolean(body));
            setFormError(body?.message || intl.formatMessage({id: 'rr.awards.vote.failed', defaultMessage: "Couldn't save your vote. Try again."}));
        }
    };
    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        if (!sending && !stale && chosen) {
            send(() => client.vote(cycle.id, chosen), 'vote');
        }
    };

    let action = intl.formatMessage({id: 'rr.awards.vote.submit', defaultMessage: 'Vote'});
    if (sending === 'vote') {
        action = intl.formatMessage({id: 'rr.awards.vote.sending', defaultMessage: 'Voting…'});
    } else if (mine) {
        action = intl.formatMessage({id: 'rr.awards.vote.change', defaultMessage: 'Change vote'});
    }

    let choices: React.ReactNode = null;
    if (loadFailed) {
        choices = (
            <p
                className='RecognitionAdmin__fieldError'
                role='alert'
            >{intl.formatMessage({id: 'rr.awards.vote.load_failed', defaultMessage: "Couldn't load the candidates. Close this and try again."})}</p>
        );
    } else if (!candidates) {
        choices = (
            <p
                className='RecognitionAdmin__help'
                role='status'
            >{intl.formatMessage({id: 'rr.awards.vote.loading', defaultMessage: 'Loading the candidates…'})}</p>
        );
    } else if (candidates.length === 0) {
        choices = <p className='RecognitionAdmin__help'>{intl.formatMessage({id: 'rr.awards.vote.empty', defaultMessage: 'There is no one you can vote for.'})}</p>;
    } else {
        choices = candidates.map((c) => (
            <label
                key={c.id}
                className='RecognitionAdmin__check'
            >
                <input
                    type='radio'
                    name='rr-vote-candidate'
                    value={c.id}
                    checked={chosen === c.id}
                    disabled={Boolean(sending)}
                    onChange={() => {
                        setChosen(c.id);
                        setFieldError('');
                    }}
                />
                <span>{c.display_name || c.username}</span>
            </label>
        ));
    }

    return (
        <Modal
            show={true}
            onHide={close}
            restoreFocus={false}
            aria-labelledby={ids.title}
            dialogClassName='RecognitionAdmin__modal AwardDialog'
        >
            <form
                noValidate={true}
                onSubmit={submit}
            >
                <Modal.Header closeButton={true}>
                    <Modal.Title id={ids.title}>
                        {intl.formatMessage({id: 'rr.awards.vote.title', defaultMessage: 'Vote for {name}'}, {name: cycle.name})}
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='RecognitionAdmin__form'>
                        <fieldset
                            className='RecognitionAdmin__field'
                            aria-describedby={[ids.notice, fieldError ? ids.error : ''].filter(Boolean).join(' ')}
                        >
                            <legend className='RecognitionAdmin__label'>
                                {intl.formatMessage({id: 'rr.awards.vote.legend', defaultMessage: 'Until {day} · Vote for one person'}, {day: awardDay(intl, cycle.vote_ends_on ?? cycle.ends_on)})}
                            </legend>
                            {choices}
                            {fieldError && (
                                <p
                                    id={ids.error}
                                    className='RecognitionAdmin__fieldError'
                                    role='alert'
                                >{fieldError}</p>
                            )}
                        </fieldset>
                        <p
                            id={ids.notice}
                            className='RecognitionAdmin__help'
                        >
                            {intl.formatMessage({id: 'rr.awards.vote.secret', defaultMessage: 'Who voted for whom is not shown on any screen, not even to the committee or the admins.'})}
                        </p>
                        {formError && (
                            <p
                                className='RecognitionAdmin__fieldError'
                                role='alert'
                            >{formError}</p>
                        )}
                    </div>
                </Modal.Body>
                <Modal.Footer>
                    <SubmitHint
                        form='vote'
                        show={!sending && !stale && !chosen}
                    />
                    {mine && (
                        <button
                            type='button'
                            className='btn btn-tertiary AwardDialog__withdraw'
                            disabled={Boolean(sending) || stale}
                            onClick={() => send(() => client.withdrawVote(cycle.id), 'withdraw')}
                        >
                            {sending === 'withdraw' ? intl.formatMessage({id: 'rr.awards.vote.withdraw_sending', defaultMessage: 'Withdrawing…'}) : intl.formatMessage({id: 'rr.awards.vote.withdraw', defaultMessage: 'Withdraw vote'})}
                        </button>
                    )}
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        disabled={Boolean(sending)}
                        onClick={close}
                    >
                        {intl.formatMessage({id: 'rr.awards.cancel', defaultMessage: 'Cancel'})}
                    </button>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        disabled={Boolean(sending) || stale || !chosen}
                        aria-describedby={submitHintFor('vote', !sending && !stale && !chosen)}
                    >{action}</button>
                </Modal.Footer>
            </form>
        </Modal>
    );
}
