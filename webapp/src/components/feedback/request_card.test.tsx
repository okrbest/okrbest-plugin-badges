import React from 'react';

import type {Post} from '@mattermost/types/posts';

import {FeedbackRequestCard} from './request_card';
import {requestView} from './test_fixtures';

import {click, flush} from '../awards/test_fixtures';
import {mountUI} from '../recognition_card/test_mount';

const post = (props: Record<string, unknown> = {}) => ({
    id: 'p1',
    message: '@junho 님이 피드백을 요청했어요: 출시 발표 어땠나요',
    props: {rr_feedback_request_id: 'q1', rr_feedback_kind: 'request', rr_feedback_team_id: 't9', ...props},
} as unknown as Post);

describe('feedback request card', () => {
    let ui: ReturnType<typeof mountUI>;
    const onAnswer = jest.fn();
    const client = {getFeedbackRequest: jest.fn()};

    beforeEach(() => {
        jest.resetAllMocks();
    });
    afterEach(() => ui.unmount());

    const mount = async (p: Post = post()) => {
        ui = mountUI(
            <FeedbackRequestCard
                post={p}
                client={client}
                onAnswer={onAnswer}
            />,
        );
        await flush();
    };
    const text = () => ui.container.textContent ?? '';

    test('reads the request in its team and opens the answer from its button', async () => {
        client.getFeedbackRequest.mockResolvedValue(requestView());
        await mount();
        expect(client.getFeedbackRequest).toHaveBeenCalledWith('t9', 'q1');
        expect(ui.container.querySelector('article')?.getAttribute('aria-label')).toBe('준호 님이 피드백을 요청했어요');
        expect(text()).toContain('출시 발표 어땠나요 · 1월 8일까지');
        click(ui.buttonNamed('응답하기'));
        expect(onAnswer).toHaveBeenCalledWith('q1', 't9');

        // The region that will say how the request ended is there before it ends.
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('');
    });

    test('says when the request is answered or past its due instead of the button', async () => {
        client.getFeedbackRequest.mockResolvedValue(requestView({answered: true}));
        await mount();
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('응답했어요');
        expect(ui.buttonNamed('응답하기')).toBeUndefined();
        ui.unmount();

        client.getFeedbackRequest.mockResolvedValue(requestView({open: false}));
        await mount();
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('마감이 지났어요');
        expect(ui.buttonNamed('응답하기')).toBeUndefined();
    });

    test('a reminder says today is the due day', async () => {
        client.getFeedbackRequest.mockResolvedValue(requestView());
        await mount(post({rr_feedback_kind: 'reminder'}));
        expect(ui.container.querySelector('article')?.getAttribute('aria-label')).toBe('오늘이 준호 님 피드백 요청의 마감일이에요');
    });

    test('shows the message when the request cannot be read', async () => {
        client.getFeedbackRequest.mockRejectedValue(new Error('gone'));
        await mount();
        expect(ui.container.querySelector('article')).toBeNull();
        expect(text()).toContain('@junho 님이 피드백을 요청했어요: 출시 발표 어땠나요');
    });
});
