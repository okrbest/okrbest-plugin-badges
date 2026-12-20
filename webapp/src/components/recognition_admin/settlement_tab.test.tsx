import {RecognitionApiError} from 'client/api';
import type Client from 'client/api';
import React, {act} from 'react';
import {saveFile} from 'utils/download';

import type {Payout, Settlement} from 'types/recognition';

import SettlementTab from './settlement_tab';

import {deferred, mountUI} from '../recognition_card/test_mount';

jest.mock('mattermost-redux/client', () => ({Client4: {getOptions: (options: unknown) => options}}));
jest.mock('utils/download', () => ({saveFile: jest.fn()}));

const payout = (patch: Partial<Payout> = {}): Payout => ({
    id: 'p1',
    fulfilled_date: '2026-11-28',
    user: {id: 'u1', username: 'minsu', display_name: '김민수', org_unit_name: '개발팀'},
    reward_name: '커피 쿠폰',
    price: 40,
    krw_status: 'recorded',
    krw_value: 100,
    krw_amount: 4000,
    ...patch,
});

const settlement = (patch: Partial<Settlement> = {}): Settlement => ({
    month: '2026-12',
    first_month: '2026-10',
    current_month: '2026-12',
    krw_value: 120,
    outstanding: {points: 12340, krw_amount: 1480800},
    pending: {
        requested: {count: 2, points: 80, krw_amount: 9600},
        approved: {count: 3, points: 120, krw_amount: 14400},
    },
    paid: {count: 3, points: 120, krw_amount: 4000, unknown_count: 1, none_count: 1},
    items: [
        payout(),
        payout({id: 'p2', fulfilled_date: '2026-11-03', user: {id: 'u2', username: 'younghee', display_name: '이영희', org_unit_name: null}, krw_status: 'unknown', krw_value: null, krw_amount: null}),
        payout({id: 'p3', fulfilled_date: '2026-11-01', user: {id: 'gone1', username: '', display_name: '', org_unit_name: null}, krw_status: 'none', krw_value: null, krw_amount: null}),
    ],
    next_cursor: '',
    ...patch,
});

const EMPTY = settlement({month: '2026-11', paid: {count: 0, points: 0, krw_amount: null, unknown_count: 0, none_count: 0}, items: []});

const flush = () => act(async () => {
    await Promise.resolve();
    await Promise.resolve();
});

function fakeClient(over: Partial<Record<keyof Client, jest.Mock>> = {}) {
    return {
        getSettlement: jest.fn().mockResolvedValue(settlement()),
        getSettlementPayouts: jest.fn(),
        ...over,
    } as unknown as Client & Record<string, jest.Mock>;
}

