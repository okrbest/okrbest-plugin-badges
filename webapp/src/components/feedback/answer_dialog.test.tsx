import {RecognitionApiError} from 'client/api';
import React from 'react';

import {FeedbackAnswerDialog} from './answer_dialog';
import {feedbackItem, requestView} from './test_fixtures';

import {click, flush, typeInto} from '../awards/test_fixtures';
import {mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('../awards/test_fixtures').mockBootstrap(), {virtual: true});

const STRENGTHS = '흐름이 분명해서 따라가기 쉬웠어요';
const refuse = (id: string, status: number, field?: string) => new RecognitionApiError({id, message: `거절: ${id}`, status_code: status, field});

describe('feedback answer dialog', () => {
    let ui: ReturnType<typeof mountUI>;
    const onClose = jest.fn();
    const onDone = jest.fn();
    const client = {getFeedbackRequest: jest.fn(), answerFeedback: jest.fn()};

    beforeEach(() => {
        jest.resetAllMocks();
    });
    afterEach(() => ui.unmount());

    const mount = async () => {
        ui = mountUI(
            <FeedbackAnswerDialog
                client={client}
                teamID='t1'
                requestID='q1'
                siteURL='http://chat'
                onClose={onClose}
                onDone={onDone}
            />,
        );
        await flush();
    };
    const $ = (selector: string) => ui.container.querySelector(selector) as HTMLTextAreaElement;
    const text = () => ui.container.textContent ?? '';
    const submit = async () => {
        click($('button[type="submit"]'));
        await flush();
    };

    test('sends both fields of the answer, trimmed', async () => {
        client.getFeedbackRequest.mockResolvedValue(requestView({source_post_id: 'p1'}));
        client.answerFeedback.mockResolvedValue(feedbackItem());
        await mount();
        expect(client.getFeedbackRequest).toHaveBeenCalledWith('t1', 'q1');
        expect(text()).toContain('준호 님의 피드백 요청');
        expect(text()).toContain('출시 발표 어땠나요');
        expect(text()).toContain('1월 8일까지');
        expect(text()).toContain('보낸 뒤에는 고칠 수 없어요.');
        expect((ui.container.querySelector('a[href="http://chat/_redirect/pl/p1"]') as HTMLAnchorElement).textContent).toBe('원본 메시지');
        typeInto($('#rr-feedback-answer-strengths'), `  ${STRENGTHS} `);
        typeInto($('#rr-feedback-answer-suggestions'), ' 예시가 하나 더 ');
        await submit();
        expect(client.answerFeedback).toHaveBeenCalledWith('t1', 'q1', {strengths: STRENGTHS, suggestions: '예시가 하나 더'});
        expect(onDone).toHaveBeenCalledWith(feedbackItem());
    });

    test('asks for enough of what went well before sending', async () => {
        client.getFeedbackRequest.mockResolvedValue(requestView());
        await mount();
        typeInto($('#rr-feedback-answer-strengths'), '좋았어요');
        await submit();
        expect(client.answerFeedback).not.toHaveBeenCalled();
        const error = ui.container.querySelector('#rr-feedback-answer-strengths-error');
        expect(error?.getAttribute('role')).toBe('alert');
        expect(error?.textContent).toBe('좋았던 점을 10자 이상 적어 주세요.');
        expect($('#rr-feedback-answer-strengths').getAttribute('aria-describedby')).toContain('rr-feedback-answer-strengths-error');
        expect(document.activeElement).toBe($('#rr-feedback-answer-strengths'));
    });

    test('shows a field the server refused under that field', async () => {
        client.getFeedbackRequest.mockResolvedValue(requestView());
        client.answerFeedback.mockRejectedValue(refuse('rr.feedback.suggestions_length', 400, 'suggestions'));
        await mount();
        typeInto($('#rr-feedback-answer-strengths'), STRENGTHS);
        await submit();
        expect(ui.container.querySelector('#rr-feedback-answer-suggestions-error')?.textContent).toBe('거절: rr.feedback.suggestions_length');
        expect(onDone).not.toHaveBeenCalled();
    });

    test('a request closed meanwhile can no longer be answered', async () => {
        client.getFeedbackRequest.mockResolvedValue(requestView());
        client.answerFeedback.mockRejectedValue(refuse('rr.feedback.closed', 409));
        await mount();
        typeInto($('#rr-feedback-answer-strengths'), STRENGTHS);
        await submit();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('거절: rr.feedback.closed');
        expect($('button[type="submit"]').disabled).toBe(true);
        click(ui.buttonNamed('취소'));
        expect(onClose).toHaveBeenCalledWith(true);
    });

    test('says why a closed or answered request has no form', async () => {
        client.getFeedbackRequest.mockResolvedValue(requestView({open: false}));
        await mount();
        expect(text()).toContain('마감이 지났어요.');
        expect($('#rr-feedback-answer-strengths')).toBeNull();
        ui.unmount();

        client.getFeedbackRequest.mockResolvedValue(requestView({answered: true}));
        await mount();
        expect(text()).toContain('이미 응답했어요.');
        expect($('button[type="submit"]')).toBeNull();
    });

    test('says when the request cannot be read', async () => {
        client.getFeedbackRequest.mockRejectedValue(refuse('rr.feedback.not_found', 404));
        await mount();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('거절: rr.feedback.not_found');
        click(ui.buttonNamed('닫기'));
        expect(onClose).toHaveBeenCalledWith(true);
    });
});
