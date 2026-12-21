import React, {act} from 'react';

import type {RecognitionCardState} from 'types/recognition';

import {CardView} from './card_view';
import {cardState} from './test_fixtures';
import {mountUI} from './test_mount';

import {render} from '../recognition_admin/test_utils';

jest.mock('../utils/emoji', () => ({
    __esModule: true,
    default: ({emojiName}: {emojiName: string}) => <span data-emoji={emojiName}/>,
}));

// view renders the card as reader sees it.
function view(state: RecognitionCardState = cardState(), reader = 'sora', locale = 'ko') {
    return render(
        <CardView
            state={state}
            currentUserId={reader}
        />,
        locale,
    );
}

describe('recognition card view', () => {
    test('is an article named by its headline', () => {
        const html = view();
        expect(html).toMatch(/^<article class="RecognitionCard" aria-label="지훈님이 민지님, 준호님을 칭찬했어요">/);
        expect(html).toContain('<i class="icon icon-star-outline" aria-hidden="true"></i>');
        expect(view(cardState(), 'sora', 'en')).toContain('aria-label="지훈 recognized 민지, 준호"');
    });

    test('names a thank-you message for who is reading it', () => {
        const thanks = cardState({visibility: 'private', channel_id: '', post_id: ''});
        expect(view(thanks, 'minji')).toContain('aria-label="지훈님이 감사 메시지를 보냈어요"');
        expect(view(thanks, 'jihoon')).toContain('aria-label="민지님, 준호님에게 감사 메시지를 보냈어요"');
    });

    test('names an award and its winner, not the bot', () => {
        const award = cardState({
            award: {name: '이달의 동료'},
            sender: {id: 'bot', username: 'badges', display_name: 'badges'},
            recipients: [{id: 'minji', username: 'minji', display_name: '민지'}],
        });
        expect(view(award)).toContain('aria-label="이달의 동료 수상을 축하해요: 민지님"');
        expect(view(award, 'sora', 'en')).toContain('aria-label="이달의 동료: congratulations, 민지"');
        expect(view(award)).not.toContain('badges');
    });

    test('shows the message as written: line breaks kept, no markdown, no links', () => {
        const html = view();
        expect(html).toContain('<p class="RecognitionCard__message">배포 장애를 밤새 막아 줘서 고마워요\n롤백까지 **마무리** 해 줬어요 https://example.com</p>');
        expect(html).not.toContain('<strong>');
        expect(html).not.toContain('href="https://example.com"');
    });

    test('shows values and the badge as chips, or no chip row', () => {
        const html = view();
        expect(html).toContain('<span data-emoji="fire"></span>주도성');
        expect(html).toContain('<span data-emoji="rescue"></span><span class="sr-only">배지</span>위기 해결사');
        expect(view(cardState({values: [], badge: null}))).not.toContain('RecognitionCard__chips');
    });

    test('shows the points each recipient got as one plain chip after the others', () => {
        const pointed = (n: number | null, people = 2) => cardState({
            recipients: [
                {id: 'minji', username: 'minji', display_name: '민지', points: n},
                {id: 'junho', username: 'junho', display_name: '준호', points: n},
            ].slice(0, people),
        });

        const many = view(pointed(10));
        expect(many).toContain('위기 해결사</li><li class="RecognitionCard__chip"><span aria-hidden="true">+10P 한 사람에게</span><span class="sr-only">포인트 10P, 한 사람에게</span></li></ul>');
        expect(view(pointed(10, 1))).toContain('<span aria-hidden="true">+10P</span><span class="sr-only">포인트 10P</span>');
        expect(view(pointed(10), 'sora', 'en')).toContain('<span aria-hidden="true">+10P each</span><span class="sr-only">10 points each</span>');
        expect(view(pointed(10000, 1))).toContain('<span aria-hidden="true">+10,000P</span><span class="sr-only">포인트 10,000P</span>');
        expect(view(pointed(10, 1), 'sora', 'en')).toContain('<span class="sr-only">10 points</span>');

        expect(view(pointed(null))).not.toContain('P</span>');
        expect(view(cardState())).not.toContain('sr-only">포인트');
        expect(view(cardState({values: [], badge: null, recipients: pointed(5).recipients}))).toContain('RecognitionCard__chips');
    });

    // specs/024-award-voting/contracts/ui.md §8: the bonus sits where the points chip would.
    test('shows an award bonus as the points chip', () => {
        const award = (bonus?: number) => cardState({
            award: {name: '이달의 동료', bonus_points: bonus},
            sender: {id: 'bot', username: 'badges', display_name: 'badges'},
            recipients: [{id: 'minji', username: 'minji', display_name: '민지', points: null}],
        });
        expect(view(award(50))).toContain('<li class="RecognitionCard__chip"><span aria-hidden="true">+50P</span><span class="sr-only">포인트 50P</span></li>');
        expect(view(award())).not.toContain('P</span>');
        expect(view(award(0))).not.toContain('P</span>');
    });

    test('links the recognized message when there is one', () => {
        expect(view()).toContain('<a class="RecognitionCard__source" href="http://localhost/dev/pl/src1">원본 메시지 보기</a>');
        expect(view(cardState({source_post_link: ''}))).not.toContain('RecognitionCard__source');
    });

    test('shows when it was sent and what the footer holds', () => {
        const html = render(
            <CardView
                state={cardState()}
                currentUserId='sora'
                cosign={<span id='cosign'/>}
                actions={<span id='actions'/>}
            />,
        );
        expect(html).toContain('<time class="RecognitionCard__time" dateTime="2026-12-10T12:14:00.000Z"');
        expect(html).toContain('<span id="cosign"></span>');
        expect(html).toContain('<span id="actions"></span>');
    });
});

