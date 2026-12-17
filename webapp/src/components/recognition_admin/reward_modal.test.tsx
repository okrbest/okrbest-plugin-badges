import React from 'react';

import type {Reward} from 'types/recognition';

import RewardModal, {draftFromReward, rewardDraftInvalid, rewardImageTooLarge, rewardInputFromDraft} from './reward_modal';
import type {RewardDraft} from './reward_modal';
import {render} from './test_utils';

// The host provides react-bootstrap at runtime (webpack external); it is not installed for tests.
jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const Modal = ({show, children}: {show: boolean; children?: React.ReactNode}) => (show ? <div data-modal='true'>{children}</div> : null);
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

const COFFEE: Reward = {
    id: 'w1',
    name: '커피 쿠폰',
    description: '아메리카노',
    emoji: 'coffee',
    image_url: '/plugins/x/api/v1/rewards/w1/image?team_id=t1&v=5',
    price: 50,
    stock: 12,
    limit_count: 1,
    limit_period: 'month',
    fulfill_note: '총무팀에서 받아 가세요',
    active: true,
};

type Props = React.ComponentProps<typeof RewardModal>;

function modal(props: Partial<Props> = {}, locale = 'ko') {
    return render(
        <RewardModal
            show={true}
            mode='add'
            draft={draftFromReward(null)}
            onChange={jest.fn()}
            saving={false}
            fieldErrors={{}}
            formError=''
            krwValue={null}
            imageURL={null}
            imageBusy={false}
            imageError=''
            emojiFound={true}
            renderEmoji={(name) => <i data-emoji={name}/>}
            onPickImage={jest.fn()}
            onDeleteImage={jest.fn()}
            onSubmit={jest.fn()}
            onCancel={jest.fn()}
            onExited={jest.fn()}
            {...props}
        />,
        locale,
    );
}

const text = (html: string) => html.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ');
const submit = (html: string) => html.match(/<button[^>]*type="submit"[^>]*>[^]*?<\/button>/)?.[0] ?? '';

describe('reward draft', () => {
    test('a new item starts empty, unlimited and without a limit', () => {
        expect(draftFromReward(null)).toEqual({
            name: '', description: '', emoji: '', price: '', unlimited: true, stock: '', limitPeriod: '', limitCount: '1', fulfillNote: '', active: true,
        });
    });

    test('an item becomes a draft and back', () => {
        const draft = draftFromReward(COFFEE);
        expect(draft).toEqual({
            name: '커피 쿠폰',
            description: '아메리카노',
            emoji: 'coffee',
            price: '50',
            unlimited: false,
            stock: '12',
            limitPeriod: 'month',
            limitCount: '1',
            fulfillNote: '총무팀에서 받아 가세요',
            active: true,
        });
        expect(rewardInputFromDraft(draft)).toEqual({
            name: '커피 쿠폰',
            description: '아메리카노',
            emoji: 'coffee',
            price: 50,
            stock: 12,
            limit_count: 1,
            limit_period: 'month',
            fulfill_note: '총무팀에서 받아 가세요',
            active: true,
        });
    });

    test('unlimited, no limit and no emoji are sent as null', () => {
        const input = rewardInputFromDraft({...draftFromReward(null), name: '반차', price: '300', stock: '5', limitCount: '3'});
        expect(input).toMatchObject({emoji: null, stock: null, limit_count: null, limit_period: null, price: 300});
    });

    test.each([
        ['no name', {name: '  '}],
        ['a long name', {name: 'a'.repeat(65)}],
        ['no price', {price: ''}],
        ['a zero price', {price: '0'}],
        ['a price with a fraction', {price: '1.5'}],
        ['a price over the top', {price: '1000001'}],
        ['a negative stock', {unlimited: false, stock: '-1'}],
        ['an empty stock', {unlimited: false, stock: ''}],
        ['a limit of 0', {limitPeriod: 'month', limitCount: '0'}],
        ['a limit over 100', {limitPeriod: 'year', limitCount: '101'}],
        ['a bad emoji', {emoji: 'Not Emoji'}],
        ['a long note', {fulfillNote: 'a'.repeat(1001)}],
    ] as Array<[string, Partial<RewardDraft>]>)('%s cannot be saved', (_, change) => {
        expect(rewardDraftInvalid({...draftFromReward(null), name: '커피', price: '50', ...change})).toBe(true);
    });

    test('a complete draft can be saved', () => {
        expect(rewardDraftInvalid({...draftFromReward(null), name: '커피', price: '50'})).toBe(false);
    });

    test('images over 1MB are stopped before uploading', () => {
        expect(rewardImageTooLarge({size: 1_048_576} as File)).toBe(false);
        expect(rewardImageTooLarge({size: 1_048_577} as File)).toBe(true);
    });
});

