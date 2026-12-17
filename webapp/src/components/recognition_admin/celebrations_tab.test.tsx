import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import type {CelebrationsTab as TabData} from 'types/recognition';

import CelebrationsTab, {CelebrationsView, sortedMembers} from './celebrations_tab';
import type {PeopleNames} from './celebrations_tab';
import {render} from './test_utils';

import {deferred, mountUI} from '../recognition_card/test_mount';

const mockGetProfilesByIds = jest.fn();
jest.mock('mattermost-redux/client', () => ({Client4: {
    getProfilesByIds: (ids: string[]) => mockGetProfilesByIds(ids),
}}));

jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const Modal = ({show, children}: {show: boolean; children?: React.ReactNode}) => (show ? <div data-modal='true'>{children}</div> : null);
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

const NAMES: PeopleNames = {
    u1: {name: '김민지', username: 'minji'},
    u2: {name: '이준호', username: 'junho'},
    u3: {name: '박소라', username: 'sora'},
    u7: {name: '박지호', username: 'jiho'},
};

const DATA: TabData = {
    members: [
        {user_id: 'u2', birthday: null, hire_date: null},
        {user_id: 'u1', birthday: {month: 3, day: 14}, hire_date: '2023-05-02', updated_by: 'u9', updated_at: 1},
        {user_id: 'u3', birthday: {month: 12, day: 21}, hire_date: null},
    ],
    left: [{user_id: 'u7', birthday: null, hire_date: '2019-01-07'}],
    upcoming: [
        {user_id: 'u1', kind: 'birthday', years: 0, date: '2026-12-19', post_date: '2026-12-18'},
        {user_id: 'u2', kind: 'anniversary', years: 3, date: '2026-12-18', post_date: '2026-12-18'},
        {user_id: 'u3', kind: 'birthday', years: 0, date: '2026-12-21', post_date: '2026-12-21', skipped: 'birthday_off'},
    ],
};

type ViewProps = React.ComponentProps<typeof CelebrationsView>;

function viewElement(props: Partial<ViewProps> = {}) {
    return (
        <CelebrationsView
            data={DATA}
            names={NAMES}
            query=''
            onQuery={jest.fn()}
            busy={false}
            announcement=''
            notice=''
            confirming={null}
            onEdit={jest.fn()}
            onAskDelete={jest.fn()}
            onKeep={jest.fn()}
            onDelete={jest.fn()}
            onImport={jest.fn()}
            {...props}
        />
    );
}

const view = (props: Partial<ViewProps> = {}, locale = 'ko') => render(viewElement(props), locale);

const text = (html: string) => html.replace(/<[^>]+>/g, '');
const upcomingItems = (html: string) => Array.from(html.match(/<ul class="RecognitionAdmin__upcoming">([^]*?)<\/ul>/)?.[1].matchAll(/<li[^>]*>([^]*?)<\/li>/g) ?? []).map((m) => m[0]);
const rows = (html: string) => Array.from(html.match(/<tbody>([^]*?)<\/tbody>/)?.[1].matchAll(/<tr>([^]*?)<\/tr>/g) ?? []).map((m) => text(m[1]));

describe('celebrations view: upcoming', () => {
    test('lists the cards by the day they go up, with what they celebrate', () => {
        const items = upcomingItems(view());
        expect(items).toHaveLength(3);
        expect(text(items[0])).toContain('12월 18일 (금)');
        expect(text(items[0])).toContain('김민지 — 이번 토요일 생일');
        expect(items[0]).toContain('aria-hidden="true">🎂');
        expect(text(items[1])).toContain('이준호 — 입사 3주년');
        expect(items[1]).toContain('🎉');
        expect(text(items[1])).not.toContain('이번');
    });

    test('dims a card the person turned off and says why', () => {
        const items = upcomingItems(view());
        expect(items[2]).toContain('is-skipped');
        expect(text(items[2])).toContain('박소라 — 생일 축하를 켜지 않아 올라가지 않아요');
        expect(items[0]).not.toContain('is-skipped');
        const off = view({data: {...DATA, upcoming: [{user_id: 'u2', kind: 'anniversary', years: 1, date: '2026-12-17', post_date: '2026-12-17', skipped: 'anniversary_off'}]}});
        expect(text(off)).toContain('이준호 — 기념일 축하를 꺼서 올라가지 않아요');
    });

    test('says when nothing goes up in seven days', () => {
        const html = view({data: {...DATA, upcoming: []}});
        expect(html).toContain('7일 안에 올라갈 축하가 없어요.');
        expect(html).not.toContain('RecognitionAdmin__upcoming"');
    });

    test('says why no card goes up while the team is paused', () => {
        expect(view({data: {...DATA, paused: 'disabled'}})).toContain('축하 카드가 꺼져 있어요.');
        expect(view({data: {...DATA, paused: 'no_channel'}})).toContain('칭찬 채널을 정해야 카드가 올라가요.');
        expect(view()).not.toContain('축하 카드가 꺼져 있어요.');
    });
});

