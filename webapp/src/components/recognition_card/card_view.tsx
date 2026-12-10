import React from 'react';
import {useIntl} from 'react-intl';

import type {Badge} from 'types/badges';
import type {RecognitionCardState} from 'types/recognition';

import BadgeImage from '../utils/badge_image';
import RenderEmoji from '../utils/emoji';

import './recognition_card.scss';

type Props = {
    state: RecognitionCardState;
    currentUserId: string;

    // cosign sits at the left of the footer; actions (edit, cancel) at the right before the time.
    cosign?: React.ReactNode;
    actions?: React.ReactNode;

    // below holds what replaces or follows the footer, such as the cancel confirmation or an error.
    below?: React.ReactNode;
};

// useHeadline says who recognized whom, for the person reading the card (contracts/ui.md).
function useHeadline(state: RecognitionCardState, currentUserId: string): string {
    const intl = useIntl();
    const name = (displayName: string) => intl.formatMessage({id: 'rr.card.name', defaultMessage: '{name}'}, {name: displayName});
    const sender = name(state.sender.display_name);
    const recipients = state.recipients.map((r) => name(r.display_name)).join(', ');
    if (state.visibility === 'public') {
        return intl.formatMessage({id: 'rr.card.headline_public', defaultMessage: '{sender} recognized {recipients}'}, {sender, recipients});
    }
    if (state.sender.id === currentUserId) {
        return intl.formatMessage({id: 'rr.card.headline_private_sent', defaultMessage: 'You sent {recipients} a thank-you message'}, {recipients});
    }
    return intl.formatMessage({id: 'rr.card.headline_private_received', defaultMessage: '{sender} sent you a thank-you message'}, {sender});
}

// CardView draws a recognition. It holds no state; the container fetches and the footer
// controls act.
export function CardView({state, currentUserId, cosign, actions, below}: Props) {
    const intl = useIntl();
    const headline = useHeadline(state, currentUserId);
    const hasChips = state.values.length > 0 || state.badge !== null;
    return (
        <article
            className='RecognitionCard'
            aria-label={headline}
        >
            <div className='RecognitionCard__headline'>
                <i
                    className='icon icon-star-outline'
                    aria-hidden='true'
                />
                <span>{headline}</span>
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
            <div className='RecognitionCard__footer'>
                <div className='RecognitionCard__cosign'>{cosign}</div>
                <div className='RecognitionCard__actions'>
                    {actions}
                    <time
                        className='RecognitionCard__time'
                        dateTime={new Date(state.created_at).toISOString()}
                    >
                        {intl.formatTime(state.created_at, {hour: '2-digit', minute: '2-digit'})}
                    </time>
                </div>
            </div>
            {below}
        </article>
    );
}
