import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import type {HandlerRedemption, HandlerRedemptionList, RedemptionView} from 'types/recognition';

import RedemptionsTab from './redemptions_tab';

import {mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const Modal = ({show, children}: {show: boolean; children?: React.ReactNode}) => (show ? <div data-modal='true'>{children}</div> : null);
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

const item = (patch: Partial<HandlerRedemption>): HandlerRedemption => ({
    id: 'd1',
    user: {id: 'u1', username: 'minji', display_name: '민지', org_unit_name: '개발팀'},
    reward_id: 'w1',
    reward_name: '커피 쿠폰',
    price: 50,
    status: 'requested',
    requested_at: Date.UTC(2026, 11, 17, 0, 12),
    decided_by: null,
    decided_at: null,
    decision_note: null,
    fulfilled_by: null,
    fulfilled_at: null,
    fulfill_memo: null,
    cancelled_at: null,
    fulfilled_count: 1,
    mine: false,
    ...patch,
});

const OPEN = [
    item({}),
    item({id: 'd2', user: {id: 'u2', username: 'junho', display_name: '준호', org_unit_name: null}, reward_name: '반차 쿠폰', price: 300, fulfilled_count: 0, mine: true}),
];
const APPROVED = [item({id: 'd3', status: 'approved', decided_by: 'm1', decided_at: 2})];
const CLOSED = [
    item({id: 'd4', status: 'rejected', decided_by: 'm1', decided_at: Date.UTC(2026, 11, 16, 9), decision_note: '품절이에요'}),
    item({id: 'd5', status: 'fulfilled', fulfilled_by: 'm2', fulfilled_at: 3, fulfill_memo: '책상에 뒀어요'}),
    item({id: 'd6', status: 'cancelled', cancelled_at: 4}),
];

const flush = () => act(async () => {
    await Promise.resolve();
    await Promise.resolve();
});

function fakeClient(over: Partial<Record<keyof Client, jest.Mock>> = {}) {
    const lists: Record<RedemptionView, HandlerRedemptionList> = {
        open: {items: OPEN, next_cursor: ''},
        approved: {items: APPROVED, next_cursor: ''},
        closed: {items: CLOSED, next_cursor: ''},
    };
    return {
        getTeamRedemptions: jest.fn().mockImplementation((_t: string, view: RedemptionView) => Promise.resolve(lists[view])),
        handleRedemption: jest.fn().mockResolvedValue(item({})),
        ...over,
    } as unknown as Client & Record<string, jest.Mock>;
}

describe('redemptions tab', () => {
    let ui: ReturnType<typeof mountUI>;
    const loadNames = jest.fn();
    beforeEach(() => {
        loadNames.mockClear();
        window.requestAnimationFrame = (cb: FrameRequestCallback) => {
            cb(0);
            return 0;
        };
    });
    afterEach(() => ui?.unmount());

    const mount = async (client: Client) => {
        ui = mountUI(
            <RedemptionsTab
                client={client}
                teamID='t1'
                nameOf={(id) => ({m1: '소라', m2: '하준'}[id] ?? '')}
                loadNames={loadNames}
            />,
        );
        await flush();
    };
    const click = (el: Element | null | undefined) => act(() => {
        (el as HTMLElement).click();
    });
    const typeInto = (selector: string, value: string) => act(() => {
        const input = ui.container.querySelector(selector) as HTMLTextAreaElement;
        const setter = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set;
        setter?.call(input, value);
        input.dispatchEvent(new Event('input', {bubbles: true}));
    });
    const text = () => (ui.container.textContent ?? '').replace(/\s+/g, ' ');
    const views = () => Array.from(ui.container.querySelectorAll('[role="tablist"] [role="tab"]')).map((b) => [b.textContent, b.getAttribute('aria-selected')]);
    const rows = () => Array.from(ui.container.querySelectorAll('.RedemptionsTab__row'));

    test('opens on the waiting requests with counts on the groups', async () => {
        const client = fakeClient();
        await mount(client);
        expect(client.getTeamRedemptions).toHaveBeenCalledWith('t1', 'open', '');
        expect(client.getTeamRedemptions).toHaveBeenCalledWith('t1', 'approved', '');
        expect(views()).toEqual([['대기 2', 'true'], ['승인됨 1', 'false'], ['끝남', 'false']]);
    });

    test('a waiting row shows who asked, for what and how often they got it, then reject and approve', async () => {
        await mount(fakeClient());
        const [first, mine] = rows();
        expect(first.textContent).toContain('민지 (개발팀)');
        expect(first.textContent).toContain('커피 쿠폰');
        expect(first.textContent).toContain('50P');
        expect(first.textContent).toContain('같은 리워드 지급 1회');
        expect(first.querySelector('time')?.getAttribute('datetime')).toBe('2026-12-17T00:12:00.000Z');
        expect(Array.from(first.querySelectorAll('button')).map((b) => b.textContent)).toEqual(['반려', '승인']);
        expect(first.querySelector('button')?.getAttribute('aria-label')).toBe('민지 님의 커피 쿠폰 신청 반려');

        // The handler's own request has no buttons.
        expect(mine.textContent).toContain('준호');
        expect(mine.textContent).not.toContain('(');
        expect(mine.textContent).not.toContain('같은 리워드 지급');
        expect(mine.textContent).toContain('내 신청이에요 · 다른 담당자가 처리해요');
        expect(mine.querySelectorAll('button')).toHaveLength(0);
    });

    test('approved rows offer reject and delivered', async () => {
        await mount(fakeClient());
        click(ui.buttonNamed('승인됨 1'));
        await flush();
        expect(views()[1][1]).toBe('true');
        expect(Array.from(rows()[0].querySelectorAll('button')).map((b) => b.textContent)).toEqual(['반려', '지급 완료']);
    });

    test('closed rows show the outcome, who handled it and the note', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.buttonNamed('끝남'));
        await flush();
        expect(client.getTeamRedemptions).toHaveBeenCalledWith('t1', 'closed', '');
        expect(loadNames).toHaveBeenCalledWith(['m1', 'm2']);
        const [rejected, fulfilled, cancelled] = rows();
        expect(rejected.textContent).toContain('반려');
        expect(rejected.textContent).toContain('소라');
        expect(rejected.textContent).toContain('사유: 품절이에요');
        expect(fulfilled.textContent).toContain('지급 완료');
        expect(fulfilled.textContent).toContain('하준');
        expect(fulfilled.textContent).toContain('메모: 책상에 뒀어요');
        expect(cancelled.textContent).toContain('신청자가 취소');
        expect(rejected.querySelectorAll('button')).toHaveLength(0);
    });

    test('approving asks for an optional note, then reloads and announces', async () => {
        const client = fakeClient();
        await mount(client);
        click(rows()[0].querySelectorAll('button')[1]);
        expect(text()).toContain('민지 님의 커피 쿠폰 신청을 승인할까요?');
        typeInto('#rr-redemption-note', '내일 드려요');
        await act(async () => {
            (ui.container.querySelector('[data-modal] button[type="submit"]') as HTMLButtonElement).click();
        });
        await flush();
        expect(client.handleRedemption).toHaveBeenCalledWith('t1', 'd1', 'approve', {note: '내일 드려요'});
        expect(ui.container.querySelector('[data-modal]')).toBeNull();
        expect(ui.container.querySelector('[aria-live="polite"]')?.textContent).toBe('민지 님의 커피 쿠폰 신청을 승인했어요.');
        expect(client.getTeamRedemptions).toHaveBeenCalledTimes(4);
    });

    test('rejecting needs a reason', async () => {
        const client = fakeClient();
        await mount(client);
        click(rows()[0].querySelector('button'));
        const confirm = () => ui.container.querySelector('[data-modal] button[type="submit"]') as HTMLButtonElement;
        expect(text()).toContain('민지 님의 커피 쿠폰 신청을 반려할까요?');
        expect(confirm().disabled).toBe(true);
        typeInto('#rr-redemption-note', '  ');
        expect(confirm().disabled).toBe(true);
        typeInto('#rr-redemption-note', '품절이에요');
        expect(confirm().disabled).toBe(false);
        await act(async () => {
            confirm().click();
        });
        await flush();
        expect(client.handleRedemption).toHaveBeenCalledWith('t1', 'd1', 'reject', {reason: '품절이에요'});
    });

    test('a request someone else handled first closes the dialog and reloads', async () => {
        const decided = new RecognitionApiError({id: 'rr.redemptions.already_decided', message: '이미 처리된 신청이에요.', status_code: 409});
        const client = fakeClient({handleRedemption: jest.fn().mockRejectedValue(decided)});
        await mount(client);
        click(rows()[0].querySelectorAll('button')[1]);
        await act(async () => {
            (ui.container.querySelector('[data-modal] button[type="submit"]') as HTMLButtonElement).click();
        });
        await flush();
        expect(ui.container.querySelector('[data-modal]')).toBeNull();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('이미 처리된 신청이에요.');
        expect(client.getTeamRedemptions).toHaveBeenCalledTimes(4);
    });

    test('other failures stay in the dialog', async () => {
        const long = new RecognitionApiError({id: 'rr.redemptions.note_length', message: '메모는 500자까지 쓸 수 있어요.', status_code: 400, field: 'note'});
        const client = fakeClient({handleRedemption: jest.fn().mockRejectedValue(long)});
        await mount(client);
        click(rows()[0].querySelectorAll('button')[1]);
        await act(async () => {
            (ui.container.querySelector('[data-modal] button[type="submit"]') as HTMLButtonElement).click();
        });
        await flush();
        expect(ui.container.querySelector('[data-modal] [role="alert"]')?.textContent).toBe('메모는 500자까지 쓸 수 있어요.');
    });

    test('a list that fails to load offers a retry', async () => {
        const client = fakeClient({getTeamRedemptions: jest.fn().mockRejectedValue(new Error('down'))});
        await mount(client);
        expect(text()).toContain('교환 신청을 불러오지 못했어요.');
        expect(ui.buttonNamed('다시 시도')).toBeDefined();
    });

    test('an empty group says so', async () => {
        const empty = {items: [], next_cursor: ''};
        await mount(fakeClient({getTeamRedemptions: jest.fn().mockResolvedValue(empty)}));
        expect(views()[0][0]).toBe('대기 0');
        expect(text()).toContain('대기 중인 신청이 없어요.');
    });

    test('more requests load from the cursor', async () => {
        const getTeamRedemptions = jest.fn().mockImplementation((_t: string, view: RedemptionView, cursor: string) => {
            if (view !== 'open') {
                return Promise.resolve({items: [], next_cursor: ''});
            }
            return Promise.resolve(cursor ? {items: [item({id: 'd9', reward_name: '머그컵'})], next_cursor: ''} : {items: OPEN, next_cursor: 'c1'});
        });
        await mount(fakeClient({getTeamRedemptions}));
        expect(views()[0][0]).toBe('대기 2+');
        click(ui.buttonNamed('더 보기'));
        await flush();
        expect(getTeamRedemptions).toHaveBeenCalledWith('t1', 'open', 'c1');
        expect(rows()).toHaveLength(3);
        expect(ui.buttonNamed('더 보기')).toBeUndefined();
    });
});
