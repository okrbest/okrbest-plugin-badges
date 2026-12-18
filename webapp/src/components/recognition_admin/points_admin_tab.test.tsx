import type Client from 'client/api';
import React, {act} from 'react';

import type {AdminPointEntry, PersonPoints} from 'types/recognition';

import PointsAdminTab from './points_admin_tab';

import {mountUI} from '../recognition_card/test_mount';

const mockAutocompleteUsers = jest.fn();
jest.mock('mattermost-redux/client', () => ({
    Client4: {autocompleteUsers: (...args: unknown[]) => mockAutocompleteUsers(...args)},
}));

const PEOPLE = [
    {id: 'u1', username: 'junho', first_name: '준호'},
    {id: 'bot1', username: 'helper', first_name: '도우미', is_bot: true},
    {id: 'g1', username: 'guest', first_name: '손님', roles: 'system_guest'},
];

const entry = (patch: Partial<AdminPointEntry>): AdminPointEntry => ({
    id: 'l1',
    kind: 'recognition',
    delta: 30,
    actor_id: 's1',
    recognition_id: 'r1',
    permalink: 'http://localhost/team/pl/card1',
    private: false,
    created_at: Date.UTC(2026, 11, 17, 2),
    ...patch,
});

const PAGE: PersonPoints = {
    user_id: 'u1',
    balance: 60,
    redeemable: 40,
    pending_recent: 20,
    entries: [
        entry({id: 'l5', kind: 'adjustment', delta: 10, actor_id: 'a1', recognition_id: null, permalink: null, reason: '행사 상품 누락'}),
        entry({id: 'l4', kind: 'redemption', delta: -50, actor_id: 'u1', recognition_id: null, permalink: null, reward_name: '커피 쿠폰'}),
        entry({id: 'l3', kind: 'recognition', delta: 20, actor_id: null, recognition_id: null, permalink: null, private: true}),
        entry({id: 'l2', kind: 'recognition_cancel', delta: -5, actor_id: null, recognition_id: null, permalink: null, private: true}),
        entry({id: 'l1'}),
    ],
    next_cursor: '',
};

const flush = () => act(async () => {
    await Promise.resolve();
    await Promise.resolve();
});

function fakeClient(over: Partial<Record<keyof Client, jest.Mock>> = {}) {
    return {
        getPersonPoints: jest.fn().mockResolvedValue(PAGE),
        getAuditLines: jest.fn().mockResolvedValue({items: [], next_cursor: ''}),
        ...over,
    } as unknown as Client & Record<string, jest.Mock>;
}

