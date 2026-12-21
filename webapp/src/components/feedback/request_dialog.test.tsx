import {RecognitionApiError} from 'client/api';
import React from 'react';

import {FeedbackRequestDialog} from './request_dialog';
import {feedbackTab} from './test_fixtures';

import {click, flush, typeInto} from '../awards/test_fixtures';
import {mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('../awards/test_fixtures').mockBootstrap(), {virtual: true});
const mockAutocompleteUsers = jest.fn();
jest.mock('mattermost-redux/client', () => ({
    Client4: {autocompleteUsers: (...args: unknown[]) => mockAutocompleteUsers(...args)},
}));

const refuse = (id: string, status: number, field?: string) => new RecognitionApiError({id, message: `거절: ${id}`, status_code: status, field});
const created = {id: 'q1', topic: '발표', due_on: '2027-01-08', status: 'open', source_post_id: null, created_at: 1, asks: []};

describe('feedback request dialog', () => {
    let ui: ReturnType<typeof mountUI>;
    const onClose = jest.fn();
    const onDone = jest.fn();
    const client = {requestFeedback: jest.fn()};

    beforeEach(() => {
        jest.resetAllMocks();
        window.HTMLElement.prototype.scrollIntoView = jest.fn();
        mockAutocompleteUsers.mockResolvedValue({users: [
            {id: 'me', username: 'me', first_name: '나'},
            {id: 'u2', username: 'sora', first_name: '소라'},
            {id: 'u3', username: 'minji', first_name: '민지'},
            {id: 'u4', username: 'haneul', first_name: '하늘'},
            {id: 'u5', username: 'jiwoo', first_name: '지우'},
            {id: 'u6', username: 'dana', first_name: '다나'},
            {id: 'u7', username: 'yuna', first_name: '유나'},
            {id: 'g1', username: 'guest', first_name: '손님', roles: 'system_guest'},
            {id: 'b1', username: 'bot', first_name: '봇', is_bot: true},
        ]});
    });
    afterEach(() => ui.unmount());

    const mount = (source?: {id: string; preview: string}) => {
        ui = mountUI(
            <FeedbackRequestDialog
                client={client}
                teamID='t1'
                currentUserID='me'
                due={feedbackTab().due}
                source={source}
                onClose={onClose}
                onDone={onDone}
            />,
        );
    };
    const $ = (selector: string) => ui.container.querySelector(selector) as HTMLInputElement;
    const text = () => ui.container.textContent ?? '';
    const options = () => Array.from(ui.container.querySelectorAll('[role="option"]'));
    const pick = async (label: string) => {
        click($('#rr-feedback-request-people'));
        await flush();
        click(options().find((o) => o.textContent?.startsWith(label)));
    };
    const submit = async () => {
        click($('button[type="submit"]'));
        await flush();
    };

    test('asks the chosen colleagues about a topic by a due date', async () => {
        client.requestFeedback.mockResolvedValue(created);
        mount();
        expect(text()).toContain('응답은 나에게만 보이고 실명이에요.');
        const due = $('#rr-feedback-request-due');
        expect(due.type).toBe('date');
        expect(due.value).toBe('2027-01-08');
        expect(due.min).toBe('2027-01-02');
        expect(due.max).toBe('2027-01-31');
        typeInto($('#rr-feedback-request-topic'), '  이번 발표 어땠나요 ');
        await pick('소라');
        await pick('민지');
        typeInto(due, '2027-01-10');
        await submit();
        expect(client.requestFeedback).toHaveBeenCalledWith('t1', {topic: '이번 발표 어땠나요', user_ids: ['u2', 'u3'], due_on: '2027-01-10', source_post_id: null});
        expect(onDone).toHaveBeenCalledWith(created);
    });

    test('offers neither the viewer, guests nor bots, and at most five people', async () => {
        mount();
        click($('#rr-feedback-request-people'));
        await flush();
        expect(options().map((o) => o.textContent)).toEqual(['소라@sora', '민지@minji', '하늘@haneul', '지우@jiwoo', '다나@dana', '유나@yuna']);
        for (const name of ['소라', '민지', '하늘', '지우', '다나']) {
            await pick(name); // eslint-disable-line no-await-in-loop
        }
        expect($('#rr-feedback-request-people').disabled).toBe(true);
        expect(text()).toContain('5명까지 요청할 수 있어요.');
    });

    test('links the message it was opened from, until it is taken off', async () => {
        client.requestFeedback.mockRejectedValueOnce(refuse('rr.feedback.too_many_open', 409));
        client.requestFeedback.mockResolvedValue(created);
        mount({id: 'p1', preview: '배포 장애를 밤새 막았어요'});
        expect(text()).toContain('배포 장애를 밤새 막았어요');
        typeInto($('#rr-feedback-request-topic'), '발표');
        await pick('소라');
        await submit();
        expect(client.requestFeedback).toHaveBeenLastCalledWith('t1', expect.objectContaining({source_post_id: 'p1'}));

        click(ui.buttonNamed('빼기'));
        expect(text()).not.toContain('배포 장애를 밤새 막았어요');
        await submit();
        expect(client.requestFeedback).toHaveBeenLastCalledWith('t1', expect.objectContaining({source_post_id: null}));
    });

    test('asks for a topic and someone to ask before sending', async () => {
        mount();
        await submit();
        expect(ui.container.querySelector('#rr-feedback-request-topic-error')?.textContent).toBe('주제를 적어 주세요.');
        expect(ui.container.querySelector('#rr-feedback-request-topic-error')?.getAttribute('role')).toBe('alert');
        expect(document.activeElement).toBe($('#rr-feedback-request-topic'));
        typeInto($('#rr-feedback-request-topic'), '발표');
        await submit();
        expect(text()).toContain('요청할 동료를 골라 주세요.');
        expect(client.requestFeedback).not.toHaveBeenCalled();
    });

    test('shows what the server refused where it belongs', async () => {
        mount();
        typeInto($('#rr-feedback-request-topic'), '발표');
        await pick('소라');
        client.requestFeedback.mockRejectedValueOnce(refuse('rr.feedback.ask_not_allowed', 400, 'user_ids'));
        await submit();
        expect(text()).toContain('거절: rr.feedback.ask_not_allowed');
        client.requestFeedback.mockRejectedValueOnce(refuse('rr.feedback.due_invalid', 400, 'due_on'));
        await submit();
        expect(ui.container.querySelector('#rr-feedback-request-due-error')?.textContent).toBe('거절: rr.feedback.due_invalid');
        client.requestFeedback.mockRejectedValueOnce(refuse('rr.feedback.too_many_open', 409));
        await submit();
        expect(ui.container.querySelector('.RecognitionAdmin__form > [role="alert"]')?.textContent).toBe('거절: rr.feedback.too_many_open');
        expect(onDone).not.toHaveBeenCalled();
        click(ui.buttonNamed('취소'));
        expect(onClose).toHaveBeenCalled();
    });
});
