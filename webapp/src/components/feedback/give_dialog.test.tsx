import {RecognitionApiError} from 'client/api';
import React from 'react';

import {FeedbackGiveDialog} from './give_dialog';

import {click, flush, typeInto} from '../awards/test_fixtures';
import {mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('../awards/test_fixtures').mockBootstrap(), {virtual: true});
const mockAutocompleteUsers = jest.fn();
jest.mock('mattermost-redux/client', () => ({
    Client4: {autocompleteUsers: (...args: unknown[]) => mockAutocompleteUsers(...args)},
}));

const STRENGTHS = '흐름이 분명해서 따라가기 쉬웠어요';
const refuse = (id: string, status: number, field?: string) => new RecognitionApiError({id, message: `거절: ${id}`, status_code: status, field});
const given = {id: 'f1', request_id: null, topic: '', strengths: STRENGTHS, suggestions: '', publish: 'none', recognition_post_id: null, created_at: 1};

describe('feedback give dialog', () => {
    let ui: ReturnType<typeof mountUI>;
    const onClose = jest.fn();
    const onDone = jest.fn();
    const client = {giveFeedback: jest.fn()};

    beforeEach(() => {
        jest.resetAllMocks();
        window.HTMLElement.prototype.scrollIntoView = jest.fn();
        mockAutocompleteUsers.mockResolvedValue({users: [
            {id: 'me', username: 'me', first_name: '나'},
            {id: 'u2', username: 'sora', first_name: '소라'},
            {id: 'g1', username: 'guest', first_name: '손님', roles: 'system_guest'},
        ]});
    });
    afterEach(() => ui.unmount());

    const mount = () => {
        ui = mountUI(
            <FeedbackGiveDialog
                client={client}
                teamID='t1'
                currentUserID='me'
                onClose={onClose}
                onDone={onDone}
            />,
        );
    };
    const $ = (selector: string) => ui.container.querySelector(selector) as HTMLInputElement;
    const text = () => ui.container.textContent ?? '';
    const options = () => Array.from(ui.container.querySelectorAll('[role="option"]'));
    const pick = async (label: string) => {
        click($('#rr-feedback-give-person'));
        await flush();
        click(options().find((o) => o.textContent?.startsWith(label)));
    };
    const submit = async () => {
        click($('button[type="submit"]'));
        await flush();
    };

    test('gives one colleague feedback with an optional topic', async () => {
        client.giveFeedback.mockResolvedValue(given);
        mount();
        expect(text()).toContain('피드백 주기');
        expect(text()).toContain('보낸 뒤에는 고칠 수 없어요.');
        click($('#rr-feedback-give-person'));
        await flush();
        expect(options().map((o) => o.textContent)).toEqual([expect.stringMatching(/^소라/)]);
        click(options()[0]);
        typeInto($('#rr-feedback-give-topic'), '  발표 ');
        typeInto($('#rr-feedback-give-strengths'), `  ${STRENGTHS} `);
        typeInto($('#rr-feedback-give-suggestions'), ' 예시가 더 있으면 좋겠어요 ');
        await submit();
        expect(client.giveFeedback).toHaveBeenCalledWith('t1', {receiver_id: 'u2', topic: '발표', strengths: STRENGTHS, suggestions: '예시가 더 있으면 좋겠어요'});
        expect(onDone).toHaveBeenCalledWith(given);
    });

    test('checks the receiver and what went well before sending', async () => {
        mount();
        typeInto($('#rr-feedback-give-strengths'), STRENGTHS);
        await submit();
        expect(text()).toContain('피드백을 줄 동료를 골라 주세요.');
        expect($('#rr-feedback-give-person').getAttribute('aria-invalid')).toBe('true');
        expect(document.activeElement).toBe($('#rr-feedback-give-person'));

        await pick('소라');
        typeInto($('#rr-feedback-give-strengths'), '좋았어요');
        await submit();
        expect(text()).toContain('좋았던 점을 10자 이상 적어 주세요.');
        expect(client.giveFeedback).not.toHaveBeenCalled();
    });

    test('shows the server refusal under its field and keeps the form', async () => {
        client.giveFeedback.
            mockRejectedValueOnce(refuse('rr.feedback.receiver_invalid', 400, 'receiver_id')).
            mockRejectedValueOnce(refuse('rr.feedback.topic_length', 400, 'topic')).
            mockRejectedValueOnce(refuse('rr.internal', 500));
        mount();
        await pick('소라');
        typeInto($('#rr-feedback-give-strengths'), STRENGTHS);
        await submit();
        expect($('#rr-feedback-give-person-error').textContent).toBe('거절: rr.feedback.receiver_invalid');
        await submit();
        expect($('#rr-feedback-give-topic-error').textContent).toBe('거절: rr.feedback.topic_length');
        expect($('#rr-feedback-give-topic').getAttribute('aria-describedby')).toContain('rr-feedback-give-topic-error');
        await submit();
        expect(text()).toContain('피드백을 보내지 못했어요. 다시 시도해 주세요.');
        expect(($('#rr-feedback-give-strengths') as unknown as HTMLTextAreaElement).value).toBe(STRENGTHS);
        expect(onDone).not.toHaveBeenCalled();
    });

    test('cannot be closed while sending', async () => {
        let finish: (v: unknown) => void = () => undefined;
        client.giveFeedback.mockReturnValue(new Promise((resolve) => {
            finish = resolve;
        }));
        mount();
        await pick('소라');
        typeInto($('#rr-feedback-give-strengths'), STRENGTHS);
        await submit();
        expect(text()).toContain('보내는 중…');
        click(Array.from(ui.container.querySelectorAll('button')).find((b) => b.textContent === '취소'));
        expect(onClose).not.toHaveBeenCalled();
        finish(given);
        await flush();
        expect(onDone).toHaveBeenCalled();
    });
});
