import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import type {AdminPointEntry, DepartedPerson} from 'types/recognition';

import DepartedSection from './departed_section';

import {mountUI} from '../recognition_card/test_mount';

const person = (patch: Partial<DepartedPerson> = {}): DepartedPerson => ({
    user_id: 'u1',
    balance: 1080,
    krw_amount: 108000,
    left_at: Date.UTC(2026, 11, 18, 3),
    open_requests: 1,
    can_settle: true,
    ...patch,
});
const OTHER = person({user_id: 'me', balance: 5, krw_amount: null, left_at: null, open_requests: 0, can_settle: false});

const entry = (patch: Partial<AdminPointEntry> = {}): AdminPointEntry => ({
    id: 'l1',
    kind: 'recognition',
    delta: 30,
    actor_id: 's1',
    recognition_id: 'r1',
    permalink: 'http://localhost/team/pl/card1',
    private: false,
    created_at: Date.UTC(2026, 11, 17, 3),
    ...patch,
});

const list = (items: DepartedPerson[], cursor = '') => ({krw_value: 100, items, next_cursor: cursor});
const history = (entries: AdminPointEntry[], cursor = '') => ({user_id: 'u1', balance: 1080, redeemable: 1080, pending_recent: 0, entries, next_cursor: cursor});
const returned = () => new RecognitionApiError({id: 'rr.departed.returned', message: '지금은 팀에 있는 사람이에요.', status_code: 409});

