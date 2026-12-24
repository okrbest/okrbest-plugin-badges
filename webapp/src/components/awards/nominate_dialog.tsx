import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useState} from 'react';
import {useIntl} from 'react-intl';

import {Modal} from 'components/utils/dialog';

import type {AwardCycle} from 'types/recognition';

import Combobox from '../recognition_admin/combobox';
import {managerOptions, usePeopleSearch} from '../recognition_admin/people_field';

// Limits match the server (specs/023-award-programs/data-model.md Nomination.reason).
export const REASON_MIN = 10;
export const REASON_MAX = 500;

const ids = {
    title: 'rr-nominate-title',
    person: 'rr-nominate-person',
    personError: 'rr-nominate-person-error',
    reason: 'rr-nominate-reason',
    reasonError: 'rr-nominate-reason-error',
    count: 'rr-nominate-count',
    notice: 'rr-nominate-notice',
};

const length = (s: string) => Array.from(s).length;

type Props = {
    client: Pick<Client, 'nominate' | 'withdrawNomination'>;
    teamID: string;
    currentUserID: string;
    cycle: AwardCycle;

    // onClose says whether the cycle turned out to be out of date.
    onClose: (stale: boolean) => void;
    onDone: (cycle: AwardCycle, result: 'saved' | 'withdrawn') => void;
};

