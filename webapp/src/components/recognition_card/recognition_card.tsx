import React, {useEffect, useRef, useState} from 'react';

import type {Post} from '@mattermost/types/posts';

import type {RecognitionCardState} from 'types/recognition';

import {CardView} from './card_view';
import {CosignButton} from './cosign_button';

// CardClient is what the card needs from the server (client/api.ts).
export type CardClient = {
    getRecognition(id: string): Promise<RecognitionCardState>;
    cosignRecognition(id: string): Promise<RecognitionCardState>;
    uncosignRecognition(id: string): Promise<RecognitionCardState>;
    cancelRecognition(id: string): Promise<void>;
};

type Props = {
    post: Post;
    currentUserId: string;

    // refresh moves when the server says the recognition changed; the card then fetches again.
    refresh: number;
    client: CardClient;

    // run executes a slash command in the card's channel; Edit uses it to open the edit dialog.
    run: (command: string) => void;
};

// PostText is what the card shows when it has no state: the post's own text, as the host
// would draw it (FR-003).
export function PostText({message}: {message: string}) {
    const PostUtils = (window as {PostUtils?: {formatText(t: string, o: object): string; messageHtmlToComponent(h: string): React.ReactNode}}).PostUtils;
    if (PostUtils) {
        return <div className='post-message__text'>{PostUtils.messageHtmlToComponent(PostUtils.formatText(message, {}))}</div>;
    }
    return <p className='post-message__text'>{message}</p>;
}

// RecognitionCard draws a recognition post as a live card (contracts/ui.md "상태와 표시").
export function RecognitionCard({post, currentUserId, refresh, client, run}: Props) {
    const id = String(post.props?.rr_recognition_id ?? '');
    const [state, setState] = useState<RecognitionCardState | null>(null);
    const [error, setError] = useState('');
    const latest = useRef(0);

    useEffect(() => {
        if (!id) {
            return;
        }
        const request = ++latest.current;
        client.getRecognition(id).then(
            (next) => {
                if (request === latest.current) {
                    setState(next);
                }
            },
            () => {
                if (request === latest.current) {
                    setState(null);
                }
            },
        );
    }, [id, refresh, client]);

    if (!state) {
        return <PostText message={post.message}/>;
    }

    const toggle = (recognitionID: string, cosign: boolean) => {
        latest.current++; // an answer to an older fetch must not undo this change
        setError('');
        return cosign ? client.cosignRecognition(recognitionID) : client.uncosignRecognition(recognitionID);
    };

    return (
        <CardView
            state={state}
            currentUserId={currentUserId}
            cosign={
                <CosignButton
                    state={state}
                    onChange={setState}
                    onError={setError}
                    toggle={toggle}
                />
            }
            below={error ? (
                <p
                    className='RecognitionCard__error'
                    role='alert'
                >
                    {error}
                </p>
            ) : null}
            onEdit={() => run(`/kudos --edit ${state.id}`)}
            onCancel={() => client.cancelRecognition(state.id)}
        />
    );
}
