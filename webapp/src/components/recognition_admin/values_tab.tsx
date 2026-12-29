import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';
import {useSelector} from 'react-redux';

import {getEmojiMap} from 'selectors';

import {Held, Notice} from 'components/utils/announcer';
import {Clamped} from 'components/utils/clamped';
import RenderEmoji from 'components/utils/emoji';

import type {CompanyValue, CompanyValueList} from 'types/recognition';

import {VALUE_EXAMPLES, planExampleAdds} from './examples';
import Icon from './icons';
import {focusLater} from './settings_tab';
import Skeleton from './skeleton';
import ValueModal from './value_modal';
import type {ValueDraft, ValueFieldErrors} from './value_modal';
import {moveValue} from './value_order';
import type {MoveDirection} from './value_order';

// Korean particles depend on whether the word ends in a final consonant. Names in other
// scripts get both forms.
function hasFinalConsonant(word: string): boolean | null {
    const code = word.trim().charCodeAt(word.trim().length - 1);
    if (code < 0xAC00 || code > 0xD7A3) {
        return null;
    }
    return (code - 0xAC00) % 28 !== 0;
}

export function objectParticle(word: string): string {
    const final = hasFinalConsonant(word);
    if (final === null) {
        return '을(를)';
    }
    return final ? '을' : '를';
}

export function topicParticle(word: string): string {
    const final = hasFinalConsonant(word);
    if (final === null) {
        return '은(는)';
    }
    return final ? '은' : '는';
}

export type ResolvedExample = {
    key: string;
    emoji: string;
    name: string;
    description: string;
};

type ListProps = {

    // canManage shows the admin controls; members only read the active values.
    canManage: boolean;
    values: CompanyValue[];
    activeCount: number;
    activeLimit: number;
    examples: ResolvedExample[];
    busy: boolean;

    // announcement is read out by screen readers after a change, such as a move.
    announcement: string;

    // notice is shown under the heading, such as skipped examples or a failed change.
    notice: string;
    onAdd: () => void;
    onEdit: (value: CompanyValue) => void;
    onMove: (value: CompanyValue, direction: MoveDirection) => void;
    onAddExample: (example: ResolvedExample) => void;
    onAddAllExamples: () => void;
    renderEmoji: (name: string) => React.ReactNode;
};

export const moveButtonID = (valueID: string, direction: MoveDirection) => `rr-value-${valueID}-${direction}`;