// NominateDialog makes, changes or withdraws the viewer's one nomination in a cycle
// (specs/023-award-programs/contracts/ui.md §4).
export function NominateDialog({client, teamID, currentUserID, cycle, onClose, onDone}: Props) {
    const intl = useIntl();
    const mine = cycle.my_nomination;
    const [person, setPerson] = useState(mine ? {id: mine.nominee.id, label: `${mine.nominee.display_name} (@${mine.nominee.username})`} : null);
    const [reason, setReason] = useState(mine?.reason ?? '');
    const [errors, setErrors] = useState<{nominee_id?: string; reason?: string}>({});
    const [formError, setFormError] = useState('');
    const [sending, setSending] = useState(false);
    const [stale, setStale] = useState(false);
    const [withdrawing, setWithdrawing] = useState(false);

    // cameBack says the withdraw question was turned down: the focus returns to its button.
    const [cameBack, setCameBack] = useState(false);
    const search = usePeopleSearch(teamID);
    const options = managerOptions(search.found, [currentUserID]);

    // A nomination on its way is answered before the dialog closes.
    const close = () => {
        if (!sending) {
            onClose(stale);
        }
    };
    const refuse = (field: 'nominee_id' | 'reason', message: string) => {
        setErrors({[field]: message});
        document.getElementById(field === 'reason' ? ids.reason : ids.person)?.focus();
    };
    const send = async (request: () => Promise<AwardCycle>, result: 'saved' | 'withdrawn') => {
        setSending(true);
        setErrors({});
        setFormError('');
        try {
            onDone(await request(), result);
        } catch (err) {
            setSending(false);
            setWithdrawing(false);
            const body = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body : null;
            if (body && (body.field === 'nominee_id' || body.field === 'reason')) {
                refuse(body.field, body.message);
                return;
            }

            // The cycle closed, or is no longer open to the viewer: nothing more can be sent.
            setStale(Boolean(body));
            setFormError(body?.message || intl.formatMessage({id: 'rr.awards.nominate.failed', defaultMessage: "Couldn't save the nomination. Try again."}));
        }
    };
    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        if (sending || stale) {
            return;
        }
        if (!person) {
            refuse('nominee_id', intl.formatMessage({id: 'rr.awards.nominate.person_required', defaultMessage: 'Choose someone to nominate.'}));
            return;
        }
        if (length(reason.trim()) < REASON_MIN) {
            refuse('reason', intl.formatMessage({id: 'rr.awards.nominate.reason_short', defaultMessage: 'Write a reason of at least {min} characters.'}, {min: REASON_MIN}));
            return;
        }
        send(() => client.nominate(cycle.id, person.id, reason.trim()), 'saved');
    };

    const fieldError = (id: string, message?: string) => message && (
        <p
            id={id}
            className='RecognitionAdmin__fieldError'
            role='alert'
        >{message}</p>
    );

    let footer: React.ReactNode;
    if (withdrawing) {
        // The keys keep React from turning one step's buttons into the other's, which would
        // leave the focus on a button that is gone.
        footer = (
            <React.Fragment key='ask'>
                <p
                    className='AwardDialog__ask'
                    role='status'
                >
                    {intl.formatMessage({id: 'rr.awards.nominate.withdraw_ask', defaultMessage: 'Withdraw your nomination? The reason you wrote is deleted too.'})}
                </p>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    disabled={sending}
                    autoFocus={true}
                    onClick={() => {
                        setCameBack(true);
                        setWithdrawing(false);
                    }}
                >
                    {intl.formatMessage({id: 'rr.awards.back', defaultMessage: 'Go back'})}
                </button>
                <button
                    type='button'
                    className='btn btn-danger'
                    disabled={sending}
                    onClick={() => send(() => client.withdrawNomination(cycle.id), 'withdrawn')}
                >
                    {sending ? intl.formatMessage({id: 'rr.awards.nominate.withdraw_sending', defaultMessage: 'Withdrawing…'}) : intl.formatMessage({id: 'rr.awards.nominate.withdraw_yes', defaultMessage: 'Withdraw'})}
                </button>
            </React.Fragment>
        );
    } else {
        let action = intl.formatMessage({id: 'rr.awards.nominate.submit', defaultMessage: 'Nominate'});
        if (sending) {
            action = intl.formatMessage({id: 'rr.awards.nominate.sending', defaultMessage: 'Sending…'});
        } else if (mine) {
            action = intl.formatMessage({id: 'rr.awards.nominate.change', defaultMessage: 'Change nomination'});
        }
        footer = (
            <React.Fragment key='form'>
                {mine && (
                    <button
                        type='button'
                        className='btn btn-tertiary AwardDialog__withdraw'
                        autoFocus={cameBack}
                        disabled={sending || stale}
                        onClick={() => setWithdrawing(true)}
                    >
                        {intl.formatMessage({id: 'rr.awards.nominate.withdraw', defaultMessage: 'Withdraw nomination'})}
                    </button>
                )}
                <button
                    type='button'
                    className='btn btn-tertiary'
                    disabled={sending}
                    onClick={close}
                >
                    {intl.formatMessage({id: 'rr.awards.cancel', defaultMessage: 'Cancel'})}
                </button>
                <button
                    type='submit'
                    className='btn btn-primary'
                    disabled={sending || stale}
                >{action}</button>
            </React.Fragment>
        );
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
                        {intl.formatMessage({id: 'rr.awards.nominate.title', defaultMessage: 'Nominate for {name}'}, {name: cycle.name})}
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='RecognitionAdmin__form'>
                        <div className='RecognitionAdmin__field'>
                            <label
                                htmlFor={ids.person}
                                className='RecognitionAdmin__label'
                            >
                                {intl.formatMessage({id: 'rr.awards.nominate.person', defaultMessage: 'Colleague'})}
                            </label>
                            <Combobox
                                id={ids.person}
                                selectedLabel={person?.label ?? ''}
                                selectedValue={person?.id ?? ''}
                                options={options}
                                onQueryChange={search.onQuery}
                                onSelect={(id) => {
                                    const option = options.find((o) => o.value === id);
                                    if (option) {
                                        setPerson({id, label: `${option.label} (${option.detail})`});
                                        setErrors({});
                                    }
                                }}
                                emptyText={intl.formatMessage({id: 'rr.settings.no_results', defaultMessage: 'No matches.'})}
                                describedBy={errors.nominee_id ? ids.personError : undefined}
                                invalid={Boolean(errors.nominee_id)}
                            />
                            {fieldError(ids.personError, errors.nominee_id)}
                        </div>
                        <div className='RecognitionAdmin__field'>
                            <div className='RecognitionAdmin__labelRow'>
                                <label
                                    htmlFor={ids.reason}
                                    className='RecognitionAdmin__label'
                                >
                                    {intl.formatMessage({id: 'rr.awards.nominate.reason', defaultMessage: 'Reason'})}
                                </label>
                                <span
                                    id={ids.count}
                                    className='RecognitionAdmin__counter'
                                >{`${length(reason.trim())}/${REASON_MAX}`}</span>
                            </div>
                            <textarea
                                id={ids.reason}
                                name={ids.reason}
                                className='form-control'
                                rows={5}
                                maxLength={REASON_MAX}
                                value={reason}
                                aria-invalid={Boolean(errors.reason) || undefined}
                                aria-describedby={[ids.notice, ids.count, errors.reason ? ids.reasonError : ''].filter(Boolean).join(' ')}
                                onChange={(e) => {
                                    setReason(e.target.value);
                                    setErrors({});
                                }}
                            />
                            <p
                                id={ids.notice}
                                className='RecognitionAdmin__help'
                            >
                                {cycle.selection === 'vote' ?
                                    intl.formatMessage({id: 'rr.awards.nominate.notice_vote', defaultMessage: "The colleague's name is shown as a candidate in the vote. Your reason is shown with your name if they win."}) :
                                    intl.formatMessage({id: 'rr.awards.nominate.notice', defaultMessage: 'If this colleague wins, your reason is shown in the recognition channel with your name. Otherwise only the committee can see it.'})}
                            </p>
                            {fieldError(ids.reasonError, errors.reason)}
                        </div>
                        {formError && (
                            <p
                                className='RecognitionAdmin__fieldError'
                                role='alert'
                            >{formError}</p>
                        )}
                    </div>
                </Modal.Body>
                <Modal.Footer>{footer}</Modal.Footer>
            </form>
        </Modal>
    );
}
