import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import type {Reward, RewardList} from 'types/recognition';

import Icon from './icons';
import RewardModal, {draftFromReward, rewardImageTooLarge, rewardInputFromDraft} from './reward_modal';
import type {RewardDraft, RewardFieldErrors} from './reward_modal';
import {focusLater} from './settings_tab';
import {objectParticle} from './values_tab';

type ListProps = {
    items: Reward[];
    pointsEnabled: boolean;

    // announcement is read out by screen readers after a change.
    announcement: string;
    onAdd: () => void;
    onEdit: (reward: Reward) => void;
    renderEmoji: (name: string) => React.ReactNode;
};

// RewardThumb shows the item's image, else its emoji, else a gift.
export const RewardThumb = ({reward, renderEmoji}: {reward: Reward; renderEmoji: (name: string) => React.ReactNode}) => {
    let inner: React.ReactNode;
    if (reward.image_url) {
        inner = (
            <img
                src={reward.image_url}
                alt=''
                width={40}
                height={40}
                loading='lazy'
            />
        );
    } else if (reward.emoji) {
        inner = renderEmoji(reward.emoji);
    } else {
        inner = (
            <span className='RecognitionAdmin__rewardGift'>
                <Icon name='gift'/>
            </span>
        );
    }
    return <span className='RecognitionAdmin__rewardThumb'>{inner}</span>;
};

const LIMIT_LABELS = {
    month: {id: 'rr.rewards.limit_month', defaultMessage: '{count} per month'},
    quarter: {id: 'rr.rewards.limit_quarter', defaultMessage: '{count} per quarter'},
    year: {id: 'rr.rewards.limit_year', defaultMessage: '{count} per year'},
};

// RewardsList shows the team's reward items. It holds no data of its own.
export const RewardsList = (props: ListProps) => {
    const intl = useIntl();
    const active = props.items.filter((r) => r.active);
    const hidden = props.items.filter((r) => !r.active);

    const row = (r: Reward) => (
        <li
            key={r.id}
            className={r.active ? 'RecognitionAdmin__value' : 'RecognitionAdmin__value is-inactive'}
        >
            <RewardThumb
                reward={r}
                renderEmoji={props.renderEmoji}
            />
            <div className='RecognitionAdmin__valueText'>
                <span className='RecognitionAdmin__valueName'>{r.name}</span>
                <span className='RecognitionAdmin__rewardFacts'>
                    <span className='RecognitionAdmin__rewardPrice'>
                        <FormattedMessage
                            id='rr.rewards.price'
                            defaultMessage='{price}P'
                            values={{price: intl.formatNumber(r.price)}}
                        />
                    </span>
                    <span>
                        {r.stock === null ? (
                            <FormattedMessage
                                id='rr.rewards.stock_unlimited'
                                defaultMessage='Unlimited'
                            />
                        ) : (
                            <FormattedMessage
                                id='rr.rewards.stock_left'
                                defaultMessage='{count} left'
                                values={{count: intl.formatNumber(r.stock)}}
                            />
                        )}
                    </span>
                    <span>
                        {r.limit_period && r.limit_count !== null ? (
                            <FormattedMessage
                                {...LIMIT_LABELS[r.limit_period]}
                                values={{count: r.limit_count}}
                            />
                        ) : (
                            <FormattedMessage
                                id='rr.rewards.limit_none'
                                defaultMessage='No limit'
                            />
                        )}
                    </span>
                </span>
            </div>
            <div className='RecognitionAdmin__valueActions'>
                <button
                    type='button'
                    className='btn btn-tertiary btn-sm'
                    aria-label={intl.formatMessage({id: 'rr.rewards.edit_label', defaultMessage: 'Edit {name}'}, {name: r.name})}
                    onClick={() => props.onEdit(r)}
                >
                    <FormattedMessage
                        id='rr.rewards.edit'
                        defaultMessage='Edit'
                    />
                </button>
            </div>
        </li>
    );

    return (
        <section className='RecognitionAdmin__valuesTab'>
            {!props.pointsEnabled && (
                <p className='RecognitionAdmin__help RecognitionAdmin__valuesNotice'>
                    <FormattedMessage
                        id='rr.rewards.points_off'
                        defaultMessage="Points are off, so members can't request rewards yet."
                    />
                </p>
            )}
            <div className='RecognitionAdmin__valuesHeader'>
                <h2 className='RecognitionAdmin__sectionTitle'>
                    <FormattedMessage
                        id='rr.rewards.heading'
                        defaultMessage='Rewards'
                    />
                </h2>
                <button
                    type='button'
                    className='btn btn-primary RecognitionAdmin__addValue'
                    onClick={props.onAdd}
                >
                    <Icon name='plus'/>
                    <FormattedMessage
                        id='rr.rewards.add'
                        defaultMessage='Add reward'
                    />
                </button>
            </div>
            <p
                className='sr-only'
                role='status'
                aria-live='polite'
            >{props.announcement}</p>
            {props.items.length === 0 ? (
                <p className='RecognitionAdmin__help'>
                    <FormattedMessage
                        id='rr.rewards.empty'
                        defaultMessage='There are no rewards yet. Add rewards that members can get with their points.'
                    />
                </p>
            ) : (
                <>
                    {active.length > 0 && <ul className='RecognitionAdmin__values'>{active.map(row)}</ul>}
                    {hidden.length > 0 && (
                        <details className='RecognitionAdmin__left'>
                            <summary>
                                <FormattedMessage
                                    id='rr.rewards.hidden'
                                    defaultMessage='Hidden rewards ({count})'
                                    values={{count: hidden.length}}
                                />
                            </summary>
                            <ul className='RecognitionAdmin__values'>{hidden.map(row)}</ul>
                        </details>
                    )}
                </>
            )}
        </section>
    );
};

