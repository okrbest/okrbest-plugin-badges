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

async function fail(call: {answer: ReturnType<typeof deferred<RecognitionPage>>}, message = '') {
    await act(async () => {
        call.answer.reject(Object.assign(new Error(message || 'rr.internal'), {body: {id: 'rr.internal', message, status_code: 500}}));
        await call.answer.promise.catch(() => undefined);
    });
}

async function answer(call: {answer: ReturnType<typeof deferred<RecognitionPage>>}, p: RecognitionPage) {
    await act(async () => {
        call.answer.resolve(p);
        await call.answer.promise;
    });
}

function mountList(client: ReturnType<typeof fakeClient>, tab: RecognitionPanelTab = 'all', teamId = 'team1', onCompose = jest.fn()) {
    const el = (t: RecognitionPanelTab, team: string) => (
        <RecognitionList
            client={client}
            teamId={team}
            tab={t}
            renderItem={(i) => <a href={`#${i.id}`}>{i.id}</a>}
            onCompose={onCompose}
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
        const loading = ui.buttonNamed('불러오는 중…');
        expect(loading?.getAttribute('aria-disabled')).toBe('true');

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

describe('recognition list: empty and failed', () => {
    test.each([
        ['all', '아직 칭찬이 없어요', '동료의 좋은 일을 처음으로 칭찬해 보세요.', true],
        ['received', '아직 받은 칭찬이 없어요', '동료가 칭찬하면 여기에 모여요.', false],
        ['sent', '아직 보낸 칭찬이 없어요', '고마운 동료가 있다면 칭찬을 보내 보세요.', true],
        ['department', '우리 부서의 칭찬이 아직 없어요', '부서 동료의 좋은 일을 칭찬해 보세요.', true],
    ] as const)('an empty %s tab says so and suggests what to do', async (tab, title, hint, compose) => {
        const client = fakeClient();
        const onCompose = jest.fn();
        const ui = mountList(client, tab, 'team1', onCompose);
        await answer(client.calls[0], page([]));
        const empty = ui.container.querySelector('.RecognitionList__empty');
        expect(empty?.querySelector('.RecognitionList__emptyTitle')?.textContent).toBe(title);
        expect(empty?.querySelector('.RecognitionList__emptyHint')?.textContent).toBe(hint);
        expect(empty?.querySelector('.RecognitionList__emptyIcon')?.getAttribute('aria-hidden')).toBe('true');
        expect(ui.container.querySelector('ul')).toBeNull();
        const button = ui.buttonNamed('칭찬하기');
        expect(Boolean(button)).toBe(compose);
        act(() => button?.click());
        expect(onCompose).toHaveBeenCalledTimes(compose ? 1 : 0);
        ui.unmount();
    });

    test('an empty page with a cursor reads on instead of saying the tab is empty', async () => {
        const client = fakeClient();
        const ui = mountList(client);
        await answer(client.calls[0], page([], 'c1'));
        expect(client.calls[1]?.cursor).toBe('c1');
        expect(ui.container.querySelector('.RecognitionList__empty')).toBeNull();
        await answer(client.calls[1], page([], 'c2'));
        expect(client.calls[2]?.cursor).toBe('c2');
        await answer(client.calls[2], page(['a']));
        expect(ui.ids()).toEqual(['a']);
        ui.unmount();
    });

    test('a failed first page gives the reason and a retry', async () => {
        const client = fakeClient();
        const ui = mountList(client);
        await fail(client.calls[0], '잠시 뒤 다시 시도해 주세요.');
        const alert = ui.container.querySelector('[role="alert"]');
        expect(alert?.textContent).toBe('칭찬을 불러오지 못했어요. 잠시 뒤 다시 시도해 주세요.');
        expect(ui.container.querySelector('.RecognitionList__empty')).toBeNull();

        act(() => ui.buttonNamed('다시 시도')?.click());
        expect(client.calls).toHaveLength(2);
        expect(client.calls[1].cursor).toBeUndefined();
        await answer(client.calls[1], page(['a']));
        expect(ui.ids()).toEqual(['a']);
        expect(ui.container.querySelector('[role="alert"]')).toBeNull();
        ui.unmount();
    });

    test('a failed next page keeps the items and retries from the same cursor', async () => {
        const client = fakeClient();
        const ui = mountList(client);
        await answer(client.calls[0], page(['a'], 'c1'));
        act(() => ui.buttonNamed('더 보기')?.click());
        await fail(client.calls[1]);
        expect(ui.ids()).toEqual(['a']);
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('칭찬을 불러오지 못했어요.');
        expect(ui.buttonNamed('더 보기')).toBeUndefined();

        act(() => ui.buttonNamed('다시 시도')?.click());
        expect(client.calls[2].cursor).toBe('c1');
        await answer(client.calls[2], page(['b']));
        expect(ui.ids()).toEqual(['a', 'b']);
        ui.unmount();
    });
});

describe('recognition list: removing items', () => {
    test('an item can take itself out of the list', async () => {
        const client = fakeClient();
        const removers: Record<string, () => void> = {};
        const ui = mountUI(
            <RecognitionList
                client={client}
                teamId='team1'
                tab='all'
                onCompose={jest.fn()}
                renderItem={(i, remove) => {
                    removers[i.id] = remove;
                    return <a href={`#${i.id}`}>{i.id}</a>;
                }}
            />,
        );
        await answer(client.calls[0], page(['a', 'b', 'c']));
        act(() => removers.b());
        expect(Array.from(ui.container.querySelectorAll('li a')).map((a) => a.textContent)).toEqual(['a', 'c']);
        ui.unmount();
    });
});

describe('recognition list: review fixes', () => {
    test('stops reading empty pages by itself after three and leaves the rest to the more button', async () => {
        const client = fakeClient();
        const ui = mountList(client);
        await answer(client.calls[0], page([], 'c1'));
        await answer(client.calls[1], page([], 'c2'));
        await answer(client.calls[2], page([], 'c3'));
        await answer(client.calls[3], page([], 'c4'));
        expect(client.calls).toHaveLength(4);
        act(() => scrollIntoView());
        expect(client.calls).toHaveLength(4);

        const more = ui.buttonNamed('더 보기');
        expect(more).toBeDefined();
        act(() => more?.click());
        expect(client.calls[4].cursor).toBe('c4');
        await answer(client.calls[4], page(['a']));
        expect(ui.ids()).toEqual(['a']);
        ui.unmount();
    });

    test('reads a cursor once even when two automatic reads start together', async () => {
        const client = fakeClient();
        const ui = mountList(client);
        await answer(client.calls[0], page(['a'], 'c1'));
        act(() => {
            scrollIntoView();
            scrollIntoView();
            ui.buttonNamed('더 보기')?.click();
        });
        expect(client.calls).toHaveLength(2);
        await answer(client.calls[1], page(['b']));
        expect(ui.ids()).toEqual(['a', 'b']);
        ui.unmount();
    });

    test('keeps focus on the more button when a page brings nothing new to focus', async () => {
        const client = fakeClient();
        const ui = mountList(client);
        await answer(client.calls[0], page(['a'], 'c1'));
        ui.buttonNamed('더 보기')?.focus();
        act(() => ui.buttonNamed('더 보기')?.click());
        await answer(client.calls[1], page([], 'c2'));
        expect(document.activeElement).toBe(ui.buttonNamed('더 보기'));
        ui.unmount();
    });

    test('shows loading with an ellipsis', async () => {
        const client = fakeClient();
        const ui = mountList(client);
        await answer(client.calls[0], page(['a'], 'c1'));
        act(() => ui.buttonNamed('더 보기')?.click());

        // aria-disabled, not disabled: a disabled button drops the keyboard focus.
        const loading = ui.buttonNamed('불러오는 중…');
        expect(loading?.getAttribute('aria-disabled')).toBe('true');
        expect(loading?.disabled).toBe(false);
        act(() => loading?.click());
        expect(client.calls).toHaveLength(2);
        ui.unmount();
    });
});
