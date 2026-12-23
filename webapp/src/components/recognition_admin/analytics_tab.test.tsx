import {RecognitionApiError} from 'client/api';
import type Client from 'client/api';
import React, {act} from 'react';
import {saveFile} from 'utils/download';

import type {AnalyticsSummary} from 'types/recognition';

import AnalyticsTab from './analytics_tab';

import {deferred, mountUI} from '../recognition_card/test_mount';

jest.mock('mattermost-redux/client', () => ({Client4: {getOptions: (options: unknown) => options}}));
jest.mock('utils/download', () => ({saveFile: jest.fn()}));

// The analytics tab (specs/026-admin-analytics/contracts/ui.md).

const summary = (patch: Partial<AnalyticsSummary> = {}): AnalyticsSummary => ({
    range: {from: '2026-11-24', to: '2026-12-23', days: 30, previous_from: '2026-10-25', previous_to: '2026-11-23'},
    org_available: false,
    units: [],
    unit: null,
    members: 42,
    too_few: false,
    current: {recognitions: 120, participants: 30, recipients: 25},
    previous: {recognitions: 90, participants: 22, recipients: 20},
    values: [{id: 'v1', name: '협업', count: 40}, {id: 'v2', name: '도전', count: 20}],
    no_value: 30,
    weeks: [{start: '2026-11-24', count: 20}, {start: '2026-11-30', count: 0}, {start: '2026-12-07', count: 100}],
    ...patch,
});

const withOrg = (patch: Partial<AnalyticsSummary> = {}): AnalyticsSummary => summary({
    org_available: true,
    units: [{id: 'dev', name: '개발팀', parent_id: 'hq'}, {id: 'hq', name: '본부', parent_id: ''}, {id: 'sales', name: '영업팀', parent_id: ''}],
    current: {recognitions: 120, participants: 30, recipients: 25, relations: {up: 10, down: 20, peer: 60, unknown: 40}, units: {same: 70, cross: 20, unknown: 40}},
    previous: {recognitions: 90, participants: 22, recipients: 20, relations: {up: 9, down: 19, peer: 72, unknown: 0}, units: {same: 78, cross: 22, unknown: 0}},
    flows: [
        {from: {kind: 'unit', name: '개발팀'}, to: {kind: 'small', name: ''}, count: 12},
        {from: {kind: 'gone', name: ''}, to: {kind: 'unit', name: '개발팀'}, count: 8},
    ],
    idle_units: [{name: '영업팀', members: 5}],
    ...patch,
});

const flush = () => act(async () => {
    await Promise.resolve();
    await Promise.resolve();
});

function fakeClient(answer: AnalyticsSummary | Promise<AnalyticsSummary> = summary()) {
    return {
        getAnalyticsSummary: jest.fn().mockResolvedValue(answer),
        getAnalyticsFile: jest.fn().mockResolvedValue({blob: new Blob(['csv']), filename: 'recognition-analytics.csv'}),
    } as unknown as Client & {getAnalyticsSummary: jest.Mock; getAnalyticsFile: jest.Mock};
}

