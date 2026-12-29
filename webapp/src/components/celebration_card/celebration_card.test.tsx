import React, {act} from 'react';

import type {Post} from '@mattermost/types/posts';

import {CelebrationCard} from './celebration_card';

import {render} from '../recognition_admin/test_utils';
import {mountUI} from '../recognition_card/test_mount';

// card builds a celebration post the way the server posts it (specs/016-celebrations/research.md R3).
function card(props: Record<string, unknown> = {}, extra: Partial<Post> = {}): Post {
    return {
        id: 'p1',
        type: 'custom_rr_celebration',
        message: '오늘은 @minji 님의 생일이에요! 모두 함께 축하해 주세요.',
        reply_count: 0,
        props: {
            from_plugin: true,
            rr_celebration_user_id: 'minji_id',
            rr_celebration_kind: 'birthday',
            rr_celebration_date: '2026-12-16',
            ...props,
        },
        ...extra,
    } as unknown as Post;
}

type Viewer = React.ComponentProps<typeof CelebrationCard>['viewer'];

function view(post: Post, locale = 'ko', username = 'minji', viewer?: Viewer) {
    return render(
        <CelebrationCard
            post={post}
            username={username}
            viewer={viewer}
            onCheer={jest.fn()}
        />,
        locale,
    );
}

describe('celebration card', () => {
    test('celebrates a birthday today, naming the person by mention', () => {
        const html = view(card());
        expect(html).toMatch(/^<article class="CelebrationCard" aria-label="오늘은 @minji 님의 생일이에요!">/);
        expect(html).toContain('<span class="CelebrationCard__emoji" aria-hidden="true">🎂</span>');
        expect(html).toContain('<p class="CelebrationCard__sub">모두 함께 축하해 주세요.</p>');
        expect(view(card(), 'en')).toContain('aria-label="Today is @minji&#x27;s birthday!"');
        expect(view(card(), 'en')).toContain('Let&#x27;s celebrate together.');
    });

    test('celebrates a work anniversary with the years', () => {
        const post = card({rr_celebration_kind: 'anniversary', rr_celebration_years: 3});
        const html = view(post);
        expect(html).toContain('aria-label="오늘은 @minji 님의 입사 3주년이에요!"');
        expect(html).toContain('<span class="CelebrationCard__emoji" aria-hidden="true">🎉</span>');
        expect(html).toContain('함께해 줘서 고마워요.');
        expect(view(post, 'en')).toContain('aria-label="Today marks @minji&#x27;s 3rd work anniversary!"');
        expect(view(card({rr_celebration_kind: 'anniversary', rr_celebration_years: 11}), 'en')).toContain('11th work anniversary');
        expect(view(card({rr_celebration_kind: 'anniversary', rr_celebration_years: 21}), 'en')).toContain('21st work anniversary');
    });

    test('names the weekend day when the card was posted early on Friday', () => {
        const saturday = card({rr_celebration_date: '2026-12-19'});
        expect(view(saturday)).toContain('aria-label="이번 토요일은 @minji 님의 생일이에요!"');
        expect(view(saturday, 'en')).toContain('aria-label="This Saturday is @minji&#x27;s birthday!"');
        const sunday = card({rr_celebration_kind: 'anniversary', rr_celebration_years: 5, rr_celebration_date: '2026-12-20'});
        expect(view(sunday)).toContain('aria-label="이번 일요일은 @minji 님의 입사 5주년이에요!"');
        expect(view(sunday, 'en')).toContain('aria-label="This Sunday marks @minji&#x27;s 5th work anniversary!"');
    });

    test('shows how many people celebrated, and nothing when no one has yet', () => {
        expect(view(card())).not.toContain('CelebrationCard__count');
        expect(view(card({rr_cheered_by: []}))).not.toContain('CelebrationCard__count');
        expect(view(card({rr_cheered_by: ['u1']}))).toContain('<span class="CelebrationCard__count">1명이 축하했어요</span>');
        expect(view(card({rr_cheered_by: ['u1']}), 'en')).toContain('1 person celebrated');
        expect(view(card({rr_cheered_by: ['u1', 'u2', 'u3', 'u4']}), 'en')).toContain('4 people celebrated');
    });

    test('counts the people who pressed Celebrate, not the replies', () => {
        expect(view(card({rr_cheered_by: ['u1']}, {reply_count: 5}))).toContain('1명이 축하했어요');
        expect(view(card({}, {reply_count: 3}))).not.toContain('CelebrationCard__count');
        expect(view(card({rr_cheered_by: 'u1'}))).not.toContain('CelebrationCard__count');
    });

    test('falls back to the posted message when the card cannot be drawn', () => {
        const message = '<p class="CelebrationCard__fallback">오늘은 @minji 님의 생일이에요! 모두 함께 축하해 주세요.</p>';
        expect(view(card({rr_celebration_kind: undefined}))).toBe(message);
        expect(view(card({rr_celebration_kind: 'wedding'}))).toBe(message);
        expect(view(card({rr_celebration_date: 'soon'}))).toBe(message);
        expect(view(card({rr_celebration_kind: 'anniversary'}))).toBe(message);
        expect(view(card(), 'ko', '')).toBe(message);
    });
});

describe('celebration card: cheering', () => {
    const colleague = {id: 'me', guest: false};

    test('offers a cheer button to a colleague', () => {
        const html = view(card({rr_cheered_by: ['u1', 'u2']}), 'ko', 'minji', colleague);
        expect(html).toMatch(/<div class="CelebrationCard__footer"><button type="button" class="CelebrationCard__cheer">축하하기<\/button><span class="CelebrationCard__count">2명이 축하했어요<\/span><\/div>/);
        expect(view(card(), 'en', 'minji', colleague)).toContain('>Celebrate</button>');
    });

    test('asks the celebrated person to reply instead', () => {
        const html = view(card(), 'ko', 'minji', {id: 'minji_id', guest: false});
        expect(html).not.toContain('<button');
        expect(html).toContain('<span class="CelebrationCard__own">댓글로 인사해 보세요</span>');
        expect(view(card(), 'en', 'minji', {id: 'minji_id', guest: false})).toContain('Say thanks in a reply');
    });

    test('shows no button to a guest or before the viewer is known', () => {
        expect(view(card(), 'ko', 'minji', {id: 'g', guest: true})).not.toContain('CelebrationCard__footer');
        expect(view(card())).not.toContain('<button');
    });

    test('opens the cheer dialog when pressed', () => {
        const onCheer = jest.fn();
        const ui = mountUI(
            <CelebrationCard
                post={card()}
                username='minji'
                viewer={colleague}
                onCheer={onCheer}
            />,
        );
        act(() => {
            ui.buttonNamed('축하하기')?.click();
        });
        expect(onCheer).toHaveBeenCalledTimes(1);
        ui.unmount();
    });
});

// Sending a note closes the dialog and nothing else changes for someone who does not see the
// thread: the card says that it was sent (specs/034-a11y-followup FR-004).
describe('celebration card: a sent note is said', () => {
    const viewer = {id: 'me', guest: false};
    const show = (justSent: boolean) => (
        <CelebrationCard
            post={card()}
            username='minji'
            viewer={viewer}
            justSent={justSent}
            onCheer={jest.fn()}
        />
    );

    test('the region is there from the start and gets the text once the note is sent', () => {
        const ui = mountUI(show(false));
        const region = () => ui.container.querySelector('[role="status"]') as HTMLElement;
        expect(region().className).toBe('sr-only');
        expect(region().textContent).toBe('');

        ui.show(show(true));
        expect(region().textContent).toBe('축하 메시지를 보냈어요.');
        ui.unmount();
    });
});
