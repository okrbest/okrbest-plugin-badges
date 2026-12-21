import React, {act} from 'react';

import type {MyPoints, PointEntry} from 'types/recognition';

import {PointsTab} from './points_tab';

import {deferred, mountUI} from '../recognition_card/test_mount';

// A fake client whose answers the test hands out one by one.
function fakeClient() {
    const calls: Array<{teamId: string; cursor?: string; answer: ReturnType<typeof deferred<MyPoints>>}> = [];
    return {
        calls,
        getMyPoints: jest.fn((teamId: string, cursor?: string) => {
            const answer = deferred<MyPoints>();
            calls.push({teamId, cursor, answer});
            return answer.promise;
        }),
    };
}

function entry(id: string, edit: Partial<PointEntry> = {}): PointEntry {
    return {
        id,
        kind: 'recognition',
        delta: 10,
        actor_id: 'minji',
        recognition_id: 'rec1',
        permalink: 'http://localhost/dev/pl/card1',
        created_at: Date.UTC(2026, 11, 16, 3, 0),
        ...edit,
    };
}

function points(entries: PointEntry[], next = '', balance = 120): MyPoints {
    return {enabled: true, balance, allowance: 100, used: 40, remaining: 60, per_recipient_max: 30, redeemable: balance, pending_recent: 0, open_redemptions: 0, entries, next_cursor: next};
}

async function answer(call: {answer: ReturnType<typeof deferred<MyPoints>>}, p: MyPoints) {
    await act(async () => {
        call.answer.resolve(p);
        await call.answer.promise;
    });
}

function mountTab(client: ReturnType<typeof fakeClient>, navigate = jest.fn(), loadNames = jest.fn()) {
    const names: Record<string, string> = {minji: '민지', jihoon: '지훈'};
    return mountUI(
        <PointsTab
            client={client}
            teamId='team1'
            siteURL='http://localhost'
            navigate={navigate}
            nameOf={(id) => names[id] ?? ''}
            loadNames={loadNames}
        />,
    );
}