// ValuesList shows a team's company values. It holds no data of its own.
export const ValuesList = (props: ListProps) => {
    const intl = useIntl();
    const atLimit = props.activeCount >= props.activeLimit;

    const addButton = (
        <button
            type='button'
            className='btn btn-primary RecognitionAdmin__addValue'
            disabled={atLimit || props.busy}
            onClick={props.onAdd}
        >
            <Icon name='plus'/>
            <FormattedMessage
                id='rr.values.add'
                defaultMessage='Add value'
            />
        </button>
    );

    if (!props.canManage) {
        return (
            <section className='RecognitionAdmin__valuesTab'>
                <div className='RecognitionAdmin__valuesHeader'>
                    <h2 className='RecognitionAdmin__sectionTitle'>
                        <FormattedMessage
                            id='rr.values.heading'
                            defaultMessage='Company values'
                        />
                    </h2>
                </div>
                {props.values.length === 0 ? (
                    <p className='RecognitionAdmin__help'>
                        <FormattedMessage
                            id='rr.values.empty_member'
                            defaultMessage='There are no company values yet.'
                        />
                    </p>
                ) : (
                    <ul className='RecognitionAdmin__values'>
                        {props.values.map((v) => (
                            <li
                                key={v.id}
                                className='RecognitionAdmin__value'
                            >
                                <span className='RecognitionAdmin__valueEmoji'>{v.emoji && props.renderEmoji(v.emoji)}</span>
                                <div className='RecognitionAdmin__valueText'>
                                    <span className='RecognitionAdmin__valueName'>{v.name}</span>
                                    {v.description && (
                                        <Clamped
                                            text={v.description}
                                            about={v.name}
                                            className='RecognitionAdmin__valueDescription'
                                        />
                                    )}
                                </div>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        );
    }

    let body: React.ReactNode;
    if (props.values.length === 0) {
        body = (
            <div className='RecognitionAdmin__empty'>
                <p>
                    <FormattedMessage
                        id='rr.values.empty_admin'
                        defaultMessage='There are no company values yet. Start from an example or add your own.'
                    />
                </p>
                <ul className='RecognitionAdmin__values'>
                    {props.examples.map((e) => (
                        <li
                            key={e.key}
                            className='RecognitionAdmin__value'
                        >
                            <span className='RecognitionAdmin__valueEmoji'>{props.renderEmoji(e.emoji)}</span>
                            <div className='RecognitionAdmin__valueText'>
                                <span className='RecognitionAdmin__valueName'>{e.name}</span>
                                <Clamped
                                    text={e.description}
                                    about={e.name}
                                    className='RecognitionAdmin__valueDescription'
                                />
                            </div>
                            <div className='RecognitionAdmin__valueActions'>
                                <button
                                    type='button'
                                    className='btn btn-tertiary btn-sm'
                                    disabled={props.busy}
                                    aria-label={intl.formatMessage({id: 'rr.values.example.add_one', defaultMessage: 'Add example {name}'}, {name: e.name})}
                                    onClick={() => props.onAddExample(e)}
                                >
                                    <FormattedMessage
                                        id='rr.values.example.add'
                                        defaultMessage='Add'
                                    />
                                </button>
                            </div>
                        </li>
                    ))}
                </ul>
                <div className='RecognitionAdmin__actions RecognitionAdmin__actions--start'>
                    <button
                        type='button'
                        className='btn btn-primary'
                        disabled={props.busy}
                        onClick={props.onAddAllExamples}
                    >
                        <FormattedMessage
                            id='rr.values.example.add_all'
                            defaultMessage='Add all examples'
                        />
                    </button>
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        disabled={props.busy}
                        onClick={props.onAdd}
                    >
                        <Icon name='plus'/>
                        <FormattedMessage
                            id='rr.values.add_own'
                            defaultMessage='Add your own'
                        />
                    </button>
                </div>
            </div>
        );
    } else {
        const last = props.values.length - 1;
        body = (
            <ul className='RecognitionAdmin__values'>
                {props.values.map((v, i) => {
                    const names = {name: v.name, eul: objectParticle(v.name)};
                    return (
                        <li
                            key={v.id}
                            className={v.active ? 'RecognitionAdmin__value' : 'RecognitionAdmin__value is-inactive'}
                        >
                            <span className='RecognitionAdmin__valueEmoji'>{v.emoji && props.renderEmoji(v.emoji)}</span>
                            <div className='RecognitionAdmin__valueText'>
                                <span className='RecognitionAdmin__valueName'>{v.name}</span>
                                {v.description && (
                                    <Clamped
                                        text={v.description}
                                        about={v.name}
                                        className='RecognitionAdmin__valueDescription'
                                    />
                                )}
                            </div>
                            <div className='RecognitionAdmin__valueActions'>
                                <span className='RecognitionAdmin__valueState'>
                                    {v.active ? (
                                        <FormattedMessage
                                            id='rr.values.state.active'
                                            defaultMessage='Active'
                                        />
                                    ) : (
                                        <FormattedMessage
                                            id='rr.values.state.inactive'
                                            defaultMessage='Not in use'
                                        />
                                    )}
                                </span>
                                <button
                                    id={moveButtonID(v.id, 'up')}
                                    type='button'
                                    className='RecognitionAdmin__iconButton'
                                    disabled={i === 0 || props.busy}
                                    aria-label={intl.formatMessage({id: 'rr.values.move_up', defaultMessage: 'Move {name} up'}, names)}
                                    onClick={() => props.onMove(v, 'up')}
                                >
                                    <Icon name='chevronUp'/>
                                </button>
                                <button
                                    id={moveButtonID(v.id, 'down')}
                                    type='button'
                                    className='RecognitionAdmin__iconButton'
                                    disabled={i === last || props.busy}
                                    aria-label={intl.formatMessage({id: 'rr.values.move_down', defaultMessage: 'Move {name} down'}, names)}
                                    onClick={() => props.onMove(v, 'down')}
                                >
                                    <Icon name='chevronDown'/>
                                </button>
                                <button
                                    type='button'
                                    className='RecognitionAdmin__iconButton'
                                    aria-label={intl.formatMessage({id: 'rr.values.edit', defaultMessage: 'Edit {name}'}, names)}
                                    onClick={() => props.onEdit(v)}
                                >
                                    <Icon name='pencil'/>
                                </button>
                            </div>
                        </li>
                    );
                })}
            </ul>
        );
    }

    return (
        <section className='RecognitionAdmin__valuesTab'>
            <div className='RecognitionAdmin__valuesHeader'>
                <h2 className='RecognitionAdmin__sectionTitle'>
                    <FormattedMessage
                        id='rr.values.heading'
                        defaultMessage='Company values'
                    />
                </h2>
                <span className='RecognitionAdmin__count'>
                    <FormattedMessage
                        id='rr.values.active_count'
                        defaultMessage='Active {count}/{limit}'
                        values={{count: props.activeCount, limit: props.activeLimit}}
                    />
                </span>
                {props.values.length > 0 && addButton}
            </div>
            {atLimit && (
                <p className='RecognitionAdmin__help'>
                    <FormattedMessage
                        id='rr.values.limit_reached'
                        defaultMessage='You can have up to {limit} active values.'
                        values={{limit: props.activeLimit}}
                    />
                </p>
            )}
            <Notice
                text={props.notice ?? ''}
                className='RecognitionAdmin__help RecognitionAdmin__valuesNotice'
            />
            {body}
            <p
                className='sr-only'
                aria-live='polite'
            ><Held text={props.announcement}/></p>
        </section>
    );
};

const emojiRenderer = (name: string) => (
    <RenderEmoji
        emojiName={name}
        size={20}
    />
);

type TabProps = {
    client: Client;
    teamID: string;
    canManage: boolean;
};

type LoadState = 'loading' | 'error' | 'ready';

type ModalState = {
    show: boolean;
    mode: 'add' | 'edit';

    // value is the value being edited.
    value: CompanyValue | null;
    draft: ValueDraft;
    saving: boolean;
    fieldErrors: ValueFieldErrors;
    formError: string;
    existing: Pick<CompanyValue, 'id' | 'name' | 'active'> | null;
};

const CLOSED_MODAL: ModalState = {
    show: false,
    mode: 'add',
    value: null,
    draft: {name: '', description: '', emoji: '', active: true},
    saving: false,
    fieldErrors: {},
    formError: '',
    existing: null,
};

// ValuesTab loads a team's values and saves changes to them.
const ValuesTab = ({client, teamID, canManage}: TabProps) => {
    const intl = useIntl();
    const [list, setList] = useState<CompanyValueList | null>(null);
    const [loadState, setLoadState] = useState<LoadState>('loading');
    const [busy, setBusy] = useState(false);
    const [announcement, setAnnouncement] = useState('');
    const [notice, setNotice] = useState('');
    const [modal, setModal] = useState<ModalState>(CLOSED_MODAL);
    const opener = useRef<HTMLElement | null>(null);
    const emojiMap = useSelector(getEmojiMap);

    const failed = intl.formatMessage({id: 'rr.values.change_error', defaultMessage: "Couldn't save the change. Try again."});

    const load = useCallback(async () => {
        try {
            setList(await client.getCompanyValues(teamID, canManage));
            setLoadState('ready');
        } catch {
            setLoadState('error');
        }
    }, [client, teamID, canManage]);

    useEffect(() => {
        setLoadState('loading');
        load();
    }, [load]);

    const examples = useMemo<ResolvedExample[]>(() => VALUE_EXAMPLES.map((e) => ({
        key: e.key,
        emoji: e.emoji,
        name: intl.formatMessage(e.name),
        description: intl.formatMessage(e.description),
    })), [intl]);

    if (loadState !== 'ready' || !list) {
        if (loadState === 'error') {
            return (
                <div className='RecognitionAdmin__notice'>
                    <p role='alert'>
                        <FormattedMessage
                            id='rr.admin.load_error'
                            defaultMessage="Couldn't load the recognition settings."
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
            );
        }
        return (
            <Skeleton/>
        );
    }

    const onMove = async (v: CompanyValue, direction: MoveDirection) => {
        const ids = moveValue(list.values.map((x) => x.id), v.id, direction);
        if (!ids) {
            return;
        }
        setBusy(true);
        setNotice('');
        try {
            const next = await client.reorderCompanyValues(teamID, ids);
            setList(next);
            const position = next.values.findIndex((x) => x.id === v.id);
            setAnnouncement(intl.formatMessage(
                {id: 'rr.values.moved', defaultMessage: 'Moved {name} to position {position}'},
                {name: v.name, eul: objectParticle(v.name), position: position + 1},
            ));

            // Keep focus on the button that was pressed, or on its pair at either end.
            const atEnd = direction === 'up' ? position === 0 : position === next.values.length - 1;
            const opposite: MoveDirection = direction === 'up' ? 'down' : 'up';
            const target = atEnd ? opposite : direction;
            window.requestAnimationFrame(() => document.getElementById(moveButtonID(v.id, target))?.focus());
        } catch (err) {
            if (err instanceof RecognitionApiError && err.body.id === 'rr.values.order_mismatch') {
                setNotice(intl.formatMessage({id: 'rr.values.order_reloaded', defaultMessage: 'The list changed elsewhere, so it was loaded again.'}));
                await load();
            } else {
                setNotice(failed);
            }
        } finally {
            setBusy(false);
        }
    };

    const addExamples = async (chosen: ResolvedExample[]) => {
        const plan = planExampleAdds(chosen, list.values.map((v) => v.name));
        const skipped = plan.skipped.map((e) => e.name);
        const notices: string[] = [];
        let added = 0;
        setBusy(true);
        setNotice('');
        try {
            for (const e of plan.add) {
                try {
                    // eslint-disable-next-line no-await-in-loop
                    await client.addCompanyValue({team_id: teamID, name: e.name, description: e.description, emoji: e.emoji});
                    added++;
                } catch (err) {
                    if (err instanceof RecognitionApiError && err.body.id === 'rr.values.name_taken') {
                        skipped.push(e.name);
                        continue;
                    }
                    throw err;
                }
            }
        } catch (err) {
            notices.push(err instanceof RecognitionApiError ? err.body.message : failed);
        }
        if (skipped.length > 0) {
            const names = skipped.join(', ');
            notices.unshift(intl.formatMessage(
                {id: 'rr.values.example.skipped', defaultMessage: 'Skipped {names}: already in the list.'},
                {names, eun: topicParticle(names)},
            ));
        }
        setNotice(notices.join(' '));
        if (added > 0) {
            setAnnouncement(intl.formatMessage({id: 'rr.values.example.added', defaultMessage: 'Added {count} examples.'}, {count: added}));
        }
        await load();
        setBusy(false);
    };

    const openModal = (value: CompanyValue | null) => {
        opener.current = document.activeElement as HTMLElement | null;
        setModal({
            ...CLOSED_MODAL,
            show: true,
            mode: value ? 'edit' : 'add',
            value,
            draft: value ? {name: value.name, description: value.description, emoji: value.emoji, active: value.active} : CLOSED_MODAL.draft,
        });
    };

    const closeModal = () => setModal((m) => ({...m, show: false}));

    const finish = (id: string, defaultMessage: string, name: string) => {
        setAnnouncement(intl.formatMessage({id, defaultMessage}, {name, eul: objectParticle(name)}));
        closeModal();
        load();
    };

    const modalFailed = (err: unknown) => {
        if (err instanceof RecognitionApiError && err.body.field) {
            const field = err.body.field as keyof ValueFieldErrors;
            setModal((m) => ({...m, saving: false, fieldErrors: {[field]: err.body.message}, existing: typeof err.body.existing_value === 'object' ? err.body.existing_value : null}));
            focusLater(`rr-value-${field}`);
            return;
        }
        const message = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body.message : failed;
        setModal((m) => ({...m, saving: false, formError: message}));
    };

    const onSubmitModal = async () => {
        const {draft, value} = modal;
        setModal((m) => ({...m, saving: true, fieldErrors: {}, formError: '', existing: null}));
        try {
            if (value) {
                const saved = await client.updateCompanyValue(value.id, {
                    name: draft.name,
                    description: draft.description,
                    emoji: draft.emoji,
                    active: draft.active,
                });
                finish('rr.values.result.saved', 'Saved {name}', saved.name);
            } else {
                const added = await client.addCompanyValue({team_id: teamID, name: draft.name, description: draft.description, emoji: draft.emoji});
                finish('rr.values.result.added', 'Added {name}', added.name);
            }
        } catch (err) {
            modalFailed(err);
        }
    };

    const onReactivate = async () => {
        if (!modal.existing) {
            return;
        }
        setModal((m) => ({...m, saving: true, formError: ''}));
        try {
            const used = await client.updateCompanyValue(modal.existing.id, {active: true});
            finish('rr.values.result.reactivated', 'Using {name} again', used.name);
        } catch (err) {
            modalFailed(err);
        }
    };

    return (
        <>
            <ValuesList
                canManage={canManage}
                values={list.values}
                activeCount={list.active_count}
                activeLimit={list.active_limit}
                examples={examples}
                busy={busy}
                announcement={announcement}
                notice={notice}
                onAdd={() => openModal(null)}
                onEdit={openModal}
                onMove={onMove}
                onAddExample={(e) => addExamples([e])}
                onAddAllExamples={() => addExamples(examples)}
                renderEmoji={emojiRenderer}
            />
            <ValueModal
                show={modal.show}
                mode={modal.mode}
                draft={modal.draft}
                onChange={(draft) => setModal((m) => ({...m, draft, fieldErrors: {}, formError: '', existing: null}))}
                saving={modal.saving}
                fieldErrors={modal.fieldErrors}
                formError={modal.formError}
                existing={modal.existing}
                emojiFound={emojiMap.has(modal.draft.emoji)}
                renderEmoji={emojiRenderer}
                onSubmit={onSubmitModal}
                onReactivate={onReactivate}
                onCancel={closeModal}
                onExited={() => {
                    setModal(CLOSED_MODAL);
                    opener.current?.focus();
                }}
            />
        </>
    );
};

export default ValuesTab;
