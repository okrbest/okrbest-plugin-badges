import React from 'react';

import type {Post} from '@mattermost/types/posts';

import {CelebrationCard} from './celebration_card';

import {render} from '../recognition_admin/test_utils';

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

function view(post: Post, locale = 'ko', username = 'minji') {
    return render(
        <CelebrationCard
            post={post}
            username={username}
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
        expect(view(card({}, {reply_count: 1}))).toContain('<span class="CelebrationCard__count">1명이 축하했어요</span>');
        expect(view(card({}, {reply_count: 1}), 'en')).toContain('1 person celebrated');
        expect(view(card({}, {reply_count: 4}), 'en')).toContain('4 people celebrated');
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