describe('reward modal', () => {
    test('a new item shows its fields in order and no image controls yet', () => {
        const html = text(modal());
        expect(html).toContain('리워드 추가');
        const order = ['이미지', '이름', '설명', '이모지', '가격', '재고', '1인당 한도', '받는 방법'].map((label) => html.indexOf(label));
        expect(order.every((at) => at >= 0)).toBe(true);
        expect([...order].sort((a, b) => a - b)).toEqual(order);
        expect(html).toContain('저장한 뒤 이미지를 올릴 수 있어요.');
        expect(html).not.toContain('이미지 올리기');
        expect(html).not.toContain('구성원에게 보이기');
    });

    test('an item being edited shows its image with upload and remove, and the show switch', () => {
        const raw = modal({mode: 'edit', draft: draftFromReward(COFFEE), imageURL: COFFEE.image_url});
        expect(raw).toContain(`src="${COFFEE.image_url?.replace(/&/g, '&amp;')}"`);
        expect(raw).toContain('accept="image/png,image/jpeg"');
        expect(raw).toMatch(/<img[^>]*width="72"[^>]*height="72"/);
        expect(text(raw)).toContain('이미지 올리기');
        expect(text(raw)).toContain('이미지 지우기');
        expect(text(raw)).toContain('구성원에게 보이기');
        expect(submit(raw)).toContain('저장');
    });

    test('without an image there is nothing to remove', () => {
        const html = text(modal({mode: 'edit', draft: draftFromReward(COFFEE), imageURL: null}));
        expect(html).toContain('이미지 올리기');
        expect(html).not.toContain('이미지 지우기');
    });

    test('the price shows its won value when the team set one', () => {
        expect(text(modal({draft: {...draftFromReward(null), price: '50'}, krwValue: 100}))).toContain('5,000원 상당');
        expect(text(modal({draft: {...draftFromReward(null), price: '50'}, krwValue: null}))).not.toContain('원 상당');
    });

    test('unlimited stock turns the stock number off', () => {
        expect(modal()).toMatch(/<input[^>]*id="rr-reward-stock"[^>]*disabled=""/);
        expect(modal({draft: {...draftFromReward(null), unlimited: false}})).not.toMatch(/<input[^>]*id="rr-reward-stock"[^>]*disabled=""/);
    });

    test('a limit count is asked for only with a period', () => {
        expect(modal()).toMatch(/<input[^>]*id="rr-reward-limit_count"[^>]*disabled=""/);
        expect(modal({draft: {...draftFromReward(null), limitPeriod: 'quarter'}})).not.toMatch(/<input[^>]*id="rr-reward-limit_count"[^>]*disabled=""/);
    });

    test('a server field error sits under its field and marks it invalid', () => {
        const html = modal({draft: {...draftFromReward(null), name: '커피', price: '50'}, fieldErrors: {name: '같은 이름의 리워드가 이미 있어요.'}});
        expect(html).toMatch(/<input[^>]*id="rr-reward-name"[^>]*aria-invalid="true"/);
        expect(html).toMatch(/aria-describedby="[^"]*rr-reward-name-error/);
        expect(text(html)).toContain('같은 이름의 리워드가 이미 있어요.');
    });

    test('an image error is shown with the image', () => {
        const html = text(modal({mode: 'edit', draft: draftFromReward(COFFEE), imageURL: null, imageError: '이미지는 1MB까지 올릴 수 있어요.'}));
        expect(html).toContain('이미지는 1MB까지 올릴 수 있어요.');
    });

    test('saving is off while the draft is incomplete or saving', () => {
        expect(submit(modal())).toContain('disabled');
        expect(submit(modal({draft: {...draftFromReward(null), name: '커피', price: '50'}}))).not.toContain('disabled');
        expect(submit(modal({draft: {...draftFromReward(null), name: '커피', price: '50'}, saving: true}))).toContain('disabled');
    });

    test('English has its own words', () => {
        const html = text(modal({mode: 'edit', draft: {...draftFromReward(COFFEE)}, krwValue: 100, imageURL: COFFEE.image_url}, 'en'));
        expect(html).toContain('Edit reward');
        expect(html).toContain('Upload image');
        expect(html).toContain('Worth ₩5,000');
    });
});
