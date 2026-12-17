import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import type {MyPoints, Redemption, RedemptionList, RedemptionRequest, RedemptionResult, Reward, RewardList} from 'types/recognition';

import {RewardsTab} from './rewards_tab';

import {deferred, mountUI} from '../recognition_card/test_mount';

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

const reward = (patch: Partial<Reward>): Reward => ({
    id: 'w1',
    name: '커피 쿠폰',
    description: '',
    emoji: null,
    image_url: null,
    price: 50,
    stock: null,
    limit_count: null,
    limit_period: null,
    fulfill_note: '',
    active: true,
    my_period_count: 0,
    ...patch,
});

const redemption = (patch: Partial<Redemption>): Redemption => ({
    id: 'd1',
    reward_id: 'w1',
    reward_name: '커피 쿠폰',
    price: 50,
    status: 'requested',
    requested_at: Date.UTC(2026, 11, 17, 3, 0),
    decided_by: null,
    decided_at: null,
    decision_note: null,
    fulfilled_by: null,
    fulfilled_at: null,
    fulfill_memo: null,
    cancelled_at: null,
    mine: true,
    ...patch,
});

const points = (patch: Partial<Extract<MyPoints, {enabled: true}>> = {}): MyPoints => ({
    enabled: true,
    balance: 150,
    allowance: 100,
    used: 0,
    remaining: 100,
    per_recipient_max: 30,
    redeemable: 120,
    pending_recent: 30,
    open_redemptions: 1,
    entries: [],
    next_cursor: '',
    ...patch,
});

const CATALOG: RewardList = {
    krw_value: 100,
    items: [
        reward({id: 'w1', name: '커피 쿠폰', description: '아메리카노 한 잔', price: 50, stock: 12, limit_count: 1, limit_period: 'month', image_url: '/img/w1?v=1', fulfill_note: '총무팀에서 받아 가세요'}),
        reward({id: 'w2', name: '반차 쿠폰', price: 300}),
        reward({id: 'w3', name: '간식 박스', price: 80, stock: 0, emoji: 'coffee'}),
        reward({id: 'w4', name: '머그컵', price: 30, limit_count: 1, limit_period: 'year', my_period_count: 1}),
    ],
};

// fakeClient answers each read at once, and keeps the requests for the test to answer.
function fakeClient(me: MyPoints = points(), catalog: RewardList = CATALOG, mine: RedemptionList = {items: [], next_cursor: ''}) {
    const requests: Array<{teamId: string; body: RedemptionRequest; answer: ReturnType<typeof deferred<RedemptionResult>>}> = [];
    return {
        requests,
        getMyPoints: jest.fn(() => Promise.resolve(me)),
        getRewards: jest.fn(() => Promise.resolve(catalog)),
        getMyRedemptions: jest.fn(() => Promise.resolve(mine)),
        cancelRedemption: jest.fn((teamId: string, id: string) => Promise.resolve(redemption({id, status: 'cancelled'}))),
        requestRedemption: jest.fn((teamId: string, body: RedemptionRequest) => {
            const answer = deferred<RedemptionResult>();
            requests.push({teamId, body, answer});
            return answer.promise;
        }),
    };
}

async function settle() {
    await act(async () => {
        await Promise.resolve();
        await Promise.resolve();
        await Promise.resolve();
    });
}

async function mountTab(client: ReturnType<typeof fakeClient>) {
    const ui = mountUI(
        <RewardsTab
            client={client}
            teamId='team1'
            renderEmoji={(name) => <span data-emoji={name}/>}
        />,
    );
    await settle();
    const rows = () => Array.from(ui.container.querySelectorAll('.RewardsTab__item'));
    const rowOf = (name: string) => rows().find((r) => r.querySelector('.RewardsTab__name')?.textContent === name) as HTMLElement;
    const dialog = () => ui.container.querySelector('[data-modal]') as HTMLElement | null;
    const inDialog = (text: string) => Array.from(dialog()?.querySelectorAll('button') ?? []).find((b) => b.textContent === text) as HTMLButtonElement;
    return {...ui, rows, rowOf, dialog, inDialog};
}

