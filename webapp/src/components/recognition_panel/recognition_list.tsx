import React, {useCallback, useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import {Loading} from 'components/utils/loading';

import type {RecognitionPage, RecognitionPanelItem, RecognitionPanelTab} from 'types/recognition';

export type ListClient = {
    listRecognitions: (teamId: string, tab: RecognitionPanelTab, cursor?: string) => Promise<RecognitionPage>;
};

type Props = {
    client: ListClient;
    teamId: string;
    tab: RecognitionPanelTab;

    // renderItem draws an item; remove takes it out of the list (it was canceled or hidden).
    renderItem: (item: RecognitionPanelItem, remove: () => void) => React.ReactNode;

    // onCompose opens the recognition dialog from an empty tab.
    onCompose: () => void;
};

type Status = 'loading' | 'ready' | 'loadingMore' | 'failed' | 'moreFailed';

type ListState = {
    items: RecognitionPanelItem[];
    cursor: string;
    status: Status;

    // reason is what the server said went wrong, when it said anything.
    reason: string;
};

// Automatic reads that bring nothing stop after this many in a row; the more button goes on.
const maxEmptyAutoReads = 3;

const firstLoad: ListState = {items: [], cursor: '', status: 'loading', reason: ''};

const empty: Record<RecognitionPanelTab, {title: [string, string]; hint: [string, string]; compose: boolean}> = {
    all: {title: ['rr.panel.empty_all', 'No recognitions yet'], hint: ['rr.panel.empty_all_hint', "Be the first to recognize a teammate's good work."], compose: true},
    department: {title: ['rr.panel.empty_department_title', 'No recognition in your team yet'], hint: ['rr.panel.empty_department_body', 'Recognize a teammate for something they did well.'], compose: true},
    received: {title: ['rr.panel.empty_received', 'No recognitions received yet'], hint: ['rr.panel.empty_received_hint', 'Recognitions from teammates will gather here.'], compose: false},
    sent: {title: ['rr.panel.empty_sent', 'No recognitions sent yet'], hint: ['rr.panel.empty_sent_hint', 'If a teammate helped you, send them a recognition.'], compose: true},
};

function reasonOf(err: unknown): string {
    const message = (err as {body?: {message?: unknown}})?.body?.message;
    return typeof message === 'string' ? message : '';
}

// RecognitionList reads a panel tab page by page (specs/010-recognition-panel/contracts/ui.md
// "목록"). It starts again when the tab or the team changes and drops answers to older requests.
export function RecognitionList({client, teamId, tab, renderItem, onCompose}: Props) {
    const intl = useIntl();
    const [state, setState] = useState<ListState>(firstLoad);
    const generation = useRef(0);
    const focusFrom = useRef<number | null>(null);
    const listRef = useRef<HTMLUListElement>(null);
    const moreRef = useRef<HTMLButtonElement>(null);

    // inFlight blocks a second read of the same page before React renders the first one.
    const inFlight = useRef(false);
    const emptyAutoReads = useRef(0);

    const read = useCallback(async (gen: number, cursor?: string, automatic = false) => {
        try {
            const page = await client.listRecognitions(teamId, tab, cursor);
            if (gen !== generation.current) {
                return;
            }
            inFlight.current = false;
            if (page.items.length > 0) {
                emptyAutoReads.current = 0;
            } else if (automatic) {
                emptyAutoReads.current += 1;
            }
            setState((s) => ({
                items: cursor ? [...s.items, ...page.items] : page.items,
                cursor: page.next_cursor,
                status: 'ready',
                reason: '',
            }));
        } catch (err) {
            if (gen !== generation.current) {
                return;
            }
            inFlight.current = false;
            focusFrom.current = null;
            setState((s) => ({...s, status: cursor ? 'moreFailed' : 'failed', reason: reasonOf(err)}));
        }
    }, [client, teamId, tab]);

    const start = useCallback(() => {
        generation.current += 1;
        focusFrom.current = null;
        inFlight.current = true;
        emptyAutoReads.current = 0;
        setState(firstLoad);
        read(generation.current);
    }, [read]);

    useEffect(start, [start]);

    // more reads the next page; a person who pressed the button gets focus on the first new item.
    const more = useCallback((byHand: boolean) => {
        if (inFlight.current || (state.status !== 'ready' && state.status !== 'moreFailed') || !state.cursor) {
            return;
        }
        if (byHand) {
            emptyAutoReads.current = 0;
        } else if (emptyAutoReads.current >= maxEmptyAutoReads) {
            return;
        }
        inFlight.current = true;
        focusFrom.current = byHand ? state.items.length : null;
        setState((s) => ({...s, status: 'loadingMore'}));
        read(generation.current, state.cursor, !byHand);
    }, [state, read]);

    useEffect(() => {
        const from = focusFrom.current;
        if (from === null || state.status !== 'ready') {
            return;
        }
        focusFrom.current = null;

        // The first new item's first control; without one, focus stays on the more button.
        const target = listRef.current?.children[from]?.querySelector<HTMLElement>('a, button') ?? moreRef.current;
        target?.focus();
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

    // Checks can filter a whole page away; an empty page with a cursor reads on at once.
    useEffect(() => {
        if (state.status === 'ready' && state.items.length === 0 && state.cursor) {
            more(false);
        }
    }, [state, more]);

    const remove = useCallback((id: string) => {
        setState((s) => ({...s, items: s.items.filter((i) => i.id !== id)}));
    }, []);

    const loading = state.status === 'loading';
    const failed = state.status === 'failed' || state.status === 'moreFailed';
    const emptyText = empty[tab];
    return (
        <div
            className='RecognitionList'
            aria-busy={loading}
        >
            {loading && <Loading label={intl.formatMessage({id: 'rr.panel.loading', defaultMessage: 'Loading…'})}/>}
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
                            {renderItem(i, () => remove(i.id))}
                        </li>
                    ))}
                </ul>
            )}
            {state.status === 'ready' && state.items.length === 0 && !state.cursor && (
                <div className='RecognitionList__empty'>
                    <span
                        className='RecognitionList__emptyIcon'
                        aria-hidden='true'
                    >
                        <i className='icon icon-star-outline'/>
                    </span>
                    <h3 className='RecognitionList__emptyTitle'>{intl.formatMessage({id: emptyText.title[0], defaultMessage: emptyText.title[1]})}</h3>
                    <p className='RecognitionList__emptyHint'>{intl.formatMessage({id: emptyText.hint[0], defaultMessage: emptyText.hint[1]})}</p>
                    {emptyText.compose && (
                        <button
                            type='button'
                            className='RecognitionPanel__compose'
                            onClick={onCompose}
                        >
                            <i
                                className='icon icon-star-outline'
                                aria-hidden='true'
                            />
                            {intl.formatMessage({id: 'rr.panel.compose', defaultMessage: 'Recognize'})}
                        </button>
                    )}
                </div>
            )}
            {failed && (
                <div className='RecognitionList__error'>
                    <p role='alert'>
                        {[intl.formatMessage({id: 'rr.panel.load_failed', defaultMessage: 'Recognitions could not be loaded.'}), state.reason].filter(Boolean).join(' ')}
                    </p>
                    <button
                        type='button'
                        className='RecognitionList__retry'
                        onClick={() => (state.status === 'failed' ? start() : more(true))}
                    >
                        {intl.formatMessage({id: 'rr.panel.retry', defaultMessage: 'Try again'})}
                    </button>
                </div>
            )}
            {state.cursor && (state.status === 'ready' || state.status === 'loadingMore') && (
                <button
                    ref={moreRef}
                    type='button'
                    className='RecognitionList__more'
                    aria-disabled={state.status === 'loadingMore'}
                    onClick={() => more(true)}
                >
                    {state.status === 'loadingMore' ? intl.formatMessage({id: 'rr.panel.loading', defaultMessage: 'Loading'}) : intl.formatMessage({id: 'rr.panel.more', defaultMessage: 'Show more'})}
                </button>
            )}
        </div>
    );
}