describe('settlement tab', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    const mount = async (client: Client) => {
        ui = mountUI(
            <SettlementTab
                client={client}
                teamID='t1'
            />,
        );
        await flush();
    };
    const textOf = (selector: string) => (ui.container.querySelector(selector)?.textContent ?? '').replace(/\s+/g, ' ');
    const owed = () => textOf('[aria-labelledby="rr-settlement-owed-heading"]');
    const paid = () => textOf('[aria-labelledby="rr-settlement-paid-heading"]');
    const select = () => ui.container.querySelector('select') as HTMLSelectElement;
    const pick = async (month: string) => {
        await act(async () => {
            const setter = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value')?.set;
            setter?.call(select(), month);
            select().dispatchEvent(new Event('change', {bubbles: true}));
        });
        await flush();
    };
    const click = async (name: string) => {
        await act(async () => ui.buttonNamed(name)?.click());
        await flush();
    };
    const rows = () => Array.from(ui.container.querySelectorAll('tbody tr')).map((r) => Array.from(r.children).map((c) => c.textContent));

    test('says what people who left still have, only when there is some (022)', async () => {
        await mount(fakeClient());
        expect(owed()).not.toContain('떠난 사람');
        ui.unmount();
        await mount(fakeClient({getSettlement: jest.fn().mockResolvedValue(settlement({departed: {points: 300, krw_amount: 36000}}))}));
        expect(Array.from(ui.container.querySelectorAll('dt')).map((d) => d.textContent).slice(0, 2)).toEqual(['미교환 잔액', '그중 떠난 사람 몫']);
        expect(ui.container.querySelectorAll('dd')[1].textContent).toBe('300P · 36,000원');
    });

    test('names a payment to someone who left (022)', async () => {
        await mount(fakeClient({getSettlement: jest.fn().mockResolvedValue(settlement({items: [payout({reward_name: '', departed: true}), payout({id: 'p2'})]}))}));
        expect(Array.from(ui.container.querySelectorAll('.SettlementTab__reward')).map((d) => d.textContent)).toEqual(['떠난 사람 정산', '커피 쿠폰']);
    });

    test('keeps what is owed now apart from what was paid in the month', async () => {
        const client = fakeClient();
        await mount(client);
        expect(client.getSettlement).toHaveBeenCalledWith('t1', '');
        for (const part of ['12,340P · 1,480,800원', '2건 · 80P · 9,600원', '3건 · 120P · 14,400원', '지금 1P 원화 가치(120원)']) {
            expect(owed()).toContain(part);
        }
        expect(paid()).toContain('지급 완료 3건 · 120P · 4,000원');
        expect(paid()).toContain('원화 합계에서 당시 가치 미상 1건, 원화 가치 없음 1건을 뺐어요.');
        expect(ui.container.textContent).toContain('근로소득으로 과세될 수 있어요');
    });

    test('lists the payouts in a table, with a word where there is no won amount', async () => {
        await mount(fakeClient());
        expect(Array.from(ui.container.querySelectorAll('th[scope="col"]')).map((h) => h.textContent)).toEqual(['지급일', '받은 사람', '항목', '포인트', '원화']);
        expect(rows()).toEqual([
            ['11월 28일', '김민수 (@minsu)개발팀', '커피 쿠폰', '40P', '4,000원1P 100원'],
            ['11월 3일', '이영희 (@younghee)', '커피 쿠폰', '40P', '당시 가치 미상'],
            ['11월 1일', 'gone1', '커피 쿠폰', '40P', '원화 가치 없음'],
        ]);
        const scroller = ui.container.querySelector('table')?.parentElement;
        expect(scroller?.getAttribute('tabindex')).toBe('0');
        expect(scroller?.getAttribute('role')).toBe('region');
        expect(scroller?.getAttribute('aria-label')).toBeTruthy();
    });

    test('shows the team date whatever the viewer time zone is', async () => {
        // The date names a day, so it must not move with the zone Intl uses by default.
        const real = Intl.DateTimeFormat;
        const zoned = class extends real {
            constructor(locale?: string | string[], options?: Intl.DateTimeFormatOptions) {
                super(locale, {timeZone: 'America/Los_Angeles', ...options});
            }
        } as unknown as typeof Intl.DateTimeFormat;
        Intl.DateTimeFormat = zoned;
        try {
            await mount(fakeClient({getSettlement: jest.fn().mockResolvedValue(settlement({items: [payout({fulfilled_date: '2026-11-01'})]}))}));
            expect(rows()[0][0]).toBe('11월 1일');
            expect(select().options[0].textContent).toBe('2026년 12월');
        } finally {
            Intl.DateTimeFormat = real;
        }
    });

    test('offers every month from now back to the first delivery', async () => {
        await mount(fakeClient({getSettlement: jest.fn().mockResolvedValue(settlement({month: '2027-02', current_month: '2027-02', first_month: '2026-11'}))}));
        expect(Array.from(select().options).map((o) => [o.value, o.textContent])).toEqual([
            ['2027-02', '2027년 2월'], ['2027-01', '2027년 1월'], ['2026-12', '2026년 12월'], ['2026-11', '2026년 11월'],
        ]);
        expect(select().value).toBe('2027-02');
        expect(textOf(`label[for="${select().id}"]`)).toBe('달');
    });

    test('a team that never delivered has this month only', async () => {
        await mount(fakeClient({getSettlement: jest.fn().mockResolvedValue({...EMPTY, month: '2026-12', first_month: null})}));
        expect(select().options).toHaveLength(1);
        expect(paid()).toContain('이 달에 지급한 리워드가 없어요.');
        expect(ui.container.querySelector('table')).toBeNull();
        expect(paid()).not.toContain('지급 완료');
    });

    test('leaves out a kind of excluded line that has none, and an unknown won sum', async () => {
        await mount(fakeClient({getSettlement: jest.fn().mockResolvedValue(settlement({paid: {count: 2, points: 80, krw_amount: null, unknown_count: 2, none_count: 0}}))}));
        expect(paid()).toContain('지급 완료 2건 · 80P');
        expect(paid()).not.toContain('80P ·');
        expect(paid()).toContain('원화 합계에서 당시 가치 미상 2건을 뺐어요.');
        ui.unmount();

        await mount(fakeClient({getSettlement: jest.fn().mockResolvedValue(settlement({paid: {count: 2, points: 80, krw_amount: 10, unknown_count: 0, none_count: 1}}))}));
        expect(paid()).toContain('원화 합계에서 원화 가치 없음 1건을 뺐어요.');
        ui.unmount();

        await mount(fakeClient({getSettlement: jest.fn().mockResolvedValue(settlement({paid: {count: 2, points: 80, krw_amount: 8000, unknown_count: 0, none_count: 0}}))}));
        expect(paid()).not.toContain('뺐어요');
    });

    test('without a won value now, points stand alone and the kept amounts stay', async () => {
        await mount(fakeClient({getSettlement: jest.fn().mockResolvedValue(settlement({
            krw_value: null,
            outstanding: {points: 12340, krw_amount: null},
            pending: {requested: {count: 2, points: 80, krw_amount: null}, approved: {count: 3, points: 120, krw_amount: null}},
        }))}));
        expect(owed()).toContain('설정에서 1P 원화 가치를 정하면 원화로도 보여요.');
        expect(owed().replace('1P 원화', '')).not.toMatch(/원화 가치\(|[0-9]원/);
        expect(paid()).toContain('4,000원');
    });

    test('choosing a month waits only below, then says what came', async () => {
        const next = deferred<Settlement>();
        const client = fakeClient({getSettlement: jest.fn().mockResolvedValueOnce(settlement()).mockReturnValueOnce(next.promise)});
        await mount(client);
        const live = () => textOf('[aria-live="polite"]');
        expect(live()).toBe('');
        await pick('2026-11');
        expect(client.getSettlement).toHaveBeenLastCalledWith('t1', '2026-11');
        expect(owed()).toContain('12,340P');
        expect(ui.container.querySelector('table')).toBeNull();
        expect(ui.container.querySelector('.RecognitionAdmin__skeleton')).not.toBeNull();
        expect(select().value).toBe('2026-11');
        await act(async () => next.resolve(settlement({month: '2026-11', paid: {count: 1, points: 40, krw_amount: 4000, unknown_count: 0, none_count: 0}, items: [payout()]})));
        expect(rows()).toHaveLength(1);
        expect(live()).toContain('2026년 11월');
        expect(live()).toContain('지급 완료 1건 · 40P · 4,000원');
    });

    test('announces an empty month', async () => {
        await mount(fakeClient({getSettlement: jest.fn().mockResolvedValueOnce(settlement()).mockResolvedValueOnce(EMPTY)}));
        await pick('2026-11');
        expect(textOf('[aria-live="polite"]')).toContain('이 달에 지급한 리워드가 없어요.');
    });

    test('drops a late answer for another month', async () => {
        const slow = deferred<Settlement>();
        await mount(fakeClient({getSettlement: jest.fn().
            mockResolvedValueOnce(settlement()).
            mockReturnValueOnce(slow.promise).
            mockResolvedValueOnce(settlement({month: '2026-10', items: [payout({reward_name: '시월'})]}))}));
        await pick('2026-11');
        await pick('2026-10');
        await act(async () => slow.resolve(settlement({month: '2026-11', items: [payout({reward_name: '늦은'})]})));
        expect(rows()[0][2]).toBe('시월');
        expect(select().value).toBe('2026-10');
    });

    test('a failed month can be tried again, and the owed part stays', async () => {
        const client = fakeClient({getSettlement: jest.fn().
            mockResolvedValueOnce(settlement()).
            mockRejectedValueOnce(new Error('x')).
            mockResolvedValueOnce(settlement({month: '2026-11'}))});
        await mount(client);
        await pick('2026-11');
        expect(paid()).toContain('정산 내용을 불러오지 못했어요.');
        expect(owed()).toContain('12,340P');
        await click('다시 시도');
        expect(client.getSettlement).toHaveBeenLastCalledWith('t1', '2026-11');
        expect(rows()).toHaveLength(3);
    });

    test('a failed first read can be tried again', async () => {
        const client = fakeClient({getSettlement: jest.fn().mockRejectedValueOnce(new Error('x')).mockResolvedValueOnce(settlement())});
        await mount(client);
        expect(ui.container.textContent).toContain('정산 내용을 불러오지 못했어요.');
        await click('다시 시도');
        expect(rows()).toHaveLength(3);
    });

    test('reads more payouts after the ones shown, once per press', async () => {
        const page = deferred<{items: Payout[]; next_cursor: string}>();
        const client = fakeClient({
            getSettlement: jest.fn().mockResolvedValue(settlement({next_cursor: 'c1'})),
            getSettlementPayouts: jest.fn().mockReturnValue(page.promise),
        });
        await mount(client);
        await click('더 보기');
        await click('더 보기');
        expect(client.getSettlementPayouts).toHaveBeenCalledTimes(1);
        expect(client.getSettlementPayouts).toHaveBeenCalledWith('t1', '2026-12', 'c1');
        await act(async () => page.resolve({items: [payout({id: 'p4', reward_name: '다음'})], next_cursor: ''}));
        expect(rows()).toHaveLength(4);
        expect(rows()[3][2]).toBe('다음');
        expect(ui.buttonNamed('더 보기')).toBeUndefined();
    });

    test('keeps the rows when reading more fails', async () => {
        const client = fakeClient({
            getSettlement: jest.fn().mockResolvedValue(settlement({next_cursor: 'c1'})),
            getSettlementPayouts: jest.fn().mockRejectedValueOnce(new Error('x')).mockResolvedValueOnce({items: [payout({id: 'p4'})], next_cursor: ''}),
        });
        await mount(client);
        await click('더 보기');
        expect(rows()).toHaveLength(3);
        expect(textOf('[role="alert"]')).toBe('지급 내역을 더 불러오지 못했어요.');
        await click('더 보기');
        expect(rows()).toHaveLength(4);
        expect(ui.container.querySelector('[role="alert"]')).toBeNull();
    });

    describe('CSV', () => {
        const FILE = {blob: new Blob(['x']), filename: 'rewards-payouts-dev-2026-11.csv'};
        beforeEach(() => (saveFile as jest.Mock).mockClear());

        test('saves the chosen month, once while it is coming', async () => {
            const coming = deferred<typeof FILE>();
            const client = fakeClient({
                getSettlement: jest.fn().mockResolvedValueOnce(settlement()).mockResolvedValueOnce(settlement({month: '2026-11'})),
                getSettlementFile: jest.fn().mockReturnValue(coming.promise),
            });
            await mount(client);
            await pick('2026-11');
            await click('CSV 내려받기');
            const button = ui.buttonNamed('내려받는 중…');
            expect(button?.getAttribute('aria-disabled')).toBe('true');
            await click('내려받는 중…');
            expect(client.getSettlementFile).toHaveBeenCalledTimes(1);
            expect(client.getSettlementFile).toHaveBeenCalledWith('t1', '2026-11');
            await act(async () => coming.resolve(FILE));
            expect(saveFile).toHaveBeenCalledWith(FILE.blob, FILE.filename);
            expect(ui.buttonNamed('CSV 내려받기')).toBeDefined();
        });

        test('is off for an empty month and while a month is read', async () => {
            const next = deferred<Settlement>();
            await mount(fakeClient({getSettlement: jest.fn().mockResolvedValueOnce(settlement()).mockReturnValueOnce(next.promise)}));
            expect(ui.buttonNamed('CSV 내려받기')?.disabled).toBe(false);
            await pick('2026-11');
            expect(ui.buttonNamed('CSV 내려받기')?.disabled).toBe(true);
            await act(async () => next.resolve(EMPTY));
            expect(ui.buttonNamed('CSV 내려받기')?.disabled).toBe(true);
        });

        test('says why it failed and can be tried again', async () => {
            const client = fakeClient({getSettlementFile: jest.fn().
                mockRejectedValueOnce(new RecognitionApiError({id: 'rr.internal', message: '서버 문구', status_code: 500})).
                mockRejectedValueOnce(new Error('network')).
                mockResolvedValueOnce(FILE)});
            await mount(client);
            await click('CSV 내려받기');
            expect(textOf('[role="alert"]')).toBe('서버 문구');
            await click('CSV 내려받기');
            expect(textOf('[role="alert"]')).toBe('2026년 12월 CSV를 내려받지 못했어요. 다시 시도해 주세요.');
            await click('CSV 내려받기');
            expect(ui.container.querySelector('[role="alert"]')).toBeNull();
            expect(saveFile).toHaveBeenCalledTimes(1);
        });

        test('a failure after moving to another month names the month that failed', async () => {
            const coming = deferred<typeof FILE>();
            await mount(fakeClient({getSettlementFile: jest.fn().mockReturnValue(coming.promise)}));
            await click('CSV 내려받기');
            await pick('2026-11');
            await act(async () => coming.reject(new Error('x')));
            expect(textOf('[role="alert"]')).toBe('2026년 12월 CSV를 내려받지 못했어요. 다시 시도해 주세요.');
            expect(ui.buttonNamed('CSV 내려받기')?.disabled).toBe(false);
        });
    });
});