describe('recognition card: the sender may edit and cancel for 15 minutes', () => {
    beforeEach(() => jest.useFakeTimers({now: Date.UTC(2026, 11, 10, 12, 20)}));
    afterEach(() => jest.useRealTimers());

    const until = Date.UTC(2026, 11, 10, 12, 29);

    function card(state: RecognitionCardState, reader = 'jihoon') {
        const onEdit = jest.fn();
        const onCancel = jest.fn(() => Promise.resolve());
        const ui = mountUI(
            <CardView
                state={state}
                currentUserId={reader}
                onEdit={onEdit}
                onCancel={onCancel}
            />,
        );
        return {ui, onEdit, onCancel};
    }

    test('shows Edit and Cancel to the sender before the deadline only', () => {
        const sender = card(cardState({viewer: {cosigned: false, can_cosign: false, editable_until: until}}));
        expect(sender.ui.buttonNamed('수정')).toBeDefined();
        expect(sender.ui.buttonNamed('취소')).toBeDefined();
        sender.ui.unmount();

        const other = card(cardState(), 'sora');
        expect(other.ui.buttonNamed('수정')).toBeUndefined();
        other.ui.unmount();
    });

    test('hides them when the 15 minutes end', () => {
        const {ui} = card(cardState({viewer: {cosigned: false, can_cosign: false, editable_until: until}}));
        act(() => {
            jest.advanceTimersByTime(until - Date.now());
        });
        expect(ui.buttonNamed('수정')).toBeUndefined();
        ui.unmount();
    });

    test('Edit runs the edit command; Cancel asks first', () => {
        const {ui, onEdit, onCancel} = card(cardState({viewer: {cosigned: false, can_cosign: false, editable_until: until}}));
        act(() => ui.buttonNamed('수정')!.click());
        expect(onEdit).toHaveBeenCalledTimes(1);

        act(() => ui.buttonNamed('취소')!.click());
        expect(onCancel).not.toHaveBeenCalled();
        expect(ui.container.textContent).toContain('이 칭찬을 취소할까요?');
        act(() => ui.buttonNamed('그대로 두기')!.click());
        expect(ui.container.textContent).not.toContain('이 칭찬을 취소할까요?');
        expect(document.activeElement).toBe(ui.buttonNamed('취소')); // the focus returns to Cancel
        ui.unmount();
    });
});

describe('recognition card view as a panel item', () => {
    function item(context?: React.ReactNode) {
        return render(
            <CardView
                state={cardState()}
                currentUserId='sora'
                variant='item'
                context={context}
                cosign={<span id='cosign'/>}
            />,
        );
    }

    test('the channel card keeps its markup by default', () => {
        const html = view();
        expect(html).not.toContain('RecognitionCard--item');
        expect(html).not.toContain('RecognitionCard__context');
        expect(html).toContain('RecognitionCard__time');
    });

    test('is marked as an item and leaves the time to the context line', () => {
        const html = item();
        expect(html).toMatch(/^<article class="RecognitionCard RecognitionCard--item" aria-label="지훈님이 민지님, 준호님을 칭찬했어요">/);
        expect(html).not.toContain('RecognitionCard__time');
        expect(html).toContain('<span id="cosign"></span>');
    });

    test('draws the context above the headline', () => {
        const html = item(<span id='context'/>);
        expect(html).toContain('<div class="RecognitionCard__context"><span id="context"></span></div><div class="RecognitionCard__headline">');
        expect(item()).not.toContain('RecognitionCard__context');
    });
});
