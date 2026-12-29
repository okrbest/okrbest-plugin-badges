import type Client from 'client/api';
import React, {useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import type {Post} from '@mattermost/types/posts';

import {Notice} from 'components/utils/announcer';
import {useKeepFocus} from 'components/utils/keep_focus';

import type {FeedbackRequestView} from 'types/recognition';

import {feedbackDay, personName} from './format';

import {PostText} from '../recognition_card/recognition_card';

import '../celebration_card/celebration_card.scss';

type Props = {
    post: Post;
    client: Pick<Client, 'getFeedbackRequest'>;

    // onAnswer opens the answer dialog in the panel, in the request's team.
    onAnswer: (requestID: string, teamID: string) => void;
};

// FeedbackRequestCard draws the DM that asks for feedback or reminds of its due day, reading the
// request as it opens (specs/025-peer-feedback/contracts/ui.md §4). It has the celebration card's
// frame, and shows the message when the request cannot be read.
export function FeedbackRequestCard({post, client, onAnswer}: Props) {
    const root = useRef<HTMLElement>(null);
    useKeepFocus(root);
    const intl = useIntl();
    const id = String(post.props?.rr_feedback_request_id ?? '');
    const teamID = String(post.props?.rr_feedback_team_id ?? '');
    const [request, setRequest] = useState<FeedbackRequestView | null>(null);

    useEffect(() => {
        let live = true;
        client.getFeedbackRequest(teamID, id).then(
            (next) => live && setRequest(next),
            () => live && setRequest(null),
        );
        return () => {
            live = false;
        };
    }, [client, teamID, id]);

    if (!request) {
        return <PostText message={post.message}/>;
    }

    const name = personName(request.requester);
    const headline = post.props?.rr_feedback_kind === 'reminder' ?
        intl.formatMessage({id: 'rr.feedback.card.reminder', defaultMessage: "Today is the due day of {name}'s feedback request"}, {name}) :
        intl.formatMessage({id: 'rr.feedback.card.requested', defaultMessage: '{name} asked for your feedback'}, {name});
    let state = '';
    if (request.answered) {
        state = intl.formatMessage({id: 'rr.feedback.card.answered', defaultMessage: 'Answered'});
    } else if (!request.open) {
        state = intl.formatMessage({id: 'rr.feedback.card.closed', defaultMessage: 'Past the due date'});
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
                >{'💬'}</span>
                <span>{headline}</span>
            </div>
            <p className='CelebrationCard__sub'>
                {intl.formatMessage({id: 'rr.feedback.answer.about', defaultMessage: '{topic} · by {day}'}, {topic: request.topic, day: feedbackDay(intl, request.due_on)})}
            </p>
            <div className='CelebrationCard__footer'>
                <Notice
                    text={state}
                    className='CelebrationCard__count'
                    as='span'
                />
                {!state && (
                    <button
                        type='button'
                        className='CelebrationCard__cheer'
                        onClick={() => onAnswer(request.id, teamID)}
                    >
                        {intl.formatMessage({id: 'rr.feedback.tab.answer', defaultMessage: 'Answer'})}
                    </button>
                )}
            </div>
        </article>
    );
}