describe('points tab', () => {
    test('reads on mount and shows the balance and what is left, without a progress bar', async () => {
        const client = fakeClient();
        const ui = mountTab(client);
        expect(client.calls).toHaveLength(1);
        expect(client.calls[0].teamId).toBe('team1');
        expect(ui.container.querySelector('[aria-busy="true"]')).not.toBeNull();

        await answer(client.calls[0], points([]));

        const summary = ui.container.querySelector('.PointsTab__summary');
        expect(summary?.textContent).toBe('내 잔액120P이번 달 남은 한도 60P / 100P');
        expect(ui.container.querySelector('progress, [role="progressbar"]')).toBeNull();
        ui.unmount();
    });

    test('lists entries newest first: who, what, when, and the change by sign and words', async () => {
        const client = fakeClient();
        const loadNames = jest.fn();
        const ui = mountTab(client, jest.fn(), loadNames);

        await answer(client.calls[0], points([
            entry('l2', {kind: 'recognition_cancel', delta: -10, permalink: null}),
            entry('l1', {actor_id: 'jihoon', delta: 30}),
        ]));

        expect(loadNames).toHaveBeenCalledWith(['minji', 'jihoon']);
        const rows = Array.from(ui.container.querySelectorAll('.PointsTab__entry'));
        expect(rows.map((r) => r.textContent)).toEqual([
            '민지님의 칭찬 취소12월 16일−10P',
            '지훈님의 칭찬12월 16일+30P',
        ]);
        expect(rows[0].tagName).toBe('DIV');
        expect(rows[1].tagName).toBe('A');
        expect(rows[1].getAttribute('href')).toBe('http://localhost/dev/pl/card1');
        expect(ui.container.innerHTML).not.toMatch(/PointsTab__delta--/);
        ui.unmount();
    });

    test('names the item of an exchange and of its refund, without a link (018 contracts/ui.md §2)', async () => {
        const client = fakeClient();
        const loadNames = jest.fn();
        const ui = mountTab(client, jest.fn(), loadNames);

        await answer(client.calls[0], points([
            entry('l3', {kind: 'redemption_refund', delta: 50, actor_id: 'hr', recognition_id: null, permalink: null, reward_name: '커피 쿠폰'}),
            entry('l2', {kind: 'redemption', delta: -50, actor_id: 'me', recognition_id: null, permalink: null, reward_name: '커피 쿠폰'}),
            entry('l1'),
        ]));

        const rows = Array.from(ui.container.querySelectorAll('.PointsTab__entry'));
        expect(rows.map((r) => r.textContent)).toEqual([
            '교환 환불: 커피 쿠폰12월 16일+50P',
            '리워드 교환: 커피 쿠폰12월 16일−50P',
            '민지님의 칭찬12월 16일+10P',
        ]);
        expect(rows[0].tagName).toBe('DIV');
        expect(rows[1].tagName).toBe('DIV');
        expect(loadNames).toHaveBeenCalledWith(['minji']);
        ui.unmount();
    });

    test('a settlement after leaving says what it was and names no one (022)', async () => {
        const client = fakeClient();
        const loadNames = jest.fn();
        const ui = mountTab(client, jest.fn(), loadNames);
        await answer(client.calls[0], points([
            entry('l1', {kind: 'departed_settlement', delta: -80, actor_id: null, recognition_id: null, permalink: null}),
        ]));
        expect(ui.container.querySelector('.PointsTab__what')?.textContent).toBe('팀을 떠났을 때 정산');
        expect(ui.container.querySelector('.PointsTab__delta')?.textContent).toBe('−80P');
        expect(loadNames).not.toHaveBeenCalled();
        ui.unmount();
    });

    test('an award bonus names the award and no one (024 contracts/ui.md §8)', async () => {
        const client = fakeClient();
        const loadNames = jest.fn();
        const ui = mountTab(client, jest.fn(), loadNames);
        await answer(client.calls[0], points([
            entry('l1', {kind: 'award_bonus', delta: 50, actor_id: null, recognition_id: null, permalink: null, award_name: '이달의 동료'}),
        ]));
        expect(ui.container.querySelector('.PointsTab__what')?.textContent).toBe('시상 보너스 · 이달의 동료');
        expect(ui.container.querySelector('.PointsTab__delta')?.textContent).toBe('+50P');
        expect(loadNames).not.toHaveBeenCalled();
        ui.unmount();
    });

    test('an adjustment names the admin and the reason (019 contracts/ui.md §3)', async () => {
        const client = fakeClient();
        const loadNames = jest.fn();
        const ui = mountTab(client, jest.fn(), loadNames);
        await answer(client.calls[0], points([
            entry('l2', {kind: 'adjustment', delta: -5, actor_id: 'jihoon', recognition_id: null, permalink: null, reason: '중복 지급 회수'}),
            entry('l1', {kind: 'adjustment', delta: 10, actor_id: 'nobody', recognition_id: null, permalink: null, reason: '행사 상품 누락'}),
        ]));

        expect(loadNames).toHaveBeenCalledWith(['jihoon', 'nobody']);
        const rows = Array.from(ui.container.querySelectorAll('.PointsTab__entry'));
        expect(rows.map((r) => r.tagName)).toEqual(['DIV', 'DIV']);
        expect(rows[0].querySelector('.PointsTab__what')?.textContent).toBe('관리자 조정 · 지훈');
        expect(rows[0].querySelector('.PointsTab__reason')?.textContent).toBe('사유: 중복 지급 회수');
        expect(rows[0].querySelector('.PointsTab__delta')?.textContent).toBe('−5P');
        expect(rows[1].querySelector('.PointsTab__what')?.textContent).toBe('관리자 조정 · 알 수 없는 사용자');
        expect(rows[1].querySelector('.PointsTab__delta')?.textContent).toBe('+10P');
        ui.unmount();
    });

    test('an entry from another year shows its year', async () => {
        const now = jest.spyOn(Date, 'now').mockReturnValue(Date.UTC(2027, 0, 5, 3, 0));
        const client = fakeClient();
        const ui = mountTab(client);
        await answer(client.calls[0], points([
            entry('l2', {created_at: Date.UTC(2027, 0, 4, 3, 0)}),
            entry('l1'),
        ]));
        expect(Array.from(ui.container.querySelectorAll('.PointsTab__when')).map((w) => w.textContent)).toEqual([
            '1월 4일',
            '2026년 12월 16일',
        ]);
        ui.unmount();
        now.mockRestore();
    });

    test('a link opens the recognition inside the app', async () => {
        const client = fakeClient();
        const navigate = jest.fn();
        const ui = mountTab(client, navigate);
        await answer(client.calls[0], points([entry('l1')]));

        act(() => {
            ui.container.querySelector<HTMLAnchorElement>('a.PointsTab__entry')?.dispatchEvent(new MouseEvent('click', {bubbles: true, button: 0}));
        });

        expect(navigate).toHaveBeenCalledWith('/dev/pl/card1');
        ui.unmount();
    });

    test('names someone it cannot find plainly', async () => {
        const client = fakeClient();
        const ui = mountTab(client);
        await answer(client.calls[0], points([entry('l1', {actor_id: 'gone'})]));

        expect(ui.container.querySelector('.PointsTab__entry')?.textContent).toMatch(/^알 수 없는 사용자님의 칭찬/);
        ui.unmount();
    });

    test('says how points come when there are none yet', async () => {
        const client = fakeClient();
        const ui = mountTab(client);
        await answer(client.calls[0], points([]));

        expect(ui.container.querySelector('.PointsTab__empty')?.textContent).toBe('아직 받은 포인트가 없어요. 동료를 칭찬할 때 포인트를 함께 보낼 수 있어요.');
        ui.unmount();
    });

    test('reads more with the more button and keeps the summary fresh', async () => {
        const client = fakeClient();
        const ui = mountTab(client);
        await answer(client.calls[0], points([entry('l2')], '1002_l2'));

        act(() => {
            ui.buttonNamed('더 보기')?.click();
        });
        expect(client.calls[1].cursor).toBe('1002_l2');
        expect(ui.buttonNamed('불러오는 중…')).toBeDefined();
        await answer(client.calls[1], points([entry('l1')], '', 130));

        expect(ui.container.querySelectorAll('.PointsTab__entry')).toHaveLength(2);
        expect(ui.buttonNamed('더 보기')).toBeUndefined();
        expect(ui.container.querySelector('.PointsTab__balance')?.textContent).toBe('130P');
        ui.unmount();
    });

    test('shows what went wrong and tries again', async () => {
        const client = fakeClient();
        const ui = mountTab(client);
        await act(async () => {
            client.calls[0].answer.reject(Object.assign(new Error('x'), {body: {message: '서버 오류예요.'}}));
            await client.calls[0].answer.promise.catch(() => undefined);
        });

        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('포인트를 불러오지 못했어요. 서버 오류예요.');
        act(() => {
            ui.buttonNamed('다시 시도')?.click();
        });
        expect(client.calls).toHaveLength(2);
        expect(client.calls[1].cursor).toBeUndefined();
        ui.unmount();
    });
});

