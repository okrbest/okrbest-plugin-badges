import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import type {Post} from '@mattermost/types/posts';

import {useKeepFocus} from 'components/utils/keep_focus';

import type {FeedbackItem} from 'types/recognition';

import {personName, publishState} from './format';

import {PostText} from '../recognition_card/recognition_card';

import '../celebration_card/celebration_card.scss';
import './feedback.scss';

type Props = {
    post: Post;
    client: Pick<Client, 'getOneFeedback' | 'decideFeedbackPublish'>;
};

// FeedbackPublishCard draws the DM that asks the giver to make what went well public, reading
// the feedback as it opens (specs/025-peer-feedback/contracts/ui.md §4). Its buttons decide at
// once. It shows the message when the feedback cannot be read.
export function FeedbackPublishCard({post, client}: Props) {
    const root = useRef<HTMLElement>(null);
    useKeepFocus(root);
    const intl = useIntl();
    const id = String(post.props?.rr_feedback_id ?? '');
    const teamID = String(post.props?.rr_feedback_team_id ?? '');
    const [feedback, setFeedback] = useState<FeedbackItem | null>(null);
    const [sending, setSending] = useState(false);
    const [error, setError] = useState('');

    // The buttons give way to the outcome, which takes the focus so it is not lost.
    const told = useRef<HTMLSpanElement>(null);
    const decided = useRef(false);
    useEffect(() => {
        if (decided.current && !sending) {
            decided.current = false;
            told.current?.focus();
        }
    }, [sending, feedback]);

    const read = useCallback(() => client.getOneFeedback(teamID, id), [client, teamID, id]);
    useEffect(() => {
        let live = true;
        read().then(
            (next) => live && setFeedback(next),
            () => live && setFeedback(null),
        );
        return () => {
            live = false;
        };
    }, [read]);

    if (!feedback) {
        return <PostText message={post.message}/>;
    }

    const decide = async (agree: boolean) => {
        if (sending) {
            return;
        }
        setSending(true);
        setError('');
        decided.current = true;
        try {
            setFeedback(await client.decideFeedbackPublish(teamID, id, agree));
        } catch (err) {
            const body = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body : null;
            if (body?.status_code === 409) {
                // Decided elsewhere, or the team changed: show what stands now.
                setFeedback(await read().catch(() => feedback));
            }
            setError(body?.message || intl.formatMessage({id: 'rr.feedback.card.failed', defaultMessage: "Couldn't do it. Try again."}));
            decided.current = body?.status_code === 409;
        }
        setSending(false);
    };

    const headline = intl.formatMessage({id: 'rr.feedback.card.publish_asked', defaultMessage: '{name} would like to make your feedback public'}, {name: personName(feedback.receiver)});
    let state = '';
    if (feedback.publish === 'published') {
        state = intl.formatMessage({id: 'rr.feedback.card.posted', defaultMessage: 'Posted'});
    } else if (feedback.publish !== 'asked') {
        state = publishState(intl, feedback.publish);
    }

    let footer: React.ReactNode;
    if (state) {
        footer = (
            <span
                ref={told}
                className='CelebrationCard__count'
                role='status'
                tabIndex={-1}
            >{state}</span>
        );
    } else if (sending) {
        footer = (
            <span
                className='CelebrationCard__count'
                role='status'
            >{intl.formatMessage({id: 'rr.feedback.card.posting', defaultMessage: 'Posting…'})}</span>
        );
    } else {
        footer = (
            <>
                <button
                    type='button'
                    className='CelebrationCard__cheer'
                    onClick={() => decide(true)}
                >
                    {intl.formatMessage({id: 'rr.feedback.card.agree', defaultMessage: 'Agree and post'})}
                </button>
                <button
                    type='button'
                    className='CelebrationCard__cheer'
                    onClick={() => decide(false)}
                >
                    {intl.formatMessage({id: 'rr.feedback.card.decline', defaultMessage: "Don't make it public"})}
                </button>
            </>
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
                >{'💬'}</span>
                <span>{headline}</span>
            </div>
            <div className='FeedbackTab__strengths'>
                <p className='FeedbackTab__text'>{feedback.strengths}</p>
            </div>
            <p className='CelebrationCard__sub'>
                {intl.formatMessage({id: 'rr.feedback.card.publish_terms', defaultMessage: 'If you agree, it is posted in the recognition channel in your name. What could be better stays private.'})}
            </p>
            {error && (
                <p
                    className='RecognitionAdmin__fieldError'
                    role='alert'
                >{error}</p>
            )}
            <div className='CelebrationCard__footer'>{footer}</div>
        </article>
    );
}
