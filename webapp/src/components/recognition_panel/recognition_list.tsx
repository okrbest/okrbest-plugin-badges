import React, {useCallback, useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import type {RecognitionPage, RecognitionPanelItem, RecognitionPanelTab} from 'types/recognition';

export type ListClient = {
    listRecognitions: (teamId: string, tab: RecognitionPanelTab, cursor?: string) => Promise<RecognitionPage>;
};

type Props = {
    client: ListClient;
    teamId: string;
    tab: RecognitionPanelTab;
    renderItem: (item: RecognitionPanelItem) => React.ReactNode;
};

type Status = 'loading' | 'ready' | 'loadingMore' | 'failed' | 'moreFailed';

type ListState = {
    items: RecognitionPanelItem[];
    cursor: string;
    status: Status;
};

const firstLoad: ListState = {items: [], cursor: '', status: 'loading'};

// RecognitionList reads a panel tab page by page (specs/010-recognition-panel/contracts/ui.md
// "목록"). It starts again when the tab or the team changes and drops answers to older requests.
export function RecognitionList({client, teamId, tab, renderItem}: Props) {
    const intl = useIntl();
    const [state, setState] = useState<ListState>(firstLoad);
    const generation = useRef(0);
    const focusFrom = useRef<number | null>(null);
    const listRef = useRef<HTMLUListElement>(null);
    const moreRef = useRef<HTMLButtonElement>(null);

    const read = useCallback(async (gen: number, cursor?: string) => {
        try {
            const page = await client.listRecognitions(teamId, tab, cursor);
            if (gen !== generation.current) {
                return;
            }
            setState((s) => ({
                items: cursor ? [...s.items, ...page.items] : page.items,
                cursor: page.next_cursor,
                status: 'ready',
            }));
        } catch {
            if (gen !== generation.current) {
                return;
            }
            focusFrom.current = null;
            setState((s) => ({...s, status: cursor ? 'moreFailed' : 'failed'}));
        }
    }, [client, teamId, tab]);

    useEffect(() => {
        generation.current += 1;
        focusFrom.current = null;
        setState(firstLoad);
        read(generation.current);
    }, [read]);

    // more reads the next page; a person who pressed the button gets focus on the first new item.
    const more = useCallback((byHand: boolean) => {
        if (state.status !== 'ready' || !state.cursor) {
            return;
        }
        focusFrom.current = byHand ? state.items.length : null;
        setState((s) => ({...s, status: 'loadingMore'}));
        read(generation.current, state.cursor);
    }, [state, read]);

    useEffect(() => {
        const from = focusFrom.current;
        if (from === null || state.status !== 'ready') {
            return;
        }
        focusFrom.current = null;
        const first = listRef.current?.children[from];
        first?.querySelector<HTMLElement>('a, button')?.focus();
    }, [state]);

    // The more button reads on by itself once it scrolls into view.
    useEffect(() => {
        const button = moreRef.current;
        if (!button || state.status !== 'ready' || typeof IntersectionObserver === 'undefined') {
            return undefined;
        }
        const observer = new IntersectionObserver((entries) => {
            if (entries.some((e) => e.isIntersecting)) {
                observer.disconnect();
                more(false);
            }
        });
        observer.observe(button);
        return () => observer.disconnect();
    }, [state.status, more]);

    const loading = state.status === 'loading';
    return (
        <div
            className='RecognitionList'
            aria-busy={loading}
        >
            {loading && [0, 1, 2].map((i) => (
                <div
                    key={i}
                    className='RecognitionList__placeholder'
                    aria-hidden='true'
                />
            ))}
            {state.items.length > 0 && (
                <ul
                    ref={listRef}
                    className='RecognitionList__items'
                    aria-label={intl.formatMessage({id: 'rr.panel.list_label', defaultMessage: 'Recognitions'})}
                >
                    {state.items.map((i) => (
                        <li
                            key={i.id}
                            className='RecognitionList__item'
                        >
                            {renderItem(i)}
                        </li>
                    ))}
                </ul>
            )}
            {state.cursor && (state.status === 'ready' || state.status === 'loadingMore') && (
                <button
                    ref={moreRef}
                    type='button'
                    className='RecognitionList__more'
                    disabled={state.status === 'loadingMore'}
                    onClick={() => more(true)}
                >
                    {state.status === 'loadingMore' ? intl.formatMessage({id: 'rr.panel.loading', defaultMessage: 'Loading'}) : intl.formatMessage({id: 'rr.panel.more', defaultMessage: 'Show more'})}
                </button>
            )}
        </div>
    );
}