describe('celebrations view: members', () => {
    test('counts the members and the dates they have', () => {
        expect(text(view())).toContain('구성원 3명 · 생일 2명 · 입사일 1명 등록됨');
    });

    test('lists everyone by name with a dash for a missing value', () => {
        const html = view();
        expect(html).toMatch(/<th scope="col">이름<\/th>/);
        expect(html).toMatch(/<th scope="col">생일<\/th>/);
        expect(html).toMatch(/<th scope="col">입사일<\/th>/);
        const list = rows(html);
        expect(list).toHaveLength(3);
        expect(list[0]).toMatch(/^김민지@minji3월 14일2023-05-02/);
        expect(list[1]).toMatch(/^박소라@sora12월 21일—등록 안 됨/);
        expect(list[2]).toMatch(/^이준호@junho—등록 안 됨—등록 안 됨/);
        expect(html).toContain('<span aria-hidden="true">—</span><span class="sr-only">등록 안 됨</span>');
        expect(html).toContain('aria-label="김민지 편집"');
    });

    test('finds people by display name or username', () => {
        expect(rows(view({query: '준호'}))).toHaveLength(1);
        expect(rows(view({query: 'SORA'}))).toEqual([expect.stringMatching(/^박소라/)]);
        const none = view({query: '없는사람'});
        expect(rows(none)).toHaveLength(0);
        expect(none).toContain('찾는 사람이 없어요.');
        expect(none).toMatch(/<input[^>]*type="search"[^>]*aria-label="이름으로 찾기"/);
    });

    test('sorts by the names in the current language', () => {
        const ids = sortedMembers(DATA.members, NAMES, 'ko').map((m) => m.user_id);
        expect(ids).toEqual(['u1', 'u3', 'u2']);
        const unknown = sortedMembers([{user_id: 'zz', birthday: null, hire_date: null}, ...DATA.members], NAMES, 'ko');
        expect(unknown.map((m) => m.user_id)).toEqual(['u1', 'u3', 'u2', 'zz']);
    });
});

describe('celebrations view: import', () => {
    test('offers to import a CSV next to the search', () => {
        const html = view();
        expect(html).toMatch(/RecognitionAdmin__toolbar[^]*type="search"[^]*<button[^>]*>CSV로 등록<\/button>/);
    });
});

describe('celebrations view: people who left', () => {
    test('groups them when there are any', () => {
        const html = view();
        expect(html).toMatch(/<details[^>]*>[^]*<summary[^>]*>팀을 떠난 사람 \(1\)<\/summary>/);
        expect(text(html)).toContain('박지호@jiho');
        expect(html).toContain('aria-label="박지호 정보 삭제"');
        expect(view({data: {...DATA, left: []}})).not.toContain('<details');
    });

    test('asks before deleting', () => {
        const html = view({confirming: 'u7'});
        expect(html).toContain('박지호 님의 생일·입사일을 지울까요?');
        expect(html).toContain('role="group"');
        expect(html).not.toContain('aria-label="박지호 정보 삭제"');
    });
});

describe('celebrations view', () => {
    test('keeps a polite region for results and shows notices', () => {
        const html = view({announcement: '저장했어요', notice: '지우지 못했어요'});
        expect(html).toMatch(/aria-live="polite"[^>]*>저장했어요/);
        expect(html).toMatch(/role="status"[^>]*>지우지 못했어요/);
    });

    test('renders in English', () => {
        const html = view({}, 'en');
        expect(text(html)).toContain('Dec 18 (Fri)');
        expect(text(html)).toContain('김민지 — birthday on Saturday');
        expect(text(html)).toContain('3 members · 2 birthdays · 1 hire date entered');
        expect(text(html)).toContain('People who left (1)');
    });
});

type Calls = 'getCelebrations' | 'saveCelebrationDates' | 'importCelebrations';

function fakeClient(overrides: Partial<Record<Calls, jest.Mock>> = {}) {
    return {
        getCelebrations: jest.fn().mockResolvedValue(DATA),
        saveCelebrationDates: jest.fn().mockResolvedValue(undefined),
        importCelebrations: jest.fn().mockResolvedValue({added: 3, changed: 1, unchanged: 0, errors: [], applied: false}),
        ...overrides,
    } as unknown as Client & Record<Calls, jest.Mock>;
}