describe('rewards tab', () => {
    test('shows what the viewer can spend, and when recent points can be spent', async () => {
        const client = fakeClient();
        const {container, unmount} = await mountTab(client);
        expect(container.querySelector('.RewardsTab__label')?.textContent).toBe('교환할 수 있는 포인트');
        expect(container.querySelector('.RewardsTab__balance')?.textContent).toBe('120P');
        expect(container.querySelector('.RewardsTab__pending')?.textContent).toBe('방금 받은 30P는 15분 뒤에 쓸 수 있어요');
        expect(client.getRewards).toHaveBeenCalledWith('team1', false);
        expect(client.getMyRedemptions).toHaveBeenCalledWith('team1', '');
        unmount();
    });

    test('says nothing about recent points when there are none', async () => {
        const {container, unmount} = await mountTab(fakeClient(points({pending_recent: 0})));
        expect(container.querySelector('.RewardsTab__pending')).toBeNull();
        unmount();
    });

    test('shows each item with its facts, and a button or the reason it cannot be asked for', async () => {
        const {rows, rowOf, unmount} = await mountTab(fakeClient());
        expect(rows().map((r) => r.querySelector('.RewardsTab__name')?.textContent)).toEqual(['커피 쿠폰', '반차 쿠폰', '간식 박스', '머그컵']);

        const coffee = rowOf('커피 쿠폰');
        expect(coffee.querySelector('img')?.getAttribute('alt')).toBe('커피 쿠폰');
        expect(['width', 'height', 'loading'].map((a) => coffee.querySelector('img')?.getAttribute(a))).toEqual(['40', '40', 'lazy']);
        expect(coffee.querySelector('.RewardsTab__price')?.textContent).toBe('50P');
        expect(coffee.querySelector('.RewardsTab__description')?.textContent).toBe('아메리카노 한 잔');
        expect(coffee.querySelector('.RewardsTab__facts')?.textContent).toBe('5,000원 상당 · 재고 12 · 월 1회');
        expect(coffee.querySelector('button')?.textContent).toBe('교환 신청');

        // FR: reasons are words, not color alone.
        expect(rowOf('반차 쿠폰').querySelector('button')).toBeNull();
        expect(rowOf('반차 쿠폰').querySelector('.RewardsTab__reason')?.textContent).toBe('포인트가 부족해요');
        expect(rowOf('간식 박스').querySelector('.RewardsTab__reason')?.textContent).toBe('품절');
        expect(rowOf('간식 박스').querySelector('[data-emoji="coffee"]')?.closest('[aria-hidden="true"]')).not.toBeNull();
        expect(rowOf('머그컵').querySelector('.RewardsTab__reason')?.textContent).toBe('이번 기간에 신청했어요');
        unmount();
    });

    test('says when there is nothing to redeem, and hides an empty request list', async () => {
        const {container, unmount} = await mountTab(fakeClient(points(), {krw_value: null, items: []}));
        expect(container.querySelector('.RewardsTab__empty')?.textContent).toBe('아직 준비된 리워드가 없어요.');
        expect(container.querySelector('.RewardsTab__mine')).toBeNull();
        unmount();
    });

    test('with points off shows only the viewer\'s requests', async () => {
        const client = fakeClient({enabled: false, open_redemptions: 1}, CATALOG, {items: [redemption({})], next_cursor: ''});
        const {container, unmount} = await mountTab(client);
        expect(client.getRewards).not.toHaveBeenCalled();
        expect(container.querySelector('.RewardsTab__summary')).toBeNull();
        expect(container.querySelector('.RewardsTab__items')).toBeNull();
        expect(container.querySelectorAll('.RewardsTab__request')).toHaveLength(1);

        // US7 AC1: the open request can still be cancelled.
        expect(container.querySelector('button[aria-label="커피 쿠폰 신청 취소"]')).not.toBeNull();
        unmount();
    });

    test('lists the viewer\'s requests with their status, a rejection with its reason, and more', async () => {
        const mine = {
            items: [
                redemption({id: 'd1', status: 'requested'}),
                redemption({id: 'd2', reward_name: '간식 박스', price: 80, status: 'fulfilled', requested_at: Date.UTC(2026, 11, 3, 3, 0)}),
                redemption({id: 'd3', status: 'rejected', decision_note: '재고가 없어요'}),
                redemption({id: 'd4', status: 'approved'}),
                redemption({id: 'd5', status: 'cancelled'}),
            ],
            next_cursor: '5_d5',
        };
        const client = fakeClient(points(), CATALOG, mine);
        const {container, unmount, buttonNamed} = await mountTab(client);
        const requests = Array.from(container.querySelectorAll('.RewardsTab__request'));
        expect(requests.map((r) => r.querySelector('.RewardsTab__status')?.textContent)).toEqual(['승인 대기', '지급 완료', '반려됨', '승인됨', '취소함']);
        expect(requests[1].textContent).toContain('간식 박스');
        expect(requests[1].textContent).toContain('80P');
        expect(requests[1].querySelector('time')?.textContent).toBe('12월 3일');
        expect(requests[2].querySelector('.RewardsTab__reason')?.textContent).toBe('사유: 재고가 없어요');

        client.getMyRedemptions.mockResolvedValueOnce({items: [redemption({id: 'd6'})], next_cursor: ''});
        act(() => buttonNamed('더 보기')!.click());
        await settle();
        expect(client.getMyRedemptions).toHaveBeenLastCalledWith('team1', '5_d5');
        expect(container.querySelectorAll('.RewardsTab__request')).toHaveLength(6);
        expect(buttonNamed('더 보기')).toBeUndefined();
        unmount();
    });
});

