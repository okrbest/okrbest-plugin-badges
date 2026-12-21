import {RecognitionApiError} from 'client/api';
import React from 'react';

import type {Post} from '@mattermost/types/posts';

import {FeedbackPublishCard} from './publish_card';
import {feedbackItem, fperson} from './test_fixtures';

import {click, flush} from '../awards/test_fixtures';
import {deferred, mountUI} from '../recognition_card/test_mount';

const post = {
    id: 'p1',
    message: '@me 님이 보내 주신 좋았던 점을 공개 칭찬으로 올리고 싶어 해요.',
    props: {rr_feedback_id: 'f1', rr_feedback_team_id: 't9'},
} as unknown as Post;

// The card is in the giver's DM: the viewer gave the feedback.
const mine = (patch = {}) => feedbackItem({giver: fperson('me', '나'), receiver: fperson('u2', '소라'), publish: 'asked', ...patch});

describe('feedback publish card', () => {
    let ui: ReturnType<typeof mountUI>;
    const client = {getOneFeedback: jest.fn(), decideFeedbackPublish: jest.fn()};

    beforeEach(() => {
        jest.resetAllMocks();
    });
    afterEach(() => ui.unmount());

    const mount = async () => {
        ui = mountUI(
            <FeedbackPublishCard
                post={post}
                client={client}
            />,
        );
        await flush();
    };
    const text = () => ui.container.textContent ?? '';

    test('shows what would be posted and posts it on agreement', async () => {
        client.getOneFeedback.mockResolvedValue(mine());
        const sent = deferred();
        client.decideFeedbackPublish.mockReturnValue(sent.promise);
        await mount();
        expect(client.getOneFeedback).toHaveBeenCalledWith('t9', 'f1');
        expect(text()).toContain('소라 님이 공개 칭찬으로 올리고 싶어 해요');
        expect(text()).toContain('흐름이 분명해서 따라가기 쉬웠어요');
        expect(text()).not.toContain('예시가 하나 더 있으면 좋겠어요');
        expect(text()).toContain('동의하면 내 이름으로 칭찬 채널에 올라가요. 더 좋아질 점은 공개되지 않아요.');
        click(ui.buttonNamed('동의하고 올리기'));
        expect(client.decideFeedbackPublish).toHaveBeenCalledWith('t9', 'f1', true);
        expect(text()).toContain('올리는 중…');
        expect(ui.buttonNamed('공개하지 않기')).toBeUndefined();
        sent.resolve(mine({publish: 'published', recognition_post_id: 'rp1'}));
        await flush();
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('올렸어요');
    });

    test('declines', async () => {
        client.getOneFeedback.mockResolvedValue(mine());
        client.decideFeedbackPublish.mockResolvedValue(mine({publish: 'declined'}));
        await mount();
        click(ui.buttonNamed('공개하지 않기'));
        await flush();
        expect(client.decideFeedbackPublish).toHaveBeenCalledWith('t9', 'f1', false);
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('공개하지 않기로 했어요');
        expect(document.activeElement).toBe(ui.container.querySelector('[role="status"]'));
    });

    test('shows a decision already made instead of the buttons', async () => {
        for (const [publish, state] of [['published', '올렸어요'], ['declined', '공개하지 않기로 했어요'], ['withdrawn', '공개를 취소했어요']]) {
            client.getOneFeedback.mockResolvedValue(mine({publish}));
            await mount(); // eslint-disable-line no-await-in-loop
            expect(text()).toContain(state);
            expect(ui.buttonNamed('동의하고 올리기')).toBeUndefined();
            ui.unmount();
        }
        client.getOneFeedback.mockResolvedValue(mine());
        await mount();
    });

    test('reads again when its decision was refused, and says a failure', async () => {
        client.getOneFeedback.mockResolvedValueOnce(mine()).mockResolvedValueOnce(mine({publish: 'published'}));
        client.decideFeedbackPublish.mockRejectedValueOnce(new RecognitionApiError({id: 'rr.feedback.publish_done', message: '이미 결정했어요.', status_code: 409}));
        await mount();
        click(ui.buttonNamed('동의하고 올리기'));
        await flush();
        expect(client.getOneFeedback).toHaveBeenCalledTimes(2);
        expect(text()).toContain('올렸어요');

        ui.unmount();
        client.getOneFeedback.mockResolvedValue(mine());
        client.decideFeedbackPublish.mockRejectedValue(new RecognitionApiError({id: 'rr.feedback.publish_failed', message: '올리지 못했어요.', status_code: 500}));
        await mount();
        click(ui.buttonNamed('동의하고 올리기'));
        await flush();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('올리지 못했어요.');
        expect(ui.buttonNamed('동의하고 올리기')).toBeDefined();
    });

    test('shows the message when the feedback cannot be read', async () => {
        client.getOneFeedback.mockRejectedValue(new Error('gone'));
        await mount();
        expect(text()).toContain('@me 님이 보내 주신 좋았던 점을 공개 칭찬으로 올리고 싶어 해요.');
    });
});
