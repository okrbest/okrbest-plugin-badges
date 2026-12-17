import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import type {Reward, RewardList} from 'types/recognition';

import RewardsTab, {RewardsList} from './rewards_tab';
import {render} from './test_utils';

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
    ...patch,
});

const ITEMS: Reward[] = [
    reward({id: 'w1', name: '커피 쿠폰', price: 50, stock: 12, limit_count: 1, limit_period: 'month', image_url: '/img/w1?v=1'}),
    reward({id: 'w2', name: '반차 쿠폰', price: 300, emoji: 'palm_tree'}),
    reward({id: 'w3', name: '머그컵', price: 30, active: false}),
    reward({id: 'w4', name: '텀블러', price: 40, active: false}),
];

type ListProps = React.ComponentProps<typeof RewardsList>;

const list = (props: Partial<ListProps> = {}, locale = 'ko') => render(
    <RewardsList
        items={ITEMS}
        pointsEnabled={true}
        announcement=''
        onAdd={jest.fn()}
        onEdit={jest.fn()}
        renderEmoji={(name) => <i data-emoji={name}/>}
        {...props}
    />,
    locale,
);

const text = (html: string) => html.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ');

describe('rewards list', () => {
    test('shows each item with its price, stock and limit', () => {
        const html = text(list());
        expect(html).toContain('커피 쿠폰 50P 재고 12 월 1회');
        expect(html).toContain('반차 쿠폰 300P 무제한 한도 없음');
    });

    test('shows the image, else the emoji, else the gift icon', () => {
        const html = list();
        expect(html).toMatch(/<img[^>]*src="\/img\/w1\?v=1"[^>]*>/);
        expect(html.match(/<img[^>]*src="\/img\/w1\?v=1"[^>]*>/)?.[0]).toMatch(/width="40".*height="40".*loading="lazy"|loading="lazy".*width="40".*height="40"/);
        expect(html).toContain('data-emoji="palm_tree"');
        expect(html).toContain('RecognitionAdmin__rewardGift');
    });

    test('keeps hidden items in their own group with a count', () => {
        const html = text(list());
        expect(html).toContain('숨긴 리워드 (2)');
        expect(html.indexOf('반차 쿠폰')).toBeLessThan(html.indexOf('숨긴 리워드'));
        expect(html.indexOf('숨긴 리워드')).toBeLessThan(html.indexOf('머그컵'));
    });

    test('each edit button names its item', () => {
        expect(list()).toContain('aria-label="커피 쿠폰 고치기"');
    });

    test('says when points are off', () => {
        expect(text(list({pointsEnabled: false}))).toContain('포인트가 꺼져 있어 구성원은 아직 신청할 수 없어요.');
        expect(text(list())).not.toContain('포인트가 꺼져 있어');
    });

    test('an empty catalog invites the first item', () => {
        const html = text(list({items: []}));
        expect(html).toContain('아직 리워드가 없어요.');
        expect(html).not.toContain('숨긴 리워드');
    });
});

const flush = () => act(async () => {
    await Promise.resolve();
});

function fakeClient(over: Partial<Record<keyof Client, jest.Mock>> = {}) {
    const listBody: RewardList = {krw_value: 100, items: ITEMS};
    return {
        getRewards: jest.fn().mockResolvedValue(listBody),
        createReward: jest.fn().mockResolvedValue(reward({id: 'w9', name: '책', price: 80})),
        updateReward: jest.fn().mockImplementation((_t: string, id: string, patch: Partial<Reward>) => Promise.resolve(reward({id, ...patch}))),
        uploadRewardImage: jest.fn().mockResolvedValue({image_url: '/img/w9?v=2'}),
        deleteRewardImage: jest.fn().mockResolvedValue({image_url: null}),
        ...over,
    } as unknown as Client & Record<string, jest.Mock>;
}

