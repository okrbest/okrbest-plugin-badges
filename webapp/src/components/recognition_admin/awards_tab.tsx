import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {FormattedMessage, useIntl} from 'react-intl';
import type {IntlShape} from 'react-intl';

import type {Badge} from 'types/badges';
import type {AwardCycleStatus, AwardCycleSummary, AwardProgram, AwardProgramList} from 'types/recognition';

import AwardModal, {AWARD_FIELDS, CADENCE_LABELS, draftFromProgram, fieldID, inputFromDraft} from './award_modal';
import type {AwardDraft, AwardFieldErrors} from './award_modal';
import Icon from './icons';
import {peopleField, usePeopleSearch} from './people_field';
import {focusLater} from './settings_tab';
import {objectParticle} from './values_tab';

import {awardDay, awardDays, awardScope} from '../awards/format';
import BadgeImage from '../utils/badge_image';

type AwardsClient = Pick<Client, 'getAwardPrograms' | 'createAwardProgram' | 'updateAwardProgram' | 'endAwardProgram'>;

const STATUS_LABELS: Record<AwardCycleStatus, {id: string; defaultMessage: string}> = {
    nominating: {id: 'rr.awards.status_nominating', defaultMessage: 'taking nominations'},
    voting: {id: 'rr.awards.status_voting', defaultMessage: 'voting'},
    selecting: {id: 'rr.awards.status_selecting', defaultMessage: 'choosing winners'},
    decided: {id: 'rr.awards.status_decided', defaultMessage: 'winners announced'},
    no_award: {id: 'rr.awards.status_no_award', defaultMessage: 'ended without a winner'},
};

const isOpen = (status: AwardCycleStatus) => status === 'nominating' || status === 'voting' || status === 'selecting';

// cycleStatus names where a cycle is, with the last day of an open vote and, once the vote ended,
// how many voted (specs/024-award-voting/contracts/ui.md §1).
function cycleStatus(intl: IntlShape, c: AwardCycleSummary): string {
    const status = intl.formatMessage(STATUS_LABELS[c.status]);
    if (c.status === 'voting' && c.vote_ends_on) {
        return intl.formatMessage({id: 'rr.awards.status_voting_until', defaultMessage: 'voting (until {day})'}, {day: awardDay(intl, c.vote_ends_on)});
    }
    if (typeof c.voters === 'number') {
        return intl.formatMessage({id: 'rr.awards.status_voted', defaultMessage: '{count} voted, {status}'}, {count: c.voters, status});
    }
    return status;
}

type RowProps = {
    program: AwardProgram;
    pointsEnabled: boolean;
    onEdit: () => void;
    onEnd: () => void;
};