describe('redeem dialog', () => {
    test('shows the price, what is left and how to get it, and focuses its title', async () => {
        const {rowOf, dialog, unmount} = await mountTab(fakeClient());
        act(() => rowOf('커피 쿠폰').querySelector('button')!.click());
        const d = dialog()!;
        expect(d.querySelector('h2')?.textContent).toBe('커피 쿠폰을 교환할까요?');
        expect(document.activeElement).toBe(d.querySelector('h2 [tabindex="-1"]'));
        expect(d.textContent).toContain('가격50P');
        expect(d.textContent).toContain('신청 뒤 남는 포인트70P');
        expect(d.textContent).toContain('받는 방법: 총무팀에서 받아 가세요');
        expect(d.textContent).toContain('담당자가 확인하면 DM으로 알려 드려요.');
        unmount();
    });

    test('closes on Escape and on cancel, back to the button that opened it', async () => {
        const {rowOf, dialog, inDialog, unmount} = await mountTab(fakeClient());
        const opener = rowOf('커피 쿠폰').querySelector('button')!;
        act(() => opener.click());
        act(() => {
            dialog()!.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}));
        });
        expect(dialog()).toBeNull();
        expect(document.activeElement).toBe(opener);

        act(() => opener.click());
        act(() => inDialog('취소').click());
        expect(dialog()).toBeNull();
        expect(document.activeElement).toBe(opener);
        unmount();
    });

    test('asks once while waiting, then reloads and says it was sent', async () => {
        const client = fakeClient();
        const {container, rowOf, dialog, inDialog, unmount} = await mountTab(client);
        act(() => rowOf('커피 쿠폰').querySelector('button')!.click());
        act(() => inDialog('교환 신청').click());
        expect(inDialog('교환 신청').disabled).toBe(true);
        act(() => inDialog('교환 신청').click());
        expect(client.requests).toHaveLength(1);
        const {teamId, body} = client.requests[0];
        expect(teamId).toBe('team1');
        expect(body).toEqual({reward_id: 'w1', expected_price: 50, request_key: expect.stringMatching(/^[A-Za-z0-9_-]{1,64}$/)});

        await act(async () => client.requests[0].answer.resolve({redemption: redemption({}), redeemable: 70}));
        await settle();
        expect(dialog()).toBeNull();
        expect(client.getMyPoints).toHaveBeenCalledTimes(2);
        expect(client.getRewards).toHaveBeenCalledTimes(2);
        expect(client.getMyRedemptions).toHaveBeenCalledTimes(2);
        const live = container.querySelector('[aria-live="polite"]');
        expect(live?.textContent).toBe('신청했어요');
        unmount();
    });

    test('shows a refusal inside, keeps the key on a retry, and makes a new key next time', async () => {
        const client = fakeClient();
        const {rowOf, dialog, inDialog, unmount} = await mountTab(client);
        act(() => rowOf('커피 쿠폰').querySelector('button')!.click());
        act(() => inDialog('교환 신청').click());
        await act(async () => client.requests[0].answer.reject(new RecognitionApiError({id: 'rr.redemptions.sold_out', message: '품절된 리워드예요.', status_code: 409})));
        expect(dialog()!.querySelector('[role="alert"]')?.textContent).toBe('품절된 리워드예요.');
        expect(inDialog('교환 신청').disabled).toBe(false);

        act(() => inDialog('교환 신청').click());
        expect(client.requests[1].body.request_key).toBe(client.requests[0].body.request_key);
        await act(async () => client.requests[1].answer.reject(new Error('offline')));
        act(() => inDialog('취소').click());

        act(() => rowOf('커피 쿠폰').querySelector('button')!.click());
        act(() => inDialog('교환 신청').click());
        expect(client.requests[2].body.request_key).not.toBe(client.requests[0].body.request_key);
        unmount();
    });

    test('redraws with the new price when the price changed', async () => {
        const client = fakeClient();
        const {rowOf, dialog, inDialog, unmount} = await mountTab(client);
        act(() => rowOf('커피 쿠폰').querySelector('button')!.click());
        act(() => inDialog('교환 신청').click());
        await act(async () => client.requests[0].answer.reject(new RecognitionApiError({
            id: 'rr.redemptions.price_changed', message: '가격이 바뀌었어요. 새 가격을 확인하고 다시 신청해 주세요.', status_code: 409, existing_value: 60,
        })));
        expect(dialog()!.textContent).toContain('가격60P');
        expect(dialog()!.textContent).toContain('신청 뒤 남는 포인트60P');
        expect(dialog()!.querySelector('[role="alert"]')?.textContent).toBe('가격이 바뀌었어요. 새 가격을 확인하고 다시 신청해 주세요.');

        act(() => inDialog('교환 신청').click());
        expect(client.requests[1].body.expected_price).toBe(60);
        unmount();
    });
});

