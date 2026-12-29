import React, {useRef} from 'react';
import {defineMessages, useIntl} from 'react-intl';

import type {Post} from '@mattermost/types/posts';

import {Held} from 'components/utils/announcer';
import {useKeepFocus} from 'components/utils/keep_focus';

import './celebration_card.scss';

type Props = {
    post: Post;

    // username is the celebrated person's current username; the card falls back to the posted
    // message until it is known.
    username?: string;

    // viewer is the person looking at the card, once known.
    viewer?: {id: string; guest: boolean};
    onCheer: () => void;

    // justSent says the viewer has just sent a note; the card says so to those who do not see
    // the thread.
    justSent?: boolean;
};

type Celebration = {
    kind: 'birthday' | 'anniversary';
    years: number;
    date: Date; // the celebrated day, at UTC midnight
};

const datePattern = /^(\d{4})-(\d{2})-(\d{2})$/;

// celebrationOf reads the card's props (research R3), or returns null when they cannot be drawn.
function celebrationOf(post: Post): Celebration | null {
    const props = post.props ?? {};
    const kind = props.rr_celebration_kind;
    if (kind !== 'birthday' && kind !== 'anniversary') {
        return null;
    }
    const match = datePattern.exec(String(props.rr_celebration_date ?? ''));
    if (!match) {
        return null;
    }
    const date = new Date(Date.UTC(Number(match[1]), Number(match[2]) - 1, Number(match[3])));
    if (Number.isNaN(date.getTime()) || date.getUTCDate() !== Number(match[3])) {
        return null;
    }
    const years = Number(props.rr_celebration_years);
    if (kind === 'anniversary' && !(Number.isInteger(years) && years > 0)) {
        return null;
    }
    return {kind, years, date};
}

// A weekend day is never posted on the day: the card went up early on Friday (spec FR-006).
function postedEarly(date: Date): boolean {
    const day = date.getUTCDay();
    return day === 0 || day === 6;
}

// cardText holds each kind's lines (specs/016-celebrations/contracts/messages.md "웹앱 카드 문구").
const cardText = {
    birthday: defineMessages({
        today: {id: 'rr.celebrate.card.birthday_today', defaultMessage: 'Today is {name}\'s birthday!'},
        ahead: {id: 'rr.celebrate.card.birthday_ahead', defaultMessage: 'This {weekday} is {name}\'s birthday!'},
        sub: {id: 'rr.celebrate.card.birthday_sub', defaultMessage: 'Let\'s celebrate together.'},
    }),
    anniversary: defineMessages({
        today: {id: 'rr.celebrate.card.anniversary_today', defaultMessage: 'Today marks {name}\'s {years, selectordinal, one {#st} two {#nd} few {#rd} other {#th}} work anniversary!'},
        ahead: {id: 'rr.celebrate.card.anniversary_ahead', defaultMessage: 'This {weekday} marks {name}\'s {years, selectordinal, one {#st} two {#nd} few {#rd} other {#th}} work anniversary!'},
        sub: {id: 'rr.celebrate.card.anniversary_sub', defaultMessage: 'Thanks for being with us.'},
    }),
};

export function CelebrationCard({post, username, viewer, onCheer, justSent = false}: Props) {
    const root = useRef<HTMLElement>(null);
    useKeepFocus(root);
    const intl = useIntl();
    const celebration = celebrationOf(post);
    if (!celebration || !username) {
        return <p className='CelebrationCard__fallback'>{post.message}</p>;
    }
    const {kind, years, date} = celebration;
    const name = `@${username}`;
    const weekday = new Intl.DateTimeFormat(intl.locale, {weekday: 'long', timeZone: 'UTC'}).format(date);
    const text = cardText[kind];
    const headline = intl.formatMessage(postedEarly(date) ? text.ahead : text.today, {name, weekday, years});
    const sub = intl.formatMessage(text.sub);

    // The server lists each person who pressed Celebrate once; replies also hold thanks and repeats.
    const cheered = post.props?.rr_cheered_by;
    const count = Array.isArray(cheered) ? cheered.length : 0;
    const own = Boolean(viewer) && viewer?.id === post.props?.rr_celebration_user_id;
    let cheer: React.ReactNode = null;
    if (own) {
        cheer = <span className='CelebrationCard__own'>{intl.formatMessage({id: 'rr.celebrate.card.own', defaultMessage: 'Say thanks in a reply'})}</span>;
    } else if (viewer && !viewer.guest) {
        cheer = (
            <button
                type='button'
                className='CelebrationCard__cheer'
                onClick={onCheer}
            >
                {intl.formatMessage({id: 'rr.celebrate.card.cheer', defaultMessage: 'Celebrate'})}
            </button>
        );
    }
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
                >
                    {kind === 'birthday' ? '🎂' : '🎉'}
                </span>
                <span>{headline}</span>
            </div>
            <p className='CelebrationCard__sub'>{sub}</p>
            {(cheer || count > 0) && (
                <div className='CelebrationCard__footer'>
                    {cheer}
                    {count > 0 && (
                        <span className='CelebrationCard__count'>
                            {intl.formatMessage({id: 'rr.celebrate.card.count', defaultMessage: '{count, plural, one {# person celebrated} other {# people celebrated}}'}, {count})}
                        </span>
                    )}
                </div>
            )}
            {cheer && (
                <span
                    className='sr-only'
                    role='status'
                >
                    <Held text={justSent ? intl.formatMessage({id: 'rr.celebrate.cheer.sent', defaultMessage: 'Your note was sent.'}) : ''}/>
                </span>
            )}
        </article>
    );
}