// ProgramRow shows a program: how it runs, its next cycle, the open cycles and the last one.
const ProgramRow = ({program: p, pointsEnabled, onEdit, onEnd}: RowProps) => {
    const intl = useIntl();
    return (
        <li className={p.active ? 'RecognitionAdmin__value' : 'RecognitionAdmin__value is-inactive'}>
            <span className='RecognitionAdmin__valueEmoji'>
                <BadgeImage
                    badge={p.badge as unknown as Badge}
                    size={20}
                />
            </span>
            <div className='RecognitionAdmin__valueText'>
                <span className='RecognitionAdmin__valueName'>{p.name}</span>
                <span className='RecognitionAdmin__rewardFacts'>
                    <span><FormattedMessage {...CADENCE_LABELS[p.cadence]}/></span>
                    <span>{awardScope(intl, p.scope_unit)}</span>
                    {p.selection === 'vote' && (
                        <span>
                            <FormattedMessage
                                id='rr.awards.selection_vote_days'
                                defaultMessage='Vote ({count} days)'
                                values={{count: p.vote_days ?? 0}}
                            />
                        </span>
                    )}
                    <span>
                        <FormattedMessage
                            id='rr.awards.committee_count'
                            defaultMessage='{count} on the committee'
                            values={{count: p.committee.length}}
                        />
                    </span>
                    {(p.bonus_points ?? 0) > 0 && (
                        <span>
                            {pointsEnabled ? (
                                <FormattedMessage
                                    id='rr.awards.bonus'
                                    defaultMessage='{points}P bonus'
                                    values={{points: p.bonus_points}}
                                />
                            ) : (
                                <FormattedMessage
                                    id='rr.awards.bonus_points_off'
                                    defaultMessage='{points}P bonus (points off)'
                                    values={{points: p.bonus_points}}
                                />
                            )}
                        </span>
                    )}
                </span>
                {p.active && (
                    <span className='RecognitionAdmin__help'>
                        {p.next ? (
                            <FormattedMessage
                                id='rr.awards.next'
                                defaultMessage='Next nominations: {days}'
                                values={{days: awardDays(intl, p.next.start_on, p.next.end_on)}}
                            />
                        ) : (
                            <FormattedMessage
                                id='rr.awards.next_none'
                                defaultMessage='No cycle is planned'
                            />
                        )}
                    </span>
                )}
                {p.cycles.map((c) => (
                    <span
                        key={c.id}
                        className='RecognitionAdmin__help'
                    >
                        {intl.formatMessage(isOpen(c.status) ? {
                            id: 'rr.awards.cycle_open',
                            defaultMessage: 'Now: {days}, {count} nominations, {status}',
                        } : {
                            id: 'rr.awards.cycle_last',
                            defaultMessage: 'Last: {days}, {count} nominations, {status}',
                        }, {days: awardDays(intl, c.starts_on, c.ends_on), count: c.nominations, status: cycleStatus(intl, c)})}
                    </span>
                ))}
                {(p.active || p.cycles.some((c) => isOpen(c.status))) && !p.committee.some((m) => m.active) && (
                    <span className='RecognitionAdmin__help'>
                        <FormattedMessage
                            id='rr.awards.no_committee'
                            defaultMessage='No one on the committee is active. Choose a committee.'
                        />
                    </span>
                )}
            </div>
            {!p.active && p.cycles.some((c) => isOpen(c.status)) && (
                <div className='RecognitionAdmin__valueActions'>
                    <button
                        type='button'
                        className='btn btn-tertiary btn-sm'
                        aria-label={intl.formatMessage({id: 'rr.awards.change_committee_label', defaultMessage: 'Change the committee of {name}'}, {name: p.name})}
                        onClick={onEdit}
                    >
                        <FormattedMessage
                            id='rr.awards.change_committee'
                            defaultMessage='Change committee'
                        />
                    </button>
                </div>
            )}
            {p.active && (
                <div className='RecognitionAdmin__valueActions'>
                    <button
                        type='button'
                        className='btn btn-tertiary btn-sm'
                        aria-label={intl.formatMessage({id: 'rr.awards.edit_label', defaultMessage: 'Edit {name}'}, {name: p.name})}
                        onClick={onEdit}
                    >
                        <FormattedMessage
                            id='rr.awards.edit'
                            defaultMessage='Edit'
                        />
                    </button>
                    <button
                        type='button'
                        className='btn btn-tertiary btn-sm'
                        aria-label={intl.formatMessage({id: 'rr.awards.end_label', defaultMessage: 'End {name}'}, {name: p.name})}
                        onClick={onEnd}
                    >
                        <FormattedMessage
                            id='rr.awards.end'
                            defaultMessage='End'
                        />
                    </button>
                </div>
            )}
        </li>
    );
};

type EndProps = {
    client: AwardsClient;
    teamID: string;
    program: AwardProgram;
    onClose: () => void;
    onDone: () => void;
};

