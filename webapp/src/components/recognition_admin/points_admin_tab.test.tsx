import type Client from 'client/api';
import React, {act} from 'react';

import type {AdminPointEntry, PersonPoints} from 'types/recognition';

import PointsAdminTab from './points_admin_tab';

import {mountUI} from '../recognition_card/test_mount';

const mockAutocompleteUsers = jest.fn();
jest.mock('mattermost-redux/client', () => ({
    Client4: {autocompleteUsers: (...args: unknown[]) => mockAutocompleteUsers(...args)},
}));

// The dialog renders in place: Escape hides it, and it reports when it has opened.
jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const {useEffect} = jest.requireActual('react');
    const Modal = ({show, onHide, onEntered, children}: {show: boolean; onHide: () => void; onEntered?: () => void; children?: React.ReactNode}) => {
        useEffect(() => {
            if (show) {
                onEntered?.();
            }
        }, [show]); // eslint-disable-line react-hooks/exhaustive-deps
        if (!show) {
            return null;
        }
        return (
            <div
                data-modal='true'
                onKeyDown={(e) => e.key === 'Escape' && onHide()}
            >
                {children}
            </div>
        );
    };
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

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
        getMutualPairs: jest.fn().mockResolvedValue({items: [], next_cursor: ''}),
        getDeparted: jest.fn().mockResolvedValue({krw_value: null, items: [], next_cursor: ''}),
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
    test('adjusts the points: the new line on top, the new balance, and an announcement', async () => {
        const result = {
            user_id: 'u1',
            balance: 70,
            redeemable: 50,
            entry: entry({id: 'l9', kind: 'adjustment', delta: 10, actor_id: 'a1', recognition_id: null, permalink: null, reason: '누락분'}),
        };
        const client = fakeClient({adjustPoints: jest.fn().mockResolvedValue(result)});
        await choose(client);
        const opener = Array.from(ui.container.querySelectorAll('button')).find((b) => b.textContent === '포인트 조정')!;
        expect(opener).toBeTruthy();

        await act(() => {
            opener.click();
        });
        expect(ui.container.querySelector('[data-modal] h2')?.textContent).toBe('포인트 조정 · 준호');

        // Closing without adjusting goes back to the button.
        await act(() => {
            ui.container.querySelector('[data-modal]')!.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}));
        });
        expect(ui.container.querySelector('[data-modal]')).toBeNull();
        expect(document.activeElement).toBe(opener);

        await act(() => {
            opener.click();
        });
        const set = (sel: string, value: string) => act(() => {
            const el = ui.container.querySelector(sel) as HTMLInputElement | HTMLTextAreaElement;
            const proto = el instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
            Object.getOwnPropertyDescriptor(proto, 'value')?.set?.call(el, value);
            el.dispatchEvent(new Event('input', {bubbles: true}));
        });
        await set('#rr-adjust-amount', '10');
        await set('#rr-adjust-reason', '누락분');
        expect(ui.container.querySelector('[data-modal]')?.textContent).toContain('조정 뒤 포인트 70P');
        await act(() => {
            (ui.container.querySelector('[data-modal] button[type="submit"]') as HTMLButtonElement).click();
        });
        await flush();

        expect(client.adjustPoints).toHaveBeenCalledWith('t1', expect.objectContaining({user_id: 'u1', delta: 10, reason: '누락분'}));
        expect(ui.container.querySelector('[data-modal]')).toBeNull();
        expect(rows()[0]).toContain('관리자 조정 · 하준');
        expect(rows()[0]).toContain('사유: 누락분');
        expect(rows()).toHaveLength(6);
        expect(text()).toContain('잔액 70P · 지금 쓸 수 있는 포인트 50P');
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('준호 님의 포인트를 10P 늘렸어요.');
        expect(document.activeElement).toBe(opener);
    });
});

const AUDIT = {
    items: [
        {id: 'x2', actor_id: 'a1', subject_id: 'm1', category: 'settings', action: 'reward_manager_added', entity_type: 'team_settings', entity_id: 't1', detail: {}, created_at: Date.UTC(2026, 11, 18, 2, 10)},
        {id: 'x1', actor_id: null, subject_id: 'u1', category: 'recognition', action: 'recognition_hidden', entity_type: 'recognition', entity_id: 'r1', detail: {}, created_at: Date.UTC(2026, 11, 17, 6)},
    ],
    next_cursor: '',
};

