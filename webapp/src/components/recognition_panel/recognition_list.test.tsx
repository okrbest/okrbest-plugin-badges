import React, {act} from 'react';

import type {RecognitionPage, RecognitionPanelItem, RecognitionPanelTab} from 'types/recognition';

import {RecognitionList} from './recognition_list';

import {cardState} from '../recognition_card/test_fixtures';
import {deferred, mountUI} from '../recognition_card/test_mount';

// A fake client whose answers the test hands out one by one.
function fakeClient() {
    const calls: Array<{teamId: string; tab: RecognitionPanelTab; cursor?: string; answer: ReturnType<typeof deferred<RecognitionPage>>}> = [];
    return {
        calls,
        listRecognitions: jest.fn((teamId: string, tab: RecognitionPanelTab, cursor?: string) => {
            const answer = deferred<RecognitionPage>();
            calls.push({teamId, tab, cursor, answer});
            return answer.promise;
        }),
    };
}

function item(id: string): RecognitionPanelItem {
    return {...cardState({id}), channel: {id: 'ch1', name: 'kudos', display_name: '칭찬'}, post_link: ''};
}

function page(ids: string[], next = ''): RecognitionPage {
    return {items: ids.map(item), next_cursor: next};
}

// The fake observer lets a test say when the more button scrolls into view.
let observed: Array<{callback: IntersectionObserverCallback; target?: Element}> = [];
class FakeObserver {
    entry: {callback: IntersectionObserverCallback; target?: Element};
    constructor(callback: IntersectionObserverCallback) {
        this.entry = {callback};
        observed.push(this.entry);
    }
    observe(target: Element) {
        this.entry.target = target;
    }
    disconnect() {
        observed = observed.filter((e) => e !== this.entry);
    }
}

function scrollIntoView() {
    for (const e of observed) {
        if (e.target?.isConnected) {
            e.callback([{isIntersecting: true, target: e.target} as unknown as IntersectionObserverEntry], {} as IntersectionObserver);
        }
    }
}

async function answer(call: {answer: ReturnType<typeof deferred<RecognitionPage>>}, p: RecognitionPage) {
    await act(async () => {
        call.answer.resolve(p);
        await call.answer.promise;
    });
}

function mountList(client: ReturnType<typeof fakeClient>, tab: RecognitionPanelTab = 'all', teamId = 'team1') {
    const el = (t: RecognitionPanelTab, team: string) => (
        <RecognitionList
            client={client}
            teamId={team}
            tab={t}
            renderItem={(i) => <a href={`#${i.id}`}>{i.id}</a>}
        />
    );
    const ui = mountUI(el(tab, teamId));
    const ids = () => Array.from(ui.container.querySelectorAll('li a')).map((a) => a.textContent);
    return {...ui, ids, rerender: (t: RecognitionPanelTab, team = teamId) => ui.show(el(t, team))};
}

beforeEach(() => {
    observed = [];
    (globalThis as {IntersectionObserver?: unknown}).IntersectionObserver = FakeObserver;
});

describe('recognition list', () => {
    test('reads the first page on mount and shows placeholders until it comes', async () => {
        const client = fakeClient();
        const ui = mountList(client, 'received');
        expect(client.listRecognitions).toHaveBeenCalledWith('team1', 'received', undefined);
        const list = ui.container.querySelector('.RecognitionList');
        expect(list?.getAttribute('aria-busy')).toBe('true');
        expect(ui.container.querySelectorAll('.RecognitionList__placeholder')).toHaveLength(3);

        await answer(client.calls[0], page(['a', 'b']));
        expect(ui.container.querySelector('.RecognitionList')?.getAttribute('aria-busy')).toBe('false');
        expect(ui.container.querySelector('.RecognitionList__placeholder')).toBeNull();
        expect(ui.container.querySelector('ul')?.getAttribute('aria-label')).toBe('칭찬 목록');
        expect(ui.ids()).toEqual(['a', 'b']);
        ui.unmount();
    });

    test('has no more button at the end of the list', async () => {
        const client = fakeClient();
        const ui = mountList(client);
        await answer(client.calls[0], page(['a']));
        expect(ui.buttonNamed('더 보기')).toBeUndefined();
        ui.unmount();
    });

    test('more reads on from the cursor and moves focus to the first new item', async () => {
        const client = fakeClient();
        const ui = mountList(client);
        await answer(client.calls[0], page(['a', 'b'], 'c1'));

        act(() => ui.buttonNamed('더 보기')?.click());
        expect(client.calls[1].cursor).toBe('c1');
        const loading = ui.buttonNamed('불러오는 중');
        expect(loading?.disabled).toBe(true);

        await answer(client.calls[1], page(['c', 'd']));
        expect(ui.ids()).toEqual(['a', 'b', 'c', 'd']);
        expect(document.activeElement?.textContent).toBe('c');
        expect(ui.buttonNamed('더 보기')).toBeUndefined();
        ui.unmount();
    });

    test('reads on by itself when the more button scrolls into view, leaving focus alone', async () => {
        const client = fakeClient();
        const ui = mountList(client);
        await answer(client.calls[0], page(['a'], 'c1'));

        act(() => scrollIntoView());
        expect(client.calls).toHaveLength(2);
        act(() => scrollIntoView());
        expect(client.calls).toHaveLength(2);

        await answer(client.calls[1], page(['b']));
        expect(ui.ids()).toEqual(['a', 'b']);
        expect(document.activeElement).toBe(document.body);
        ui.unmount();
    });

    test('starts again when the tab or the team changes, and drops late answers', async () => {
        const client = fakeClient();
        const ui = mountList(client, 'all');
        ui.rerender('sent');
        expect(client.calls[1]).toMatchObject({teamId: 'team1', tab: 'sent'});
        ui.rerender('sent', 'team2');
        expect(client.calls[2]).toMatchObject({teamId: 'team2', tab: 'sent'});

        await answer(client.calls[0], page(['old-all']));
        await answer(client.calls[1], page(['old-sent']));
        expect(ui.ids()).toEqual([]);
        await answer(client.calls[2], page(['now']));
        expect(ui.ids()).toEqual(['now']);
        ui.unmount();
    });

    test('a late answer to more from the previous tab is dropped too', async () => {
        const client = fakeClient();
        const ui = mountList(client, 'all');
        await answer(client.calls[0], page(['a'], 'c1'));
        act(() => ui.buttonNamed('더 보기')?.click());
        ui.rerender('received');
        await answer(client.calls[1], page(['late']));
        await answer(client.calls[2], page(['r']));
        expect(ui.ids()).toEqual(['r']);
        ui.unmount();
    });
});
