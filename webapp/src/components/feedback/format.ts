import type {IntlShape} from 'react-intl';

import type {FeedbackItem, FeedbackPerson} from 'types/recognition';

import {awardDay} from '../awards/format';

// Limits match the server (specs/025-peer-feedback/data-model.md).
export const TOPIC_MAX = 100;
export const ASKS_MAX = 5;
export const STRENGTHS_MIN = 10;
export const TEXT_MAX = 1000;

export const length = (s: string) => Array.from(s).length;

// feedbackDay shows a YYYY-MM-DD due date, which has no time zone of its own.
export const feedbackDay = (intl: IntlShape, day: string) => awardDay(intl, day);

// feedbackWhen shows when feedback came, with the year only when it is not this year.
export function feedbackWhen(intl: IntlShape, at: number) {
    const date = new Date(at);
    const thisYear = date.getFullYear() === new Date(Date.now()).getFullYear();
    return intl.formatDate(date, thisYear ? {month: 'long', day: 'numeric'} : {year: 'numeric', month: 'long', day: 'numeric'});
}

export const personName = (p: FeedbackPerson) => p.display_name || p.username || p.id;

// publishState says where feedback stands on going public; none says nothing.
export function publishState(intl: IntlShape, publish: FeedbackItem['publish']) {
    switch (publish) {
    case 'asked':
        return intl.formatMessage({id: 'rr.feedback.state.asked', defaultMessage: 'Waiting for consent'});
    case 'declined':
        return intl.formatMessage({id: 'rr.feedback.state.declined', defaultMessage: 'Not to be made public'});
    case 'published':
        return intl.formatMessage({id: 'rr.feedback.state.published', defaultMessage: 'Made public'});
    case 'withdrawn':
        return intl.formatMessage({id: 'rr.feedback.state.withdrawn', defaultMessage: 'Public recognition canceled'});
    default:
        return '';
    }
}