describe('points admin tab: audit log', () => {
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
                nameOf={(id) => ({a1: '하준', m1: '민지', u1: '준호'}[id] ?? '')}
                loadNames={loadNames}
            />,
        );
        await flush();
    };
    const section = () => ui.container.querySelector('.PointsAdminTab__audit') as HTMLElement;
    const auditText = () => (section().textContent ?? '').replace(/\s+/g, ' ');
    const auditRows = () => Array.from(section().querySelectorAll('.PointsAdminTab__auditLine')).map((r) => (r.textContent ?? '').replace(/\s+/g, ' '));
    const buttonIn = (text: string) => Array.from(section().querySelectorAll('button')).find((b) => b.textContent === text);
    const chips = () => Array.from(section().querySelectorAll('.PointsAdminTab__chip')).map((c) => [c.textContent, c.getAttribute('aria-pressed')]);
    const click = async (el: HTMLElement | undefined | null) => {
        await act(() => {
            el?.click();
        });
        await flush();
    };
    const choosePerson = async () => {
        const input = section().querySelector('#rr-audit-person') as HTMLInputElement;
        await act(() => {
            input.focus();
        });
        await act(() => {
            Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(input, 'jun');
            input.dispatchEvent(new Event('input', {bubbles: true}));
        });
        await flush();
        await click(section().querySelector('#rr-audit-person-option-0') as HTMLElement);
    };

    test('shows the newest lines with who did what, and that nothing older than 019 is kept', async () => {
        const client = fakeClient({getAuditLines: jest.fn().mockResolvedValue(AUDIT)});
        await mount(client);
        expect(client.getAuditLines).toHaveBeenCalledWith('t1', {}, '');
        expect(auditText()).toContain('감사 기록');
        const r = auditRows();
        expect(r).toHaveLength(2);
        expect(r[0]).toContain('하준');
        expect(r[0]).toContain('리워드 담당자에 민지 님을 더했어요');
        expect(r[1]).toContain('시스템');
        expect(r[1]).toContain('카드가 지워져 준호 님이 받은 칭찬을 숨겼어요');
        expect(section().querySelector('.PointsAdminTab__auditLine time')?.getAttribute('dateTime')).toBe(new Date(AUDIT.items[0].created_at).toISOString());
        expect(loadNames).toHaveBeenCalledWith(['a1', 'm1', 'u1']);
        expect(auditText()).toContain('019 이전 기록은 없어요.');
    });

    test('kind chips pick one kind at a time and read from the start', async () => {
        const client = fakeClient({getAuditLines: jest.fn().mockResolvedValue(AUDIT)});
        await mount(client);
        expect(chips()).toEqual([
            ['전체', 'true'], ['잔액 조정', 'false'], ['설정', 'false'], ['리워드 항목', 'false'], ['교환 신청', 'false'], ['칭찬 숨김', 'false'], ['검토', 'false'], ['떠난 사람 정산', 'false'], ['시상', 'false'],
        ]);
        await click(buttonIn('교환 신청'));
        expect(client.getAuditLines).toHaveBeenLastCalledWith('t1', {category: 'redemption'}, '');
        expect(chips().filter(([, pressed]) => pressed === 'true')).toEqual([['교환 신청', 'true']]);
        await click(buttonIn('전체'));
        expect(client.getAuditLines).toHaveBeenLastCalledWith('t1', {}, '');
    });

    test('filters by a person, together with the kind, and clears the person', async () => {
        const client = fakeClient({getAuditLines: jest.fn().mockResolvedValue(AUDIT)});
        await mount(client);
        await click(buttonIn('설정'));
        await choosePerson();
        expect(client.getAuditLines).toHaveBeenLastCalledWith('t1', {category: 'settings', userID: 'u1'}, '');
        await click(buttonIn('사람 거르기 지우기'));
        expect(client.getAuditLines).toHaveBeenLastCalledWith('t1', {category: 'settings'}, '');
        expect(buttonIn('사람 거르기 지우기')).toBeUndefined();
    });

    test('shows more lines from the cursor, keeping the filter', async () => {
        const client = fakeClient({
            getAuditLines: jest.fn().
                mockResolvedValueOnce({...AUDIT, items: AUDIT.items.slice(0, 1), next_cursor: 'c1'}).
                mockResolvedValueOnce({...AUDIT, items: AUDIT.items.slice(1), next_cursor: ''}),
        });
        await mount(client);
        expect(auditRows()).toHaveLength(1);
        await click(buttonIn('더 보기'));
        expect(client.getAuditLines).toHaveBeenLastCalledWith('t1', {}, 'c1');
        expect(auditRows()).toHaveLength(2);
        expect(buttonIn('더 보기')).toBeUndefined();
    });

    test('says when there is nothing yet', async () => {
        await mount(fakeClient());
        expect(auditText()).toContain('아직 기록이 없어요.');
        expect(auditText()).toContain('019 이전 기록은 없어요.');
    });

    test('says when the log could not be read and tries again', async () => {
        const client = fakeClient({getAuditLines: jest.fn().mockRejectedValueOnce(new Error('down')).mockResolvedValueOnce(AUDIT)});
        await mount(client);
        expect(auditText()).toContain('감사 기록을 불러오지 못했어요.');
        await click(buttonIn('다시 시도'));
        expect(auditRows()).toHaveLength(2);
    });

    test('says when more lines could not be read', async () => {
        const client = fakeClient({
            getAuditLines: jest.fn().
                mockResolvedValueOnce({...AUDIT, next_cursor: 'c1'}).
                mockRejectedValueOnce(new Error('down')),
        });
        await mount(client);
        await click(buttonIn('더 보기'));
        expect(auditRows()).toHaveLength(2);
        expect(section().querySelector('[role="alert"]')?.textContent).toBe('기록을 더 불러오지 못했어요.');
    });

    test('reads the log again after an adjustment', async () => {
        const result = {
            user_id: 'u1',
            balance: 70,
            redeemable: 50,
            entry: entry({id: 'l9', kind: 'adjustment', delta: 10, actor_id: 'a1', recognition_id: null, permalink: null, reason: '누락분'}),
        };
        const getAuditLines = jest.fn().mockResolvedValue(AUDIT);
        const client = fakeClient({getAuditLines, adjustPoints: jest.fn().mockResolvedValue(result)});
        await mount(client);
        const personInput = ui.container.querySelector('#rr-points-person') as HTMLInputElement;
        await act(() => {
            personInput.focus();
        });
        await act(() => {
            Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(personInput, 'jun');
            personInput.dispatchEvent(new Event('input', {bubbles: true}));
        });
        await flush();
        await click(ui.container.querySelector('#rr-points-person-option-0') as HTMLElement);
        await click(ui.buttonNamed('포인트 조정'));
        const set = (sel: string, value: string) => act(() => {
            const el = ui.container.querySelector(sel) as HTMLInputElement | HTMLTextAreaElement;
            const proto = el instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
            Object.getOwnPropertyDescriptor(proto, 'value')?.set?.call(el, value);
            el.dispatchEvent(new Event('input', {bubbles: true}));
        });
        await set('#rr-adjust-amount', '10');
        await set('#rr-adjust-reason', '누락분');
        const before = getAuditLines.mock.calls.length;
        await click(ui.container.querySelector('[data-modal] button[type="submit"]') as HTMLButtonElement);
        expect(getAuditLines.mock.calls.length).toBe(before + 1);
        expect(client.getAuditLines).toHaveBeenLastCalledWith('t1', {}, '');
    });

    test('names both people of a review', async () => {
        const review = {id: 'x3', actor_id: 'a1', subject_id: 'm1', category: 'review', action: 'mutual_reviewed', entity_type: 'user', entity_id: 'u1', detail: {count_ab: 3, count_ba: 2}, created_at: 1};
        await mount(fakeClient({getAuditLines: jest.fn().mockResolvedValue({items: [review], next_cursor: ''})}));
        expect(loadNames).toHaveBeenCalledWith(['a1', 'm1', 'u1']);
        expect(auditRows()[0]).toContain('민지 님과 준호 님이 주고받은 칭찬 5회를 확인했어요');
    });

    test('a review is announced and reads the audit log again', async () => {
        const pair = {user_a: 'm1', user_b: 'u1', count_ab: 3, points_ab: 60, count_ba: 2, points_ba: 40, last_at: 900, can_review: true};
        const getAuditLines = jest.fn().mockResolvedValue(AUDIT);
        await mount(fakeClient({
            getAuditLines,
            getMutualPairs: jest.fn().mockResolvedValue({items: [pair], next_cursor: ''}),
            reviewMutualPair: jest.fn().mockResolvedValue(undefined),
        }));
        await click(ui.buttonNamed('확인함으로 표시'));
        await click(ui.container.querySelector('[data-modal] button[type="submit"]') as HTMLButtonElement);
        expect(getAuditLines).toHaveBeenCalledTimes(2);
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('민지 님과 준호 님을 확인함으로 표시했어요.');
    });

    test('a settlement is announced and reads the audit log again', async () => {
        const left = {user_id: 'm1', balance: 80, krw_amount: null, left_at: null, open_requests: 0, can_settle: true};
        const getAuditLines = jest.fn().mockResolvedValue(AUDIT);
        await mount(fakeClient({
            getAuditLines,
            getDeparted: jest.fn().mockResolvedValue({krw_value: null, items: [left], next_cursor: ''}),
            settleDeparted: jest.fn().mockResolvedValue(undefined),
        }));
        await click(ui.buttonNamed('정산하기'));
        await click(ui.container.querySelector('[data-modal] input[type="radio"]') as HTMLInputElement);
        await click(ui.container.querySelector('[data-modal] button[type="submit"]') as HTMLButtonElement);
        expect(getAuditLines).toHaveBeenCalledTimes(2);
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('민지 님의 80P를 정산했어요.');
    });
});