// EndDialog asks before a program ends for good. It stays open until the server answers.
const EndDialog = ({client, teamID, program, onClose, onDone}: EndProps) => {
    const intl = useIntl();
    const [sending, setSending] = useState(false);
    const [error, setError] = useState('');
    const close = () => {
        if (!sending) {
            onClose();
        }
    };
    const end = async () => {
        setSending(true);
        setError('');
        try {
            await client.endAwardProgram(teamID, program.id);
            onDone();
        } catch {
            setSending(false);
            setError(intl.formatMessage({id: 'rr.awards.end_failed', defaultMessage: "Couldn't end the award. Try again."}));
        }
    };
    return (
        <Modal
            show={true}
            onHide={close}
            aria-labelledby='rr-award-end-title'
            dialogClassName='RecognitionAdmin__modal'
        >
            <Modal.Header closeButton={true}>
                <Modal.Title id='rr-award-end-title'>
                    <FormattedMessage
                        id='rr.awards.end_title'
                        defaultMessage='End {name}?'
                        values={{name: program.name, eul: objectParticle(program.name)}}
                    />
                </Modal.Title>
            </Modal.Header>
            <Modal.Body>
                <p>
                    <FormattedMessage
                        id='rr.awards.end_body'
                        defaultMessage="No new cycles open. A cycle that is open now goes on until it is decided. This can't be undone."
                    />
                </p>
                {error && (
                    <p
                        className='RecognitionAdmin__saveError'
                        role='alert'
                    >
                        <Icon name='alert'/>
                        <span>{error}</span>
                    </p>
                )}
            </Modal.Body>
            <Modal.Footer>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    disabled={sending}
                    autoFocus={true}
                    onClick={close}
                >
                    <FormattedMessage
                        id='rr.awards.cancel'
                        defaultMessage='Cancel'
                    />
                </button>
                <button
                    type='button'
                    className='btn btn-danger'
                    disabled={sending}
                    onClick={end}
                >
                    {sending ? intl.formatMessage({id: 'rr.awards.ending', defaultMessage: 'Ending…'}) : intl.formatMessage({id: 'rr.awards.end', defaultMessage: 'End'})}
                </button>
            </Modal.Footer>
        </Modal>
    );
};

type ModalState = {
    show: boolean;
    program: AwardProgram | null;
    draft: AwardDraft;
    saving: boolean;
    fieldErrors: AwardFieldErrors;
    formError: string;
};

const CLOSED_MODAL: ModalState = {show: false, program: null, draft: draftFromProgram(null), saving: false, fieldErrors: {}, formError: ''};