type TabProps = {
    client: Client;
    teamID: string;
    pointsEnabled: boolean;
    renderEmoji: (name: string) => React.ReactNode;
    emojiExists: (name: string) => boolean;
};

type ModalState = {
    show: boolean;
    reward: Reward | null;
    draft: RewardDraft;
    saving: boolean;
    fieldErrors: RewardFieldErrors;
    formError: string;
    imageBusy: boolean;
    imageError: string;
};

const CLOSED_MODAL: ModalState = {
    show: false,
    reward: null,
    draft: draftFromReward(null),
    saving: false,
    fieldErrors: {},
    formError: '',
    imageBusy: false,
    imageError: '',
};

// RewardsTab loads the team's whole catalog for its managers and saves changes to it.
const RewardsTab = ({client, teamID, pointsEnabled, renderEmoji, emojiExists}: TabProps) => {
    const intl = useIntl();
    const [list, setList] = useState<RewardList | null>(null);
    const [loadState, setLoadState] = useState<'loading' | 'error' | 'ready'>('loading');
    const [announcement, setAnnouncement] = useState('');
    const [modal, setModal] = useState<ModalState>(CLOSED_MODAL);
    const opener = useRef<HTMLElement | null>(null);

    const failed = intl.formatMessage({id: 'rr.rewards.change_error', defaultMessage: "Couldn't save the change. Try again."});

    const load = useCallback(async () => {
        try {
            setList(await client.getRewards(teamID, true));
            setLoadState('ready');
        } catch {
            setLoadState('error');
        }
    }, [client, teamID]);

    useEffect(() => {
        setLoadState('loading');
        load();
    }, [load]);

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
            <div
                className='RecognitionAdmin__skeleton'
                aria-busy='true'
                aria-hidden='true'
            >
                <span/>
                <span/>
                <span/>
            </div>
        );
    }

    const openModal = (reward: Reward | null) => {
        opener.current = document.activeElement as HTMLElement | null;
        setModal({...CLOSED_MODAL, show: true, reward, draft: draftFromReward(reward)});
    };

    const closeModal = () => setModal((m) => ({...m, show: false}));

    const saveFailed = (err: unknown) => {
        if (err instanceof RecognitionApiError && err.body.field) {
            const field = err.body.field as keyof RewardFieldErrors;
            setModal((m) => ({...m, saving: false, fieldErrors: {[field]: err.body.message}}));
            focusLater(`rr-reward-${field}`);
            return;
        }
        const message = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body.message : failed;
        setModal((m) => ({...m, saving: false, formError: message}));
    };

    const onSubmit = async () => {
        const {draft, reward} = modal;
        setModal((m) => ({...m, saving: true, fieldErrors: {}, formError: ''}));
        const input = rewardInputFromDraft(draft);
        try {
            if (reward) {
                const saved = await client.updateReward(teamID, reward.id, input);
                setAnnouncement(intl.formatMessage({id: 'rr.rewards.result.saved', defaultMessage: 'Saved {name}.'}, {name: saved.name, eul: objectParticle(saved.name)}));
                closeModal();
            } else {
                // A new item stays open so its image can be uploaded (contracts/ui.md §3).
                const added = await client.createReward(teamID, input);
                setAnnouncement(intl.formatMessage({id: 'rr.rewards.result.added', defaultMessage: 'Added {name}. You can upload an image now.'}, {name: added.name, eul: objectParticle(added.name)}));
                setModal((m) => ({...m, saving: false, reward: added, draft: draftFromReward(added)}));
            }
            load();
        } catch (err) {
            saveFailed(err);
        }
    };

    const imageFailed = (err: unknown) => {
        const message = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body.message : failed;
        setModal((m) => ({...m, imageBusy: false, imageError: message}));
    };

    const onPickImage = async (file: File) => {
        const reward = modal.reward;
        if (!reward) {
            return;
        }
        if (rewardImageTooLarge(file)) {
            setModal((m) => ({...m, imageError: intl.formatMessage({id: 'rr.rewards.form.image_too_large', defaultMessage: 'Images can be up to 1 MB.'})}));
            return;
        }
        setModal((m) => ({...m, imageBusy: true, imageError: ''}));
        try {
            const {image_url: imageURL} = await client.uploadRewardImage(teamID, reward.id, file);
            setModal((m) => ({...m, imageBusy: false, reward: m.reward && {...m.reward, image_url: imageURL}}));
            load();
        } catch (err) {
            imageFailed(err);
        }
    };

    const onDeleteImage = async () => {
        const reward = modal.reward;
        if (!reward) {
            return;
        }
        setModal((m) => ({...m, imageBusy: true, imageError: ''}));
        try {
            await client.deleteRewardImage(teamID, reward.id);
            setModal((m) => ({...m, imageBusy: false, reward: m.reward && {...m.reward, image_url: null}}));
            load();
        } catch (err) {
            imageFailed(err);
        }
    };

    return (
        <>
            <RewardsList
                items={list.items}
                pointsEnabled={pointsEnabled}
                announcement={announcement}
                onAdd={() => openModal(null)}
                onEdit={openModal}
                renderEmoji={renderEmoji}
            />
            <RewardModal
                show={modal.show}
                mode={modal.reward ? 'edit' : 'add'}
                draft={modal.draft}
                onChange={(draft) => setModal((m) => ({...m, draft, fieldErrors: {}, formError: ''}))}
                saving={modal.saving}
                fieldErrors={modal.fieldErrors}
                formError={modal.formError}
                krwValue={list.krw_value}
                imageURL={modal.reward?.image_url ?? null}
                imageBusy={modal.imageBusy}
                imageError={modal.imageError}
                emojiFound={emojiExists(modal.draft.emoji)}
                renderEmoji={renderEmoji}
                onPickImage={onPickImage}
                onDeleteImage={onDeleteImage}
                onSubmit={onSubmit}
                onCancel={closeModal}
                onExited={() => {
                    setModal(CLOSED_MODAL);
                    opener.current?.focus();
                }}
            />
        </>
    );
};

export default RewardsTab;
