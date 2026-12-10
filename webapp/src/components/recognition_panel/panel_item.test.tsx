import React, {act} from 'react';

import type {RecognitionCardState, RecognitionPanelItem} from 'types/recognition';

import {PanelItem} from './panel_item';

import {render} from '../recognition_admin/test_utils';
import {cardState} from '../recognition_card/test_fixtures';
import {deferred, mountUI} from '../recognition_card/test_mount';

jest.mock('../utils/emoji', () => ({
    __esModule: true,
    default: ({emojiName}: {emojiName: string}) => <span data-emoji={emojiName}/>,
}));

const siteURL = 'http://localhost/dev';
const now = new Date(2026, 11, 10, 9, 0);
const sentAt = new Date(2026, 11, 9, 21, 14).getTime();

function publicItem(edit: Partial<RecognitionPanelItem> = {}): RecognitionPanelItem {
    return {
        ...cardState({created_at: sentAt}),
        channel: {id: 'ch1', name: 'kudos', display_name: '칭찬'},
        post_link: 'http://localhost/dev/team1/pl/post1',
        ...edit,
    };
}

function thankYou(edit: Partial<RecognitionPanelItem> = {}): RecognitionPanelItem {
    return {
        ...cardState({visibility: 'private', channel_id: '', post_id: '', created_at: sentAt, cosign_count: 0}),
        channel: null,
        post_link: 'http://localhost/dev/team1/pl/dm1',
        ...edit,
    };
}

function noClient() {
    return {cosignRecognition: jest.fn(), uncosignRecognition: jest.fn()};
}

function html(item: RecognitionPanelItem, reader = 'sora') {
    return render(
        <PanelItem
            item={item}
            currentUserId={reader}
            client={noClient()}
            siteURL={siteURL}
            navigate={jest.fn()}
            now={now}
        />,
    );
}

describe('recognition panel item', () => {
    test('is a card drawn as a panel row', () => {
        expect(html(publicItem())).toMatch(/^<article class="RecognitionCard RecognitionCard--item"/);
    });

    test('names the channel of a public recognition and when it was sent', () => {
        const out = html(publicItem());
        expect(out).toContain('<div class="RecognitionCard__context"><a class="RecognitionPanel__where" href="http://localhost/dev/team1/pl/post1">~칭찬</a>');
        expect(out).toContain(`<time class="RecognitionPanel__when" dateTime="${new Date(sentAt).toISOString()}">12월 9일 21:14</time>`);
    });

    test('says the channel is unknown when its name could not be read', () => {
        expect(html(publicItem({channel: {id: 'ch1', name: '', display_name: ''}}))).toContain('>~알 수 없는 채널</a>');
    });

    test('adds the year to a recognition from another year', () => {
        const old = new Date(2025, 11, 9, 21, 14).getTime();
        expect(html(publicItem({created_at: old}))).toContain('>2025년 12월 9일 21:14</time>');
    });

    test('marks a thank-you message, as a link only when there is a post', () => {
        expect(html(thankYou(), 'minji')).toContain('<a class="RecognitionPanel__where" href="http://localhost/dev/team1/pl/dm1">감사 메시지</a>');
        expect(html(thankYou({post_link: ''}), 'minji')).toContain('<span class="RecognitionPanel__where">감사 메시지</span>');
    });

    test('a thank-you message has no cosign button', () => {
        expect(html(thankYou(), 'minji')).not.toContain('RecognitionCard__cosignButton');
    });

    test('shows no edit or cancel, even to the sender within 15 minutes', () => {
        const mine = publicItem({viewer: {cosigned: false, can_cosign: false, editable_until: Date.now() + 600_000}});
        const out = html(mine, 'jihoon');
        expect(out).not.toContain('수정');
        expect(out).not.toContain('취소');
    });

    test('opens the post inside the app on a plain click', () => {
        const navigate = jest.fn();
        const ui = mountUI(
            <PanelItem
                item={publicItem()}
                currentUserId='sora'
                client={noClient()}
                siteURL={siteURL}
                navigate={navigate}
                now={now}
            />,
        );
        const link = ui.container.querySelector<HTMLAnchorElement>('.RecognitionPanel__where');
        let click = new MouseEvent('click', {bubbles: true, cancelable: true});
        act(() => {
            link?.dispatchEvent(click);
        });
        expect(navigate).toHaveBeenCalledWith('/team1/pl/post1');
        expect(click.defaultPrevented).toBe(true);

        // A modified click is the browser's: a new tab or window.
        navigate.mockClear();
        click = new MouseEvent('click', {bubbles: true, cancelable: true, ctrlKey: true});
        act(() => {
            link?.dispatchEvent(click);
        });
        expect(navigate).not.toHaveBeenCalled();
        expect(click.defaultPrevented).toBe(false);
        ui.unmount();
    });

    test('cosigns from the panel and shows a failure under the item', async () => {
        const answer = deferred<RecognitionCardState>();
        const client = {cosignRecognition: jest.fn(() => answer.promise), uncosignRecognition: jest.fn()};
        const ui = mountUI(
            <PanelItem
                item={publicItem()}
                currentUserId='sora'
                client={client}
                siteURL={siteURL}
                navigate={jest.fn()}
                now={now}
            />,
        );
        act(() => ui.buttonNamed('함께 칭찬 3')?.click());
        expect(client.cosignRecognition).toHaveBeenCalledWith('rec1');
        expect(ui.buttonNamed('함께 칭찬 4')).toBeDefined();

        await act(async () => {
            answer.reject(new Error('down'));
            await answer.promise.catch(() => undefined);
        });
        expect(ui.buttonNamed('함께 칭찬 3')).toBeDefined();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('함께 칭찬을 반영하지 못했어요. 잠시 뒤 다시 눌러 주세요.');
        ui.unmount();
    });
});