describe('analytics tab', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    const mount = async (client: Client) => {
        ui = mountUI(
            <AnalyticsTab
                client={client}
                teamID='t1'
            />,
        );
        await flush();
    };
    const text = (selector: string) => Array.from(ui.container.querySelectorAll(selector)).map((n) => (n.textContent ?? '').replace(/\s+/g, ' ').trim());
    const tile = (label: string) => {
        const node = Array.from(ui.container.querySelectorAll('.AnalyticsTile')).find((t) => t.querySelector('dt')?.textContent === label);
        const read = (d: Element) => (d.children.length ? Array.from(d.children).map((c) => c.textContent) : [d.textContent]).join(' ');
        return node ? Array.from(node.querySelectorAll('dd')).map((d) => read(d).replace(/\s+/g, ' ').trim()) : null;
    };
    const click = async (name: string) => {
        await act(async () => ui.buttonNamed(name)?.click());
        await flush();
    };
    const type = (input: HTMLInputElement | HTMLSelectElement, value: string) => act(async () => {
        const proto = input instanceof HTMLSelectElement ? HTMLSelectElement.prototype : HTMLInputElement.prototype;
        Object.getOwnPropertyDescriptor(proto, 'value')?.set?.call(input, value);
        input.dispatchEvent(new Event(input instanceof HTMLSelectElement ? 'change' : 'input', {bubbles: true}));
    });
    const rows = (heading: string) => {
        const section = Array.from(ui.container.querySelectorAll('section')).find((s) => s.querySelector('h3')?.textContent === heading);
        return section ? Array.from(section.querySelectorAll('.AnalyticsBars li')).map((li) => Array.from(li.children).map((c) => c.textContent).filter(Boolean).join(' ')) : null;
    };

    test('reads the last 30 days and shows the counts with what they are out of', async () => {
        const answer = deferred<AnalyticsSummary>();
        const client = fakeClient(answer.promise);
        await mount(client);
        expect(client.getAnalyticsSummary).toHaveBeenCalledWith('t1', {days: 30}, '');
        expect(ui.container.textContent).toContain('분석을 불러오는 중…');

        await act(async () => answer.resolve(summary()));
        expect(text('[role="status"]')).toEqual(['11월 24일 ~ 12월 23일 · 구성원 42명 · 직전 기간 10월 25일 ~ 11월 23일']);
        expect(tile('칭찬 수')).toEqual(['120건', '▲ 30건 직전 기간보다 30건 늘었어요']);
        expect(tile('참여율')).toEqual(['71%', '42명 중 30명', '▲ 19%p 직전 기간보다 19%p 늘었어요']);
        expect(tile('인정 도달률')).toEqual(['60%', '42명 중 25명', '▲ 12%p 직전 기간보다 12%p 늘었어요']);
        expect(ui.container.querySelector('.AnalyticsTile [aria-hidden="true"]')?.textContent).toBe('▲ 30건');
        expect(ui.container.textContent).toContain('개인별 수치는 보이지 않아요');
    });

    test('says so when a value went down or did not change', async () => {
        await mount(fakeClient(summary({previous: {recognitions: 150, participants: 30, recipients: 30}})));
        expect(tile('칭찬 수')?.[1]).toBe('▼ 30건 직전 기간보다 30건 줄었어요');
        expect(tile('참여율')?.[2]).toBe('변화 없음');
        expect(tile('인정 도달률')?.[2]).toBe('▼ 11%p 직전 기간보다 11%p 줄었어요');
    });

    test('changes the period with the buttons', async () => {
        const client = fakeClient();
        await mount(client);
        expect(ui.buttonNamed('최근 30일')?.getAttribute('aria-pressed')).toBe('true');

        await click('최근 7일');
        expect(client.getAnalyticsSummary).toHaveBeenLastCalledWith('t1', {days: 7}, '');
        expect(ui.buttonNamed('최근 7일')?.getAttribute('aria-pressed')).toBe('true');
        expect(ui.buttonNamed('최근 30일')?.getAttribute('aria-pressed')).toBe('false');
        await click('최근 90일');
        expect(client.getAnalyticsSummary).toHaveBeenLastCalledWith('t1', {days: 90}, '');
    });

    test('takes two dates and checks them before asking', async () => {
        const client = fakeClient();
        await mount(client);
        await click('직접 정하기');
        expect(client.getAnalyticsSummary).toHaveBeenCalledTimes(1);
        const [from, to] = Array.from(ui.container.querySelectorAll('input[type="date"]')) as HTMLInputElement[];
        expect(from.value).toBe('2026-11-24');
        expect(to.value).toBe('2026-12-23');
        expect([from.getAttribute('autocomplete'), to.getAttribute('autocomplete')]).toEqual(['off', 'off']);

        await type(from, '2026-12-20');
        await type(to, '2026-12-10');
        await click('보기');
        expect(text('[role="alert"]')).toEqual(['시작일과 끝일을 확인해 주세요. 끝일은 오늘까지, 기간은 366일까지예요.']);
        expect(client.getAnalyticsSummary).toHaveBeenCalledTimes(1);
        expect(document.activeElement).toBe(from);

        await type(from, '2026-12-01');
        await click('보기');
        expect(text('[role="alert"]')).toEqual([]);
        expect(client.getAnalyticsSummary).toHaveBeenLastCalledWith('t1', {from: '2026-12-01', to: '2026-12-10'}, '');
    });

    test('shows the date error the server gives', async () => {
        const client = fakeClient();
        await mount(client);
        await click('직접 정하기');
        client.getAnalyticsSummary.mockRejectedValueOnce(new RecognitionApiError({id: 'rr.analytics.range_invalid', message: '기간 오류', status_code: 400}));
        await click('보기');
        expect(text('[role="alert"]')).toEqual(['시작일과 끝일을 확인해 주세요. 끝일은 오늘까지, 기간은 366일까지예요.']);
        expect(ui.container.textContent).not.toContain('분석을 불러오지 못했어요');
    });

    test('says why there are no numbers when the members are too few', async () => {
        await mount(fakeClient({...summary(), members: 2, too_few: true, current: undefined, previous: undefined, values: undefined, no_value: undefined, weeks: undefined}));
        expect(ui.container.textContent).toContain('구성원이 3명보다 적어 수치를 보이지 않아요.');
        expect(ui.container.querySelector('.AnalyticsTile')).toBeNull();
    });

    test('offers to try again when the numbers cannot be read', async () => {
        const client = fakeClient();
        client.getAnalyticsSummary.mockRejectedValueOnce(new Error('offline'));
        await mount(client);
        expect(ui.container.textContent).toContain('분석을 불러오지 못했어요.');
        await click('다시 시도');
        expect(client.getAnalyticsSummary).toHaveBeenCalledTimes(2);
        expect(tile('칭찬 수')?.[0]).toBe('120건');
    });

    test('lists the values from the most named, the ones without a value among them', async () => {
        await mount(fakeClient());
        expect(rows('가치 분포')).toEqual(['협업 40', '가치 없음 30', '도전 20']);
        const fills = Array.from(ui.container.querySelectorAll('section')).find((s) => s.querySelector('h3')?.textContent === '가치 분포')?.querySelectorAll('.AnalyticsBars__fill');
        expect(Array.from(fills ?? []).map((f) => (f as HTMLElement).style.width)).toEqual(['100%', '75%', '50%']);
    });

    test('shows each week as a bar and as a table row', async () => {
        await mount(fakeClient());
        expect(ui.container.querySelectorAll('.AnalyticsWeeks__bar')).toHaveLength(3);
        expect(Array.from(ui.container.querySelectorAll('.AnalyticsWeeks__bar')).map((b) => b.getAttribute('title'))).toEqual(['11월 24일 주 20건', '11월 30일 주 0건', '12월 7일 주 100건']);
        expect(Array.from(ui.container.querySelectorAll('table.sr-only tbody tr')).map((r) => Array.from(r.children).map((c) => c.textContent))).toEqual([['11월 24일', '20'], ['11월 30일', '0'], ['12월 7일', '100']]);
        expect(ui.container.querySelector('.AnalyticsWeeks')?.getAttribute('aria-hidden')).toBe('true');
    });

    test('says so when the period has no recognitions', async () => {
        await mount(fakeClient(summary({current: {recognitions: 0, participants: 0, recipients: 0}, previous: {recognitions: 0, participants: 0, recipients: 0}, values: [], no_value: 0, weeks: [{start: '2026-11-24', count: 0}]})));
        expect(tile('칭찬 수')).toEqual(['0건', '변화 없음']);
        expect(tile('참여율')).toEqual(['0%', '42명 중 0명', '변화 없음']);
        expect(rows('가치 분포')).toEqual([]);
        expect(ui.container.textContent).toContain('이 기간에는 칭찬이 없어요.');
    });

    test('without org data it says why the peer and department numbers are missing', async () => {
        await mount(fakeClient());
        expect(ui.container.textContent).toContain('조직 정보가 없어 수평 문화와 부서 수치는 보이지 않아요.');
        expect(ui.container.querySelector('select')).toBeNull();
        expect(tile('수평 칭찬 비율')).toBeNull();
        expect(rows('관계')).toBeNull();
    });

    test('with org data it shows the peer share, the departments and the flows', async () => {
        await mount(fakeClient(withOrg()));
        expect(tile('수평 칭찬 비율')).toEqual(['78%', '90건 중 70건', '▼ 3%p 직전 기간보다 3%p 줄었어요']);
        expect(tile('부서 간 비율')).toEqual(['22%', '90건 중 20건', '변화 없음']);
        expect(rows('관계')).toEqual(['동료 60', '모름 40', '하향 20', '상향 10']);
        expect(ui.container.textContent).toContain('관계를 모르는 칭찬 31%');
        expect(rows('부서 간 흐름')).toEqual(['개발팀 → 소규모 부서 12', '없어진 부서 → 개발팀 8']);
        expect(text('.AnalyticsTab__idle li')).toEqual(['영업팀 · 5명']);
        expect(ui.container.textContent).not.toContain('조직 정보가 없어');
    });

    test('a rate with nothing to divide by is "no data", with no change', async () => {
        await mount(fakeClient(withOrg({current: {recognitions: 3, participants: 2, recipients: 2, relations: {up: 0, down: 0, peer: 0, unknown: 3}, units: {same: 0, cross: 0, unknown: 3}}, flows: [], idle_units: []})));
        expect(tile('수평 칭찬 비율')).toEqual(['자료 없음']);
        expect(tile('부서 간 비율')).toEqual(['자료 없음']);
        expect(ui.container.textContent).toContain('참여가 없는 부서가 없어요.');
    });

    test('narrows to a unit chosen from the tree', async () => {
        const client = fakeClient(withOrg());
        await mount(client);
        const select = ui.container.querySelector('select') as HTMLSelectElement;
        expect(Array.from(select.options).map((o) => [o.value, o.textContent])).toEqual([['', '전체'], ['hq', '본부'], ['dev', '\u00a0\u00a0개발팀'], ['sales', '영업팀']]);
        expect(ui.container.querySelector(`label[for="${select.id}"]`)?.textContent).toBe('부서');

        await type(select, 'dev');
        await flush();
        expect(client.getAnalyticsSummary).toHaveBeenLastCalledWith('t1', {days: 30}, 'dev');
        await click('최근 7일');
        expect(client.getAnalyticsSummary).toHaveBeenLastCalledWith('t1', {days: 7}, 'dev');
    });

    test('goes back to everyone when the chosen unit is no longer there', async () => {
        const client = fakeClient(withOrg());
        await mount(client);
        client.getAnalyticsSummary.mockRejectedValueOnce(new RecognitionApiError({id: 'rr.analytics.unit_invalid', message: '부서 없음', status_code: 400}));
        await type(ui.container.querySelector('select') as HTMLSelectElement, 'dev');
        await flush();
        expect(client.getAnalyticsSummary).toHaveBeenLastCalledWith('t1', {days: 30}, '');
        expect((ui.container.querySelector('select') as HTMLSelectElement).value).toBe('');
        expect(ui.container.textContent).not.toContain('분석을 불러오지 못했어요');
        expect(tile('칭찬 수')?.[0]).toBe('120건');
    });

    test('prints the count over each weekly bar when the bars are few enough to read', async () => {
        await mount(fakeClient());
        expect(text('.AnalyticsWeeks__count')).toEqual(['20', '0', '100']);
        ui.unmount();
        const many = Array.from({length: 20}, (_, i) => ({start: `2026-0${1 + Math.floor(i / 4)}-${String(1 + ((i % 4) * 7)).padStart(2, '0')}`, count: i}));
        await mount(fakeClient(summary({weeks: many})));
        expect(text('.AnalyticsWeeks__count')).toEqual([]);
        expect(ui.container.querySelectorAll('.AnalyticsWeeks__bar')).toHaveLength(20);
        expect(text('.AnalyticsWeeks__max')).toEqual(['최대 19건']);
    });

    test('a leader sees the name of their scope instead of a unit to choose (027)', async () => {
        await mount(fakeClient(withOrg({viewer: 'leader', units: [], unit: {id: 'dev', name: '개발팀'}})));
        expect(ui.container.querySelector('select')).toBeNull();
        expect(text('.AnalyticsTab__scope')).toEqual(['범위: 개발팀']);
        expect(ui.container.textContent).toContain('내 부서 범위의 수치예요.');
        expect(tile('칭찬 수')?.[0]).toBe('120건');
    });

    test('an admin is not told about a scope', async () => {
        await mount(fakeClient(withOrg({viewer: 'admin'})));
        expect(ui.container.querySelector('.AnalyticsTab__scope')).toBeNull();
        expect(ui.container.textContent).not.toContain('내 부서 범위의 수치예요.');
    });

    test('exports what is on screen as a file (027)', async () => {
        const client = fakeClient(withOrg());
        await mount(client);
        const file = deferred<{blob: Blob; filename: string}>();
        client.getAnalyticsFile.mockReturnValueOnce(file.promise);
        await click('CSV 내보내기');
        expect(client.getAnalyticsFile).toHaveBeenCalledWith('t1', {from: '2026-11-24', to: '2026-12-23'}, '');
        expect(ui.buttonNamed('내보내는 중…')?.getAttribute('aria-disabled')).toBe('true');
        await click('내보내는 중…');
        expect(client.getAnalyticsFile).toHaveBeenCalledTimes(1);

        const blob = new Blob(['x']);
        await act(async () => file.resolve({blob, filename: 'a.csv'}));
        expect(saveFile).toHaveBeenCalledWith(blob, 'a.csv');
        expect(ui.buttonNamed('CSV 내보내기')?.getAttribute('aria-disabled')).toBeNull();

        client.getAnalyticsSummary.mockResolvedValue(withOrg({range: {from: '2026-12-17', to: '2026-12-23', days: 7, previous_from: '2026-12-10', previous_to: '2026-12-16'}, unit: {id: 'dev', name: '개발팀'}}));
        await type(ui.container.querySelector('select') as HTMLSelectElement, 'dev');
        await flush();
        await click('최근 7일');
        await click('CSV 내보내기');
        expect(client.getAnalyticsFile).toHaveBeenLastCalledWith('t1', {from: '2026-12-17', to: '2026-12-23'}, 'dev');
    });

    test('exports the numbers on screen, not a range the server refused', async () => {
        const client = fakeClient(withOrg());
        await mount(client);
        await click('직접 정하기');
        client.getAnalyticsSummary.mockRejectedValueOnce(new RecognitionApiError({id: 'rr.analytics.range_invalid', message: '기간 오류', status_code: 400}));
        const [from, to] = Array.from(ui.container.querySelectorAll('input[type="date"]')) as HTMLInputElement[];
        await type(from, '2026-12-01');
        await type(to, '2026-12-31');
        await click('보기');
        expect(tile('칭찬 수')?.[0]).toBe('120건');

        await click('CSV 내보내기');
        expect(client.getAnalyticsFile).toHaveBeenLastCalledWith('t1', {from: '2026-11-24', to: '2026-12-23'}, '');

        await type(ui.container.querySelector('select') as HTMLSelectElement, 'dev');
        await flush();
        expect(client.getAnalyticsSummary).toHaveBeenLastCalledWith('t1', {days: 30}, 'dev');
    });

    test('a leader exports their own scope without naming a unit', async () => {
        const client = fakeClient(withOrg({viewer: 'leader', units: [], unit: {id: 'dev', name: '개발팀'}}));
        await mount(client);
        await click('CSV 내보내기');
        expect(client.getAnalyticsFile).toHaveBeenLastCalledWith('t1', {from: '2026-11-24', to: '2026-12-23'}, '');
    });

    test('tells a leader that the numbers need three people besides them', async () => {
        await mount(fakeClient({...withOrg({viewer: 'leader', units: [], unit: {id: 'dev', name: '개발팀'}}), members: 3, too_few: true, current: undefined, previous: undefined, values: undefined, no_value: undefined, weeks: undefined, flows: undefined, idle_units: undefined}));
        expect(ui.container.textContent).toContain('나를 뺀 구성원이 3명보다 적어 수치를 보이지 않아요.');
        expect(ui.container.textContent).not.toContain('구성원이 3명보다 적어 수치를 보이지 않아요.구성원');
        expect(ui.buttonNamed('CSV 내보내기')).toBeUndefined();
    });

    test('says so when the export fails, and lets it be tried again', async () => {
        const client = fakeClient();
        await mount(client);
        client.getAnalyticsFile.mockRejectedValueOnce(new Error('offline'));
        await click('CSV 내보내기');
        expect(text('.AnalyticsTab__export [role="alert"]')).toEqual(['내보내지 못했어요. 다시 시도해 주세요.']);
        await click('CSV 내보내기');
        expect(text('.AnalyticsTab__export [role="alert"]')).toEqual([]);
        expect(saveFile).toHaveBeenCalled();
    });

    test('has nothing to export when there are no numbers', async () => {
        await mount(fakeClient({...summary(), members: 2, too_few: true, current: undefined, previous: undefined, values: undefined, no_value: undefined, weeks: undefined}));
        expect(ui.buttonNamed('CSV 내보내기')).toBeUndefined();
    });

    test('keeps the numbers on screen, marked busy, while reading again', async () => {
        const client = fakeClient();
        await mount(client);
        const next = deferred<AnalyticsSummary>();
        client.getAnalyticsSummary.mockReturnValueOnce(next.promise);
        await click('최근 7일');
        expect(ui.container.querySelector('.AnalyticsTab__body')?.getAttribute('aria-busy')).toBe('true');
        expect(tile('칭찬 수')?.[0]).toBe('120건');
        await act(async () => next.resolve(summary({current: {recognitions: 7, participants: 3, recipients: 3}})));
        expect(ui.container.querySelector('.AnalyticsTab__body')?.getAttribute('aria-busy')).toBe('false');
        expect(tile('칭찬 수')?.[0]).toBe('7건');
    });
});