describe('points admin tab: one person', () => {
    let ui: ReturnType<typeof mountUI>;
    const loadNames = jest.fn();
    beforeEach(() => {
        loadNames.mockClear();
        mockAutocompleteUsers.mockReset();
        mockAutocompleteUsers.mockResolvedValue({users: PEOPLE});
    });
    afterEach(() => ui?.unmount());

    const mount = async (client: Client) => {
        ui = mountUI(
            <PointsAdminTab
                client={client}
                teamID='t1'
                nameOf={(id) => ({s1: '소라', a1: '하준'}[id] ?? '')}
                loadNames={loadNames}
            />,
        );
        await flush();
    };
    const text = () => (ui.container.textContent ?? '').replace(/\s+/g, ' ');
    const personInput = () => ui.container.querySelector('#rr-points-person') as HTMLInputElement;
    const options = () => Array.from(ui.container.querySelectorAll('#rr-points-person-listbox [role="option"]')).map((o) => o.textContent);
    const search = async (value: string) => {
        await act(() => {
            personInput().focus();
        });
        await act(() => {
            const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
            setter?.call(personInput(), value);
            personInput().dispatchEvent(new Event('input', {bubbles: true}));
        });
        await flush();
    };
    const choose = async (client: Client) => {
        await mount(client);
        await search('jun');
        await act(() => {
            (ui.container.querySelector('#rr-points-person-option-0') as HTMLElement).click();
        });
        await flush();
    };
    const rows = () => Array.from(ui.container.querySelectorAll('.PointsAdminTab__entry')).map((r) => (r.textContent ?? '').replace(/\s+/g, ' '));

    test('asks to find a member before showing anything about one', async () => {
        const client = fakeClient();
        await mount(client);
        expect(text()).toContain('한 사람의 포인트');
        expect(text()).toContain('구성원을 찾으면 잔액과 포인트 내역이 보여요.');
        expect(client.getPersonPoints).not.toHaveBeenCalled();
    });

    test('searches the team and leaves out bots and guests', async () => {
        await mount(fakeClient());
        await search('jun');
        expect(mockAutocompleteUsers).toHaveBeenLastCalledWith('jun', 't1', '');
        expect(options()).toEqual(['준호@junho']);
    });

    test('shows the chosen person’s balance and history, newest first', async () => {
        const client = fakeClient();
        await choose(client);
        expect(client.getPersonPoints).toHaveBeenCalledWith('t1', 'u1', '');
        expect(text()).toContain('준호 (@junho)');
        expect(text()).toContain('잔액 60P · 지금 쓸 수 있는 포인트 40P');
        expect(loadNames).toHaveBeenCalledWith(['a1', 's1']);

        const r = rows();
        expect(r).toHaveLength(5);
        expect(r[0]).toContain('관리자 조정 · 하준');
        expect(r[0]).toContain('사유: 행사 상품 누락');
        expect(r[0]).toContain('+10P');
        expect(r[1]).toContain('리워드 교환: 커피 쿠폰');
        expect(r[1]).toContain('\u221250P');
        expect(r[2]).toContain('감사 메시지 받음');
        expect(r[2]).toContain('+20P');
        expect(r[3]).toContain('감사 메시지 취소');
        expect(r[4]).toContain('칭찬 받음 · 소라');
        expect(r[4]).toContain('카드 보기');
        const link = ui.container.querySelector('.PointsAdminTab__entry a') as HTMLAnchorElement;
        expect(link.getAttribute('href')).toBe('http://localhost/team/pl/card1');
    });

    test('a thank-you message line names no one and links nothing', async () => {
        await choose(fakeClient());
        const row = ui.container.querySelectorAll('.PointsAdminTab__entry')[2];
        expect(row.querySelector('a')).toBeNull();
        expect(row.textContent).not.toContain('소라');
    });

    test('shows more history from the cursor', async () => {
        const client = fakeClient({
            getPersonPoints: jest.fn().
                mockResolvedValueOnce({...PAGE, entries: PAGE.entries.slice(0, 2), next_cursor: 'c1'}).
                mockResolvedValueOnce({...PAGE, entries: PAGE.entries.slice(2), next_cursor: ''}),
        });
        await choose(client);
        expect(rows()).toHaveLength(2);
        await act(() => {
            ui.buttonNamed('더 보기')?.click();
        });
        await flush();
        expect(client.getPersonPoints).toHaveBeenLastCalledWith('t1', 'u1', 'c1');
        expect(rows()).toHaveLength(5);
        expect(ui.buttonNamed('더 보기')).toBeUndefined();
    });

    test('says when the history could not be read and tries again', async () => {
        const client = fakeClient({getPersonPoints: jest.fn().mockRejectedValueOnce(new Error('down')).mockResolvedValueOnce(PAGE)});
        await choose(client);
        expect(text()).toContain('포인트 내역을 불러오지 못했어요.');
        await act(() => {
            ui.buttonNamed('다시 시도')?.click();
        });
        await flush();
        expect(rows()).toHaveLength(5);
    });

    test('says when there is no history yet', async () => {
        await choose(fakeClient({getPersonPoints: jest.fn().mockResolvedValue({...PAGE, balance: 0, redeemable: 0, pending_recent: 0, entries: []})}));
        expect(text()).toContain('아직 포인트 내역이 없어요.');
    });
});