const flush = () => act(async () => {
    await Promise.resolve();
    await Promise.resolve();
});

const USERS = [
    {id: 'u1', username: 'minji', first_name: '민지', last_name: '김', nickname: '김민지'},
    {id: 'u2', username: 'junho', nickname: '이준호'},
    {id: 'u3', username: 'sora', nickname: '박소라'},
    {id: 'u7', username: 'jiho', nickname: '박지호'},
];

describe('celebrations tab', () => {
    let ui: ReturnType<typeof mountUI>;
    beforeEach(() => {
        mockGetProfilesByIds.mockReset().mockResolvedValue(USERS);
        window.requestAnimationFrame = (cb: FrameRequestCallback) => {
            cb(0);
            return 0;
        };
    });
    afterEach(() => ui?.unmount());

    const mount = async (client: ReturnType<typeof fakeClient>) => {
        ui = mountUI(
            <CelebrationsTab
                client={client}
                teamID='t1'
            />,
        );
        await flush();
        await flush();
    };

    const click = (el: Element | null | undefined) => act(() => {
        (el as HTMLElement).click();
    });

    test('loads the list and the names of everyone in it', async () => {
        const client = fakeClient();
        await mount(client);
        expect(client.getCelebrations).toHaveBeenCalledWith('t1');
        expect(mockGetProfilesByIds).toHaveBeenCalledWith(['u2', 'u1', 'u3', 'u7']);
        expect(ui.container.textContent).toContain('김민지@minji');
        expect(ui.container.textContent).toContain('박지호@jiho');
    });

    test('asks for names in parts so a large team fits', async () => {
        const many = Array.from({length: 250}, (_, i) => ({user_id: `m${i}`, birthday: null, hire_date: null}));
        await mount(fakeClient({getCelebrations: jest.fn().mockResolvedValue({members: many, left: [], upcoming: []})}));
        expect(mockGetProfilesByIds.mock.calls.map(([ids]) => ids.length)).toEqual([100, 100, 50]);
    });

    test('saves one person and reads the list again', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.container.querySelector('[aria-label="이준호 편집"]'));
        expect(ui.container.textContent).toContain('이준호 님의 축하 정보');
        act(() => {
            const month = ui.container.querySelector('#rr-celebration-month') as HTMLSelectElement;
            Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value')?.set?.call(month, '7');
            month.dispatchEvent(new Event('change', {bubbles: true}));
        });
        act(() => {
            const day = ui.container.querySelector('#rr-celebration-day') as HTMLSelectElement;
            Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value')?.set?.call(day, '4');
            day.dispatchEvent(new Event('change', {bubbles: true}));
        });
        click(ui.buttonNamed('저장'));
        await flush();
        await flush();
        expect(client.saveCelebrationDates).toHaveBeenCalledWith('t1', 'u2', {birthday: {month: 7, day: 4}, hire_date: null});
        expect(client.getCelebrations).toHaveBeenCalledTimes(2);
        expect(ui.container.querySelector('[aria-live="polite"].sr-only')?.textContent).toBe('이준호 님의 축하 정보를 저장했어요.');
        expect(ui.container.querySelector('[data-modal]')).toBeNull();
    });

    test('shows a refused value beside its field and moves the focus there', async () => {
        const refused = new RecognitionApiError({id: 'rr.request.invalid', message: '입사일이 틀렸어요', status_code: 400, field: 'hire_date'} as never);
        const client = fakeClient({saveCelebrationDates: jest.fn().mockRejectedValue(refused)});
        await mount(client);
        click(ui.container.querySelector('[aria-label="김민지 편집"]'));
        click(ui.buttonNamed('저장'));
        await flush();
        expect(ui.container.querySelector('#rr-celebration-hire-error')?.textContent).toContain('입사일이 틀렸어요');
        expect(document.activeElement?.id).toBe('rr-celebration-hire');
        expect(ui.container.querySelector('[data-modal]')).not.toBeNull();
    });

    test('shows a failed save in the dialog', async () => {
        const client = fakeClient({saveCelebrationDates: jest.fn().mockRejectedValue(new Error('down'))});
        await mount(client);
        click(ui.container.querySelector('[aria-label="김민지 편집"]'));
        click(ui.buttonNamed('저장'));
        await flush();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toContain('저장하지 못했어요. 다시 시도해 주세요.');
    });

    test('moves the focus to a value it finds wrong before sending', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.container.querySelector('[aria-label="이준호 편집"]'));
        act(() => {
            const day = ui.container.querySelector('#rr-celebration-day') as HTMLSelectElement;
            const month = ui.container.querySelector('#rr-celebration-month') as HTMLSelectElement;
            Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value')?.set?.call(month, '5');
            month.dispatchEvent(new Event('change', {bubbles: true}));
            expect(day).toBeTruthy();
        });
        click(ui.buttonNamed('저장'));
        expect(client.saveCelebrationDates).not.toHaveBeenCalled();
        expect(ui.container.querySelector('#rr-celebration-birthday-error')?.textContent).toContain('월과 일을 모두');
        expect(document.activeElement?.id).toBe('rr-celebration-month');
    });

    test('deletes someone who left after asking', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.container.querySelector('[aria-label="박지호 정보 삭제"]'));
        expect(ui.container.textContent).toContain('박지호 님의 생일·입사일을 지울까요?');
        expect(document.activeElement?.textContent).toBe('취소');
        const group = ui.container.querySelector('[role="group"].RecognitionAdmin__confirm')!;
        const question = document.getElementById(group.getAttribute('aria-labelledby') ?? '');
        expect(question?.textContent).toBe('박지호 님의 생일·입사일을 지울까요?');
        click(ui.buttonNamed('지우기'));
        await flush();
        await flush();
        expect(client.saveCelebrationDates).toHaveBeenCalledWith('t1', 'u7', {birthday: null, hire_date: null});
        expect(client.getCelebrations).toHaveBeenCalledTimes(2);
        expect(ui.container.querySelector('[aria-live="polite"].sr-only')?.textContent).toBe('박지호 님의 정보를 지웠어요.');
        expect(document.activeElement?.id).toBe('rr-celebrations-members');
    });

    test('keeps the row when the question is answered no or Esc is pressed', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.container.querySelector('[aria-label="박지호 정보 삭제"]'));
        click(ui.buttonNamed('취소'));
        expect(ui.container.textContent).not.toContain('지울까요?');
        expect(document.activeElement?.getAttribute('aria-label')).toBe('박지호 정보 삭제');
        click(ui.container.querySelector('[aria-label="박지호 정보 삭제"]'));
        act(() => {
            document.activeElement?.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}));
        });
        expect(ui.container.textContent).not.toContain('지울까요?');
        expect(client.saveCelebrationDates).not.toHaveBeenCalled();
    });

    test('says so when a delete fails', async () => {
        const client = fakeClient({saveCelebrationDates: jest.fn().mockRejectedValue(new Error('down'))});
        await mount(client);
        click(ui.container.querySelector('[aria-label="박지호 정보 삭제"]'));
        const del = ui.buttonNamed('지우기')!;
        act(() => del.focus());
        click(del);

        // A disabled button drops the focus in browsers; the button stays focusable meanwhile.
        expect(del.disabled).toBe(false);
        expect(del.getAttribute('aria-disabled')).toBe('true');
        click(del);
        expect(client.saveCelebrationDates).toHaveBeenCalledTimes(1);
        await flush();
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('지우지 못했어요. 다시 시도해 주세요.');
        expect(document.activeElement).toBe(del);
    });

    test('imports a CSV, says how many were saved and reads the list again', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.buttonNamed('CSV로 등록'));
        expect(ui.container.querySelector('#rr-celebration-import-title')?.textContent).toBe('CSV로 등록');
        await act(async () => {
            const input = ui.container.querySelector('input[type="file"]') as HTMLInputElement;
            Object.defineProperty(input, 'files', {value: [new File(['username,birthday\nminji,03-14\n'], 'a.csv')], configurable: true});
            input.dispatchEvent(new Event('change', {bubbles: true}));
            await new Promise((resolve) => setTimeout(resolve, 0));
        });
        await flush();
        click(ui.buttonNamed('맞는 4명 반영'));
        await flush();
        await flush();
        expect(client.importCelebrations).toHaveBeenLastCalledWith('t1', 'username,birthday\nminji,03-14\n', true);
        expect(ui.container.querySelector('[aria-live="polite"].sr-only')?.textContent).toBe('4명을 반영했어요.');
        expect(client.getCelebrations).toHaveBeenCalledTimes(2);
        expect(ui.container.querySelector('#rr-celebration-import-title')).toBeNull();
    });

    test('offers to try again when the list does not load', async () => {
        const later = deferred<TabData>();
        const client = fakeClient({getCelebrations: jest.fn().mockRejectedValueOnce(new Error('down')).mockReturnValueOnce(later.promise)});
        await mount(client);
        expect(ui.container.textContent).toContain('축하 정보를 불러오지 못했어요.');
        click(ui.buttonNamed('다시 시도'));
        await act(async () => {
            later.resolve(DATA);
        });
        await flush();
        expect(ui.container.textContent).toContain('김민지@minji');
    });
});
