import React, {useEffect, useId, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import {useAnnouncer} from 'components/utils/announcer';
import {useKeepFocus} from 'components/utils/keep_focus';

import type {Badge} from 'types/badges';
import type {RecognitionCardState} from 'types/recognition';

import {CancelConfirm} from './cancel_confirm';

import BadgeImage from '../utils/badge_image';
import RenderEmoji from '../utils/emoji';

import './recognition_card.scss';

type Props = {
    state: RecognitionCardState;
    currentUserId: string;

    // cosign sits at the left of the footer; actions (edit, cancel) at the right before the time.
    cosign?: React.ReactNode;
    actions?: React.ReactNode;

    // below holds what follows the footer, such as an error line.
    below?: React.ReactNode;

    // onEdit and onCancel are the sender's controls, shown until viewer.editable_until.
    onEdit?: () => void;
    onCancel?: () => Promise<void>;

    // variant 'item' draws the card as a row of the recognition panel: no frame, and the time
    // moves to the context line, which sits above the headline.
    variant?: 'card' | 'item';
    context?: React.ReactNode;
};

// useBefore reports whether the time is still before deadline, and turns false when it passes.
function useBefore(deadline: number): boolean {
    const [before, setBefore] = useState(() => Date.now() < deadline);
    useEffect(() => {
        const left = deadline - Date.now();
        setBefore(left > 0);
        if (left <= 0) {
            return undefined;
        }
        const timer = setTimeout(() => setBefore(false), left);
        return () => clearTimeout(timer);
    }, [deadline]);
    return before;
}

// useHeadline says who recognized whom, for the person reading the card (contracts/ui.md).
function useHeadline(state: RecognitionCardState, currentUserId: string): string {
    const intl = useIntl();
    const name = (displayName: string) => intl.formatMessage({id: 'rr.card.name', defaultMessage: '{name}'}, {name: displayName});
    const sender = name(state.sender.display_name);
    const recipients = state.recipients.map((r) => name(r.display_name)).join(', ');
    if (state.award) {
        return intl.formatMessage({id: 'rr.card.headline_award', defaultMessage: '{award}: congratulations, {recipients}'}, {award: state.award.name, recipients});
    }
    if (state.visibility === 'public') {
        return intl.formatMessage({id: 'rr.card.headline_public', defaultMessage: '{sender} recognized {recipients}'}, {sender, recipients});
    }
    if (state.sender.id === currentUserId) {
        return intl.formatMessage({id: 'rr.card.headline_private_sent', defaultMessage: 'You sent {recipients} a thank-you message'}, {recipients});
    }
    return intl.formatMessage({id: 'rr.card.headline_private_received', defaultMessage: '{sender} sent you a thank-you message'}, {sender});
}

// PointsChip shows the points each recipient got, like the other chips and without an accent
// color, so that the points do not take over the recognition (contracts/ui.md §3).
function PointsChip({points, each}: {points: number; each: boolean}) {
    const intl = useIntl();
    const n = intl.formatNumber(points);
    const text = each ? intl.formatMessage({id: 'rr.card.points_each', defaultMessage: '+{points}P each'}, {points: n}) : intl.formatMessage({id: 'rr.card.points_one', defaultMessage: '+{points}P'}, {points: n});
    const label = each ? intl.formatMessage({id: 'rr.card.points_each_label', defaultMessage: '{points} points each'}, {points: n}) : intl.formatMessage({id: 'rr.card.points_one_label', defaultMessage: '{points} points'}, {points: n});
    return (
        <li className='RecognitionCard__chip'>
            <span aria-hidden='true'>{text}</span>
            <span className='sr-only'>{label}</span>
        </li>
    );
}

// CardView draws a recognition. It holds no state; the container fetches and the footer
// controls act.
export function CardView({state, currentUserId, cosign, actions, below, onEdit, onCancel, variant = 'card', context}: Props) {
    const root = useRef<HTMLElement>(null);
    useKeepFocus(root);
    const intl = useIntl();
    const headline = useHeadline(state, currentUserId);

    // An award card has no recognition points; its paid bonus takes the chip (024 contracts/ui.md §8).
    const points = state.recipients[0]?.points ?? (state.award?.bonus_points || null);
    const hasChips = state.values.length > 0 || state.badge !== null || points !== null;
    const editable = useBefore(state.viewer.editable_until) && state.sender.id === currentUserId && Boolean(onEdit && onCancel);

    // When the time to edit ends the two buttons go away. That is said, since nothing else
    // tells someone who does not see the card; the focus is kept by useKeepFocus.
    const [said, announce] = useAnnouncer();
    const wasEditable = useRef(editable);
    useEffect(() => {
        if (wasEditable.current && !editable) {
            announce(intl.formatMessage({id: 'rr.card.edit_ended', defaultMessage: 'The 15 minutes to edit or cancel have passed.'}));
        }
        wasEditable.current = editable;
    }, [editable, announce, intl]);

    // The two buttons are the same on every card; each points at its card's headline.
    const headlineID = useId();
    const [confirming, setConfirming] = useState(false);
    const cancelButton = useRef<HTMLButtonElement>(null);
    const returnFocus = useRef(false);

    useEffect(() => {
        if (!confirming && returnFocus.current) {
            returnFocus.current = false;
            cancelButton.current?.focus();
        }
    }, [confirming]);

    const senderControls = editable && (
        <>
            <button
                type='button'
                className='RecognitionCard__textButton'
                aria-describedby={headlineID}
                onClick={onEdit}
            >
                {intl.formatMessage({id: 'rr.card.edit', defaultMessage: 'Edit'})}
            </button>
            <button
                ref={cancelButton}
                type='button'
                className='RecognitionCard__textButton'
                aria-describedby={headlineID}
                onClick={() => setConfirming(true)}
            >
                {intl.formatMessage({id: 'rr.card.cancel', defaultMessage: 'Cancel'})}
            </button>
        </>
    );
    return (
        <article
            ref={root}
            className={variant === 'item' ? 'RecognitionCard RecognitionCard--item' : 'RecognitionCard'}
            aria-label={headline}
        >
            {context && <div className='RecognitionCard__context'>{context}</div>}
            <div className='RecognitionCard__headline'>
                <i
                    className='icon icon-star-outline'
                    aria-hidden='true'
                />
                <span id={headlineID}>{headline}</span>
            </div>
            <p className='RecognitionCard__message'>{state.message}</p>
            {hasChips && (
                <ul className='RecognitionCard__chips'>
                    {state.values.map((v) => (
                        <li
                            key={v.id}
                            className='RecognitionCard__chip'
                        >
                            {v.emoji && <RenderEmoji emojiName={v.emoji}/>}
                            {v.name}
                        </li>
                    ))}
                    {state.badge && (
                        <li className='RecognitionCard__chip'>
                            <BadgeImage
                                badge={state.badge as unknown as Badge}
                                size={16}
                            />
                            <span className='sr-only'>{intl.formatMessage({id: 'rr.card.badge_label', defaultMessage: 'Badge'})}</span>
                            {state.badge.name}
                        </li>
                    )}
                    {points !== null && (
                        <PointsChip
                            points={points}
                            each={state.recipients.length > 1}
                        />
                    )}
                </ul>
            )}
            {state.source_post_link && (
                <a
                    className='RecognitionCard__source'
                    href={state.source_post_link}
                >
                    {intl.formatMessage({id: 'rr.card.source', defaultMessage: 'View original message'})}
                </a>
            )}
            {editable && confirming && onCancel ? (
                <CancelConfirm
                    onCancel={onCancel}
                    onKeep={() => {
                        returnFocus.current = true;
                        setConfirming(false);
                    }}
                />
            ) : (
                <div className='RecognitionCard__footer'>
                    <div className='RecognitionCard__cosign'>{cosign}</div>
                    <div className='RecognitionCard__actions'>
                        {actions}
                        {senderControls}
                        {variant !== 'item' && (
                            <time
                                className='RecognitionCard__time'
                                dateTime={new Date(state.created_at).toISOString()}
                            >
                                {intl.formatTime(state.created_at, {hour: '2-digit', minute: '2-digit'})}
                            </time>
                        )}
                    </div>
                </div>
            )}
            {below}
            {state.sender.id === currentUserId && Boolean(onEdit && onCancel) && said}
        </article>
    );
}
