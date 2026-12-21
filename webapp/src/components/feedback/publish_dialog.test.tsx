import {RecognitionApiError} from 'client/api';
import React from 'react';

import {FeedbackPublishDialog} from './publish_dialog';
import {feedbackItem} from './test_fixtures';

import {click, flush} from '../awards/test_fixtures';
import {mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('../awards/test_fixtures').mockBootstrap(), {virtual: true});

describe('feedback publish dialog', () => {
    let ui: ReturnType<typeof mountUI>;
    const onClose = jest.fn();
    const onDone = jest.fn();
    const client = {askToPublishFeedback: jest.fn()};

    beforeEach(() => {
        jest.resetAllMocks();
    });
    afterEach(() => ui.unmount());

    const mount = () => {
        ui = mountUI(
            <FeedbackPublishDialog
                client={client}
                teamID='t1'
                feedback={feedbackItem()}
                onClose={onClose}
                onDone={onDone}
            />,
        );
    };
    const text = () => ui.container.textContent ?? '';

    test('asks the giver after saying what will be posted', async () => {
        client.askToPublishFeedback.mockResolvedValue(feedbackItem({publish: 'asked'}));
        mount();
        expect(text()).toContain('소라 님에게 동의를 요청해요. 동의하면 좋았던 점이 소라 님의 칭찬으로 칭찬 채널에 올라가요.');
        click(ui.buttonNamed('요청하기'));
        await flush();
        expect(client.askToPublishFeedback).toHaveBeenCalledWith('t1', 'f1');
        expect(onDone).toHaveBeenCalledWith(feedbackItem({publish: 'asked'}));
    });

    test('says why it could not ask, and that the lists are out of date', async () => {
        client.askToPublishFeedback.mockRejectedValue(new RecognitionApiError({id: 'rr.feedback.publish_done', message: '이미 공개를 요청했어요.', status_code: 409}));
        mount();
        click(ui.buttonNamed('요청하기'));
        await flush();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('이미 공개를 요청했어요.');
        expect(ui.buttonNamed('요청하기')).toBeUndefined();
        click(ui.buttonNamed('닫기'));
        expect(onClose).toHaveBeenCalledWith(true);
    });

    test('offers to try again after a failure of its own', async () => {
        client.askToPublishFeedback.mockRejectedValue(new Error('network'));
        mount();
        click(ui.buttonNamed('요청하기'));
        expect(text()).toContain('요청하는 중…');
        await flush();
        expect(text()).toContain('동의를 요청하지 못했어요. 다시 시도해 주세요.');
        expect(ui.buttonNamed('요청하기')).toBeDefined();
        click(ui.buttonNamed('취소'));
        expect(onClose).toHaveBeenCalledWith(false);
    });
});