describe('departed section', () => {
    let ui: ReturnType<typeof mountUI>;
    const loadNames = jest.fn();
    beforeEach(() => loadNames.mockClear());
    afterEach(() => ui?.unmount());

    const flush = () => act(async () => {
        await Promise.resolve();
        await Promise.resolve();
    });
    const mount = async (over: Partial<Record<keyof Client, jest.Mock>> = {}) => {
        const client = {
            getDeparted: jest.fn().mockResolvedValue(list([person(), OTHER])),
            getDepartedPoints: jest.fn().mockResolvedValue(history([entry()])),
            ...over,
        } as unknown as Client & Record<string, jest.Mock>;
        ui = mountUI(
            <DepartedSection
                client={client}
                teamID='t1'
                nameOf={(id) => ({u1: '준호', s1: '소라'}[id] ?? '')}
                loadNames={loadNames}
            />,
        );
        await flush();
        return client;
    };
    const clean = (el: Element | null) => (el?.textContent ?? '').replace(/\s+/g, ' ');
    const text = () => clean(ui.container);
    const rows = () => Array.from(ui.container.querySelectorAll('.PointsAdminTab__pair'));
    const click = async (el: HTMLElement | undefined | null) => {
        await act(() => {
            el?.click();
        });
        await flush();
    };
    const buttonIn = (el: Element | null, name: string) => Array.from(el?.querySelectorAll('button') ?? []).find((b) => b.textContent === name);
    const heading = () => ui.container.querySelector('h2');

    test('shows who left, what they still have and when they left', async () => {
        const client = await mount();
        expect(client.getDeparted).toHaveBeenCalledWith('t1', '');
        expect(text()).toContain('정산하기 전까지 그대로 있고');
        expect(rows()).toHaveLength(2);
        const first = clean(rows()[0]);
        expect(first).toContain('준호');
        expect(first).toContain('2026년 12월 18일 떠남');
        expect(first).toContain('1,080P · 108,000원');
        expect(first).toContain('처리 중인 교환 신청 1건');
        expect(loadNames).toHaveBeenCalledWith(['me', 'u1']);
    });

    test('leaves out what is unknown', async () => {
        await mount();
        const other = clean(rows()[1]);
        expect(other).toContain('알 수 없는 사용자');
        expect(other).toContain('5P');
        expect(other).not.toContain('원');
        expect(other).not.toContain('떠남');
        expect(other).not.toContain('교환 신청');
    });

    test('says when no one who left has points', async () => {
        await mount({getDeparted: jest.fn().mockResolvedValue(list([]))});
        expect(text()).toContain('포인트가 남은 떠난 사람이 없어요.');
    });

    test('a failed list can be read again, and focus stays in the section', async () => {
        const getDeparted = jest.fn().mockRejectedValueOnce(new Error('x')).mockResolvedValue(list([person()]));
        await mount({getDeparted});
        expect(document.activeElement).not.toBe(heading());
        expect(text()).toContain('목록을 불러오지 못했어요.');
        await click(ui.buttonNamed('다시 시도'));
        expect(rows()).toHaveLength(1);
        expect(document.activeElement).toBe(heading());
    });

    test('more people follow, each shown once', async () => {
        const getDeparted = jest.fn().
            mockResolvedValueOnce(list([person()], 'c1')).
            mockRejectedValueOnce(new Error('x')).
            mockResolvedValueOnce(list([person(), OTHER]));
        await mount({getDeparted});
        await click(ui.buttonNamed('더 보기'));
        expect(clean(ui.container.querySelector('[role="alert"]'))).toBe('목록을 더 불러오지 못했어요.');
        await click(ui.buttonNamed('더 보기'));
        expect(getDeparted).toHaveBeenLastCalledWith('t1', 'c1');
        expect(rows()).toHaveLength(2);
        expect(ui.buttonNamed('더 보기')).toBeUndefined();
    });

    test('opens the history of a person, a page at a time', async () => {
        const getDepartedPoints = jest.fn().
            mockResolvedValueOnce(history([entry()], 'c1')).
            mockRejectedValueOnce(new Error('x')).
            mockResolvedValueOnce(history([entry({id: 'l2', kind: 'adjustment', delta: -5, reason: '중복', permalink: null})]));
        await mount({getDepartedPoints});
        const toggle = buttonIn(rows()[0], '내역 보기')!;
        expect(toggle.getAttribute('aria-expanded')).toBe('false');
        expect(clean(document.getElementById(toggle.getAttribute('aria-describedby')!))).toBe('준호');
        await click(toggle);
        expect(getDepartedPoints).toHaveBeenCalledWith('t1', 'u1', '');
        expect(toggle.getAttribute('aria-expanded')).toBe('true');
        expect(toggle.textContent).toBe('내역 접기');
        expect(loadNames).toHaveBeenCalledWith(['s1']);
        const panel = document.getElementById(toggle.getAttribute('aria-controls')!)!;
        expect(clean(panel)).toContain('칭찬 받음 · 소라');
        expect(clean(panel)).toContain('+30P');

        await click(buttonIn(panel, '더 보기'));
        expect(clean(panel.querySelector('[role="alert"]'))).toBe('포인트 내역을 불러오지 못했어요.');
        await click(buttonIn(panel, '다시 시도'));
        expect(getDepartedPoints).toHaveBeenLastCalledWith('t1', 'u1', 'c1');
        expect(panel.querySelectorAll('li')).toHaveLength(2);
        expect(clean(panel)).toContain('사유: 중복');

        await click(toggle);
        await click(toggle);
        expect(getDepartedPoints).toHaveBeenCalledTimes(3);
    });

    test('someone without history says so', async () => {
        await mount({getDepartedPoints: jest.fn().mockResolvedValue(history([]))});
        await click(buttonIn(rows()[0], '내역 보기'));
        expect(clean(rows()[0])).toContain('아직 포인트 내역이 없어요.');
    });

    test('someone who came back says so and reads the list again', async () => {
        const client = await mount({getDepartedPoints: jest.fn().mockRejectedValue(returned())});
        await click(buttonIn(rows()[0], '내역 보기'));
        expect(clean(rows()[0])).toContain('지금은 팀에 있는 사람이에요.');
        await click(buttonIn(rows()[0], '다시 시도'));
        expect(client.getDeparted).toHaveBeenCalledTimes(2);
        expect(document.activeElement).toBe(heading());
    });
});