// specs/020-krw-settlement/contracts/ui.md §4: a team that turned points off.
describe('points tab with points off', () => {
    const notice = '포인트 사용이 꺼져 있어요. 잔액과 내역은 그대로 남아 있어요.';
    const off = (entries: PointEntry[], next = '', balance = 60): MyPoints => ({enabled: false, open_redemptions: 0, balance, entries, next_cursor: next});

    test('says points are off above the balance and the lines, without what is left this month', async () => {
        const client = fakeClient();
        const loadNames = jest.fn();
        const ui = mountTab(client, jest.fn(), loadNames);
        await answer(client.calls[0], off([entry('l2', {kind: 'adjustment', permalink: null, recognition_id: null, reason: '행사 상품 누락'})]));

        const tab = ui.container.querySelector('.PointsTab');
        expect(tab?.firstElementChild?.textContent).toBe(notice);
        expect(ui.container.querySelector('.PointsTab__balance')?.textContent).toBe('60P');
        expect(ui.container.querySelector('.PointsTab__remaining')).toBeNull();
        expect(ui.container.querySelector('.PointsTab__what')?.textContent).toBe('관리자 조정 · 민지');
        expect(ui.container.querySelector('.PointsTab__reason')?.textContent).toBe('사유: 행사 상품 누락');
        expect(loadNames).toHaveBeenCalledWith(['minji']);
        ui.unmount();
    });

    test('a balance without lines shows only the notice and the balance', async () => {
        const client = fakeClient();
        const ui = mountTab(client);
        await answer(client.calls[0], off([]));

        expect(ui.container.textContent).toContain(notice);
        expect(ui.container.querySelector('.PointsTab__balance')?.textContent).toBe('60P');
        expect(ui.container.querySelector('.PointsTab__empty')).toBeNull();
        expect(ui.container.querySelector('.PointsTab__entries')).toBeNull();
        ui.unmount();
    });

    test('reads more', async () => {
        const client = fakeClient();
        const ui = mountTab(client);
        await answer(client.calls[0], off([entry('l2')], '1002_l2'));
        act(() => ui.buttonNamed('더 보기')?.click());
        expect(client.calls[1].cursor).toBe('1002_l2');
        await answer(client.calls[1], off([entry('l1')]));

        expect(ui.container.querySelectorAll('.PointsTab__entry')).toHaveLength(2);
        expect(ui.buttonNamed('더 보기')).toBeUndefined();
        ui.unmount();
    });

    test('a team with points on has no notice', async () => {
        const client = fakeClient();
        const ui = mountTab(client);
        await answer(client.calls[0], points([entry('l1')]));

        expect(ui.container.textContent).not.toContain(notice);
        expect(ui.container.querySelector('.PointsTab__remaining')).not.toBeNull();
        ui.unmount();
    });
});