describe('rewards tab', () => {
    let ui: ReturnType<typeof mountUI>;
    beforeEach(() => {
        window.requestAnimationFrame = (cb: FrameRequestCallback) => {
            cb(0);
            return 0;
        };
    });
    afterEach(() => ui?.unmount());

    const mount = async (client: Client) => {
        ui = mountUI(
            <RewardsTab
                client={client}
                teamID='t1'
                pointsEnabled={true}
                renderEmoji={(name) => <i data-emoji={name}/>}
                emojiExists={() => true}
            />,
        );
        await flush();
    };
    const click = (el: Element | null | undefined) => act(() => {
        (el as HTMLElement).click();
    });
    const type = (id: string, value: string) => act(() => {
        const input = ui.container.querySelector(`#${id}`) as HTMLInputElement;
        const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
        setter?.call(input, value);
        input.dispatchEvent(new Event('input', {bubbles: true}));
    });

    test('loads the whole catalog, hidden items too', async () => {
        const client = fakeClient();
        await mount(client);
        expect(client.getRewards).toHaveBeenCalledWith('t1', true);
        expect(ui.container.textContent).toContain('커피 쿠폰');
    });

    test('a new item is saved, then the image area opens', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.buttonNamed('리워드 추가'));
        type('rr-reward-name', '책');
        type('rr-reward-price', '80');
        await act(async () => {
            (ui.container.querySelector('button[type="submit"]') as HTMLButtonElement).click();
        });
        await flush();
        expect(client.createReward).toHaveBeenCalledWith('t1', expect.objectContaining({name: '책', price: 80, stock: null}));
        expect(ui.container.textContent).toContain('리워드 고치기');
        expect(ui.container.textContent).toContain('이미지 올리기');
        expect(client.getRewards).toHaveBeenCalledTimes(2);
    });

    test('a refused name goes under the name field', async () => {
        const taken = new RecognitionApiError({id: 'rr.rewards.name_taken', message: '같은 이름의 리워드가 이미 있어요.', status_code: 409, field: 'name'});
        const client = fakeClient({createReward: jest.fn().mockRejectedValue(taken)});
        await mount(client);
        click(ui.buttonNamed('리워드 추가'));
        type('rr-reward-name', '커피 쿠폰');
        type('rr-reward-price', '50');
        await act(async () => {
            (ui.container.querySelector('button[type="submit"]') as HTMLButtonElement).click();
        });
        await flush();
        expect(ui.container.querySelector('#rr-reward-name')?.getAttribute('aria-invalid')).toBe('true');
        expect(ui.container.textContent).toContain('같은 이름의 리워드가 이미 있어요.');
    });

    test('editing sends the whole draft and closes', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.container.querySelector('[aria-label="반차 쿠폰 고치기"]'));
        type('rr-reward-price', '250');
        await act(async () => {
            (ui.container.querySelector('button[type="submit"]') as HTMLButtonElement).click();
        });
        await flush();
        expect(client.updateReward).toHaveBeenCalledWith('t1', 'w2', expect.objectContaining({price: 250, emoji: 'palm_tree', stock: null}));
        expect(ui.container.querySelector('[data-modal]')).toBeNull();
    });

    test('an image over 1MB is stopped before uploading', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.container.querySelector('[aria-label="커피 쿠폰 고치기"]'));
        const input = ui.container.querySelector('input[type="file"]') as HTMLInputElement;
        const big = new File([new Uint8Array(1_048_577)], 'big.png', {type: 'image/png'});
        Object.defineProperty(input, 'files', {value: [big]});
        await act(async () => {
            input.dispatchEvent(new Event('change', {bubbles: true}));
        });
        expect(client.uploadRewardImage).not.toHaveBeenCalled();
        expect(ui.container.textContent).toContain('이미지는 1MB까지 올릴 수 있어요.');
    });

    test('an image is uploaded and shown', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.container.querySelector('[aria-label="반차 쿠폰 고치기"]'));
        const input = ui.container.querySelector('input[type="file"]') as HTMLInputElement;
        const small = new File([new Uint8Array(10)], 'small.png', {type: 'image/png'});
        Object.defineProperty(input, 'files', {value: [small]});
        await act(async () => {
            input.dispatchEvent(new Event('change', {bubbles: true}));
        });
        await flush();
        expect(client.uploadRewardImage).toHaveBeenCalledWith('t1', 'w2', small);
        expect(ui.container.querySelector('[data-modal] img')?.getAttribute('src')).toBe('/img/w9?v=2');
    });
});