// AwardsTab lets a team admin run the team's award programs (specs/023-award-programs/contracts/ui.md §1).
const AwardsTab = ({client, teamID}: {client: AwardsClient; teamID: string}) => {
    const intl = useIntl();
    const [list, setList] = useState<AwardProgramList | null>(null);
    const [failed, setFailed] = useState(false);
    const [announcement, setAnnouncement] = useState('');
    const [modal, setModal] = useState<ModalState>(CLOSED_MODAL);
    const [ending, setEnding] = useState<AwardProgram | null>(null);
    const search = usePeopleSearch(teamID);
    const opener = useRef<HTMLElement | null>(null);

    const load = useCallback(async () => {
        try {
            setList(await client.getAwardPrograms(teamID));
            setFailed(false);
        } catch {
            setFailed(true);
        }
    }, [client, teamID]);

    useEffect(() => {
        load();
    }, [load]);

    // A list that is already up stays when a later read fails.
    if (!list) {
        return failed ? (
            <div className='RecognitionAdmin__notice'>
                <p>
                    <FormattedMessage
                        id='rr.awards.load_error'
                        defaultMessage="Couldn't load the awards."
                    />
                </p>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    onClick={load}
                >
                    <FormattedMessage
                        id='rr.admin.retry'
                        defaultMessage='Try again'
                    />
                </button>
            </div>
        ) : (
            <div
                className='RecognitionAdmin__skeleton'
                aria-hidden='true'
            >
                <span/>
                <span/>
                <span/>
            </div>
        );
    }

    const remember = () => {
        opener.current = document.activeElement as HTMLElement | null;
    };
    const openModal = (program: AwardProgram | null) => {
        remember();
        setModal({...CLOSED_MODAL, show: true, program, draft: draftFromProgram(program)});
    };
    const change = (patch: Partial<AwardDraft>) => setModal((m) => ({...m, draft: {...m.draft, ...patch}, fieldErrors: {}, formError: ''}));

    const submit = async () => {
        const {program, draft} = modal;
        setModal((m) => ({...m, saving: true, fieldErrors: {}, formError: ''}));
        try {
            const input = inputFromDraft(draft, Boolean(program && !program.active));
            const saved = program ? await client.updateAwardProgram(teamID, program.id, input) : await client.createAwardProgram(teamID, input);
            setAnnouncement(intl.formatMessage({id: 'rr.awards.saved', defaultMessage: 'Saved {name}.'}, {name: saved.name, eul: objectParticle(saved.name)}));
            setModal((m) => ({...m, show: false}));
            load();
        } catch (err) {
            // A field the form does not show (the bonus of a team without points) is said above the buttons.
            const shown = (field: string) => (AWARD_FIELDS as string[]).includes(field) && (field !== 'bonus_points' || Boolean(list.points_enabled));
            if (err instanceof RecognitionApiError && err.body.field && shown(err.body.field)) {
                const {field, message} = err.body;
                setModal((m) => ({...m, saving: false, fieldErrors: {[field as string]: message}}));
                focusLater(fieldID(field as string));
                return;
            }
            const known = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' && err.body.message;
            setModal((m) => ({...m, saving: false, formError: known || intl.formatMessage({id: 'rr.awards.save_error', defaultMessage: "Couldn't save the award. Try again."})}));
        }
    };

    const committee = peopleField(
        modal.draft.committee,
        search,
        (update) => setModal((m) => ({...m, draft: {...m.draft, committee: update(m.draft.committee) ?? []}})),
        () => setModal((m) => ({...m, fieldErrors: {}, formError: ''})),
    );

    const row = (p: AwardProgram) => (
        <ProgramRow
            key={p.id}
            program={p}
            pointsEnabled={Boolean(list.points_enabled)}
            onEdit={() => openModal(p)}
            onEnd={() => {
                remember();
                setEnding(p);
            }}
        />
    );
    const active = list.programs.filter((p) => p.active);
    const ended = list.programs.filter((p) => !p.active);

    return (
        <section className='RecognitionAdmin__valuesTab'>
            {!list.channel_ready && (
                <p className='RecognitionAdmin__help RecognitionAdmin__valuesNotice'>
                    <FormattedMessage
                        id='rr.awards.no_channel'
                        defaultMessage='There is no recognition channel that can be used, so nothing is announced and no winner can be chosen. Choose one in Settings.'
                    />
                </p>
            )}
            <div className='RecognitionAdmin__valuesHeader'>
                <h2 className='RecognitionAdmin__sectionTitle'>
                    <FormattedMessage
                        id='rr.awards.heading'
                        defaultMessage='Awards'
                    />
                </h2>
                <button
                    id='rr-award-add'
                    type='button'
                    className='btn btn-primary RecognitionAdmin__addValue'
                    onClick={() => openModal(null)}
                >
                    <Icon name='plus'/>
                    <FormattedMessage
                        id='rr.awards.add'
                        defaultMessage='New award'
                    />
                </button>
            </div>
            <p
                className='sr-only'
                role='status'
                aria-live='polite'
            >{announcement}</p>
            {list.programs.length === 0 && (
                <p className='RecognitionAdmin__help'>
                    <FormattedMessage
                        id='rr.awards.empty'
                        defaultMessage='There are no awards yet. Make one and members can nominate each other.'
                    />
                </p>
            )}
            {active.length > 0 && <ul className='RecognitionAdmin__values'>{active.map(row)}</ul>}
            {ended.length > 0 && (
                <details className='RecognitionAdmin__left'>
                    <summary>
                        <FormattedMessage
                            id='rr.awards.ended'
                            defaultMessage='Ended awards ({count})'
                            values={{count: ended.length}}
                        />
                    </summary>
                    <ul className='RecognitionAdmin__values'>{ended.map(row)}</ul>
                </details>
            )}
            <AwardModal
                show={modal.show}
                program={modal.program}
                list={list}
                draft={modal.draft}
                onChange={change}
                committee={committee}
                saving={modal.saving}
                fieldErrors={modal.fieldErrors}
                formError={modal.formError}
                onSubmit={submit}
                onCancel={() => setModal((m) => (m.saving ? m : {...m, show: false}))}
                onExited={() => {
                    setModal(CLOSED_MODAL);
                    opener.current?.focus();
                }}
            />
            {ending && (
                <EndDialog
                    client={client}
                    teamID={teamID}
                    program={ending}
                    onClose={() => {
                        setEnding(null);
                        opener.current?.focus();
                    }}
                    onDone={() => {
                        setAnnouncement(intl.formatMessage({id: 'rr.awards.end_done', defaultMessage: 'Ended {name}.'}, {name: ending.name, eul: objectParticle(ending.name)}));
                        setEnding(null);
                        load();

                        // The row loses its buttons once the list is read again.
                        focusLater('rr-award-add');
                    }}
                />
            )}
        </section>
    );
};

export default AwardsTab;