describe('canceling a request', () => {
    const mine = {items: [redemption({id: 'd1'}), redemption({id: 'd4', status: 'approved'})], next_cursor: ''};

    test('only a waiting request has a cancel button, named for its item', async () => {
        const {container, unmount} = await mountTab(fakeClient(points(), CATALOG, mine));
        const [waiting, approved] = Array.from(container.querySelectorAll('.RewardsTab__request'));
        expect(waiting.querySelector('button')?.textContent).toBe('취소');
        expect(waiting.querySelector('button')?.getAttribute('aria-label')).toBe('커피 쿠폰 신청 취소');
        expect(approved.querySelector('button')).toBeNull();
        unmount();
    });

    test('asks first, and keeping it puts focus back on the button', async () => {
        const client = fakeClient(points(), CATALOG, mine);
        const {container, unmount, buttonNamed} = await mountTab(client);
        const row = () => container.querySelector('.RewardsTab__request') as HTMLElement;
        act(() => (row().querySelector('button') as HTMLButtonElement).click());
        const question = row().querySelector('.RewardsTab__confirm');
        expect(question?.textContent).toBe('신청을 취소할까요? 50P를 돌려받아요.');
        expect(document.activeElement).toBe(question);
        act(() => buttonNamed('그대로 두기')!.click());
        expect(row().querySelector('.RewardsTab__confirm')).toBeNull();
        expect(document.activeElement).toBe(row().querySelector('button'));
        expect(client.cancelRedemption).not.toHaveBeenCalled();
        unmount();
    });

    test('cancels once, reloads, says the points came back and focuses the list', async () => {
        const client = fakeClient(points(), CATALOG, mine);
        const answer = deferred<Redemption>();
        client.cancelRedemption.mockReturnValueOnce(answer.promise);
        const {container, unmount, buttonNamed} = await mountTab(client);
        act(() => (container.querySelector('.RewardsTab__request button') as HTMLButtonElement).click());
        act(() => buttonNamed('신청 취소')!.click());
        expect(buttonNamed('신청 취소')!.disabled).toBe(true);
        act(() => buttonNamed('신청 취소')!.click());
        expect(client.cancelRedemption).toHaveBeenCalledTimes(1);
        expect(client.cancelRedemption).toHaveBeenCalledWith('team1', 'd1');

        await act(async () => answer.resolve(redemption({status: 'cancelled'})));
        await settle();
        expect(client.getMyPoints).toHaveBeenCalledTimes(2);
        expect(container.querySelector('.RewardsTab__announce')?.textContent).toBe('커피 쿠폰 신청을 취소했어요. 50P를 돌려받았어요.');
        expect(document.activeElement?.textContent).toBe('내 신청');
        unmount();
    });

    test('a request already handled says so and reloads', async () => {
        const client = fakeClient(points(), CATALOG, mine);
        client.cancelRedemption.mockRejectedValueOnce(new RecognitionApiError({id: 'rr.redemptions.already_decided', message: '이미 처리된 신청이에요.', status_code: 409}));
        const {container, unmount, buttonNamed} = await mountTab(client);
        act(() => (container.querySelector('.RewardsTab__request button') as HTMLButtonElement).click());
        await act(async () => buttonNamed('신청 취소')!.click());
        await settle();
        expect(container.querySelector('.RewardsTab__mine [role="alert"]')?.textContent).toBe('이미 처리된 신청이에요.');
        expect(client.getMyPoints).toHaveBeenCalledTimes(2);
        unmount();
    });
});
