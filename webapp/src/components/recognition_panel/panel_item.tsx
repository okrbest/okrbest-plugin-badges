import React, {useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import type {RecognitionCardState, RecognitionPanelItem} from 'types/recognition';

import {CardView} from '../recognition_card/card_view';
import {CosignButton} from '../recognition_card/cosign_button';

// ItemClient is what an item needs from the server (client/api.ts).
export type ItemClient = {
    getRecognition(id: string): Promise<RecognitionCardState>;
    cosignRecognition(id: string): Promise<RecognitionCardState>;
    uncosignRecognition(id: string): Promise<RecognitionCardState>;
};

type Props = {
    item: RecognitionPanelItem;
    currentUserId: string;
    client: ItemClient;

    // siteURL and navigate open a post inside the app: navigate takes the path after siteURL.
    siteURL: string;
    navigate: (path: string) => void;

    // now decides whether the date needs its year; tests pin it.
    now?: Date;

    // refresh moves when the server says the recognition changed; the item then reads it again,
    // and onRemove takes it out of the list when it is gone (canceled or hidden).
    refresh?: number;
    onRemove?: () => void;
};

function isNotFound(err: unknown): boolean {
    return (err as {body?: {status_code?: unknown}})?.body?.status_code === 404;
}

// sitePath is a permalink's path inside the app.
export function sitePath(link: string, siteURL: string): string {
    if (siteURL && link.startsWith(siteURL)) {
        return link.slice(siteURL.length) || '/';
    }
    try {
        return new URL(link).pathname;
    } catch {
        return link;
    }
}

function useWhen(createdAt: number, now: Date): string {
    const intl = useIntl();
    const sameYear = new Date(createdAt).getFullYear() === now.getFullYear();
    const date = intl.formatDate(createdAt, sameYear ? {month: 'long', day: 'numeric'} : {year: 'numeric', month: 'long', day: 'numeric'});
    const time = intl.formatTime(createdAt, {hour: '2-digit', minute: '2-digit', hourCycle: 'h23'});
    return `${date} ${time}`;
}

// PanelItem is one recognition in the panel: where it lives and when above the card, cosign
// below, and no sender controls (contracts/ui.md "항목").
export function PanelItem({item, currentUserId, client, siteURL, navigate, now = new Date(), refresh = 0, onRemove}: Props) {
    const intl = useIntl();
    const [state, setState] = useState<RecognitionCardState>(item);
    const [error, setError] = useState('');
    const when = useWhen(state.created_at, now);

    const latest = useRef(0);

    // The refresh count when the item was listed: older changes are in the list's answer already.
    const seenRefresh = useRef(refresh);
    const removeRef = useRef(onRemove);
    removeRef.current = onRemove;

    useEffect(() => {
        setState(item);
    }, [item]);

    // Read again on each change event. Channel and post link stay from the list (FR-019).
    useEffect(() => {
        if (refresh === seenRefresh.current) {
            return;
        }
        seenRefresh.current = refresh;
        const request = ++latest.current;
        client.getRecognition(item.id).then(
            (next) => {
                if (request === latest.current) {
                    setState(next);
                }
            },
            (err) => {
                if (request === latest.current && isNotFound(err)) {
                    removeRef.current?.();
                }
            },
        );
    }, [refresh, item.id, client]);

    let where: string;
    if (item.channel) {
        const name = item.channel.display_name || intl.formatMessage({id: 'rr.panel.unknown_channel', defaultMessage: 'Unknown channel'});
        where = `~${name}`;
    } else {
        where = intl.formatMessage({id: 'rr.panel.thank_you', defaultMessage: 'Thank-you message'});
    }

    const onClick = (e: React.MouseEvent) => {
        if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) {
            return;
        }
        e.preventDefault();
        navigate(sitePath(item.post_link, siteURL));
    };

    const context = (
        <>
            {item.post_link ? (
                <a
                    className='RecognitionPanel__where'
                    href={item.post_link}
                    onClick={onClick}
                >
                    {where}
                </a>
            ) : (
                <span className='RecognitionPanel__where'>{where}</span>
            )}
            <time
                className='RecognitionPanel__when'
                dateTime={new Date(state.created_at).toISOString()}
            >
                {when}
            </time>
        </>
    );

    const toggle = (id: string, cosign: boolean) => {
        latest.current++; // an answer to an older read must not undo this change
        setError('');
        return cosign ? client.cosignRecognition(id) : client.uncosignRecognition(id);
    };

    return (
        <CardView
            state={state}
            currentUserId={currentUserId}
            variant='item'
            context={context}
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
        />
    );
}
