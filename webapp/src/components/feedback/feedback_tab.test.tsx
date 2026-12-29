import React from 'react';

import type {PendingFeedback} from 'types/general';

import {FeedbackTab} from './feedback_tab';
import {feedbackItem, feedbackTab, fperson, requestView} from './test_fixtures';

import {click, flush} from '../awards/test_fixtures';
import {deferred, mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('../awards/test_fixtures').mockBootstrap(), {virtual: true});
jest.mock('mattermost-redux/client', () => ({
    Client4: {autocompleteUsers: jest.fn().mockResolvedValue({users: []})},
}));

describe('feedback tab', () => {
    let ui: ReturnType<typeof mountUI>;
    const onPendingDone = jest.fn();
    const client = {getFeedback: jest.fn(), requestFeedback: jest.fn(), getFeedbackRequest: jest.fn(), answerFeedback: jest.fn(), giveFeedback: jest.fn(), askToPublishFeedback: jest.fn()};

    beforeEach(() => {
        jest.resetAllMocks();
    });
    afterEach(() => ui.unmount());

    const mount = async (pending: PendingFeedback | null = null) => {
        ui = mountUI(
            <FeedbackTab
                client={client}
                teamID='t1'
                currentUserID='me'
                siteURL='http://chat'
                navigate={jest.fn()}
                pending={pending}
                onPendingDone={onPendingDone}
            />,
        );
        await flush();
    };
    const text = () => ui.container.textContent ?? '';
    const headings = () => Array.from(ui.container.querySelectorAll('h3')).map((h) => h.textContent);

    test('shows the four lists, each only when it has something', async () => {
        client.getFeedback.mockResolvedValue(feedbackTab({
            to_answer: [{id: 'q2', requester: fperson('u9', '준호'), topic: '회고 진행', due_on: '2027-01-05', source_post_id: null}],
            my_requests: [{id: 'q1',
                topic: '출시 발표 어땠나요',
                due_on: '2027-01-08',
                status: 'open',
                source_post_id: null,
                created_at: 1,
                asks: [
                    {user: fperson('u2', '소라'), answered: true},
                    {user: fperson('u3', '민지'), answered: false},
                ]}],
            received: [feedbackItem(), feedbackItem({id: 'f2', request_id: null, topic: '', giver: fperson('u3', '민지'), suggestions: ''})],
        }));
        await mount();
        expect(client.getFeedback).toHaveBeenCalledWith('t1');
        expect(headings()).toEqual(['응답할 요청 (1)', '내 요청', '받은 피드백']);
        expect(text()).toContain('준호 · 회고 진행 · 1월 5일까지');
        expect(text()).toContain('응답 1/2');
        const asks = Array.from(ui.container.querySelectorAll('.FeedbackTab__ask')).map((a) => a.textContent);
        expect(asks).toEqual(['소라 응답함', '민지 아직']);

        const items = ui.container.querySelectorAll('.FeedbackTab__item');
        expect(items[2].querySelector('.FeedbackTab__strengths')?.textContent).toContain('흐름이 분명해서 따라가기 쉬웠어요');
        expect(items[2].querySelector('.FeedbackTab__suggestions')?.textContent).toContain('예시가 하나 더 있으면 좋겠어요');
        expect(items[3].textContent).toContain('민지 · 먼저 보냄');
        expect(items[3].querySelector('.FeedbackTab__suggestions')).toBeNull();
    });

    test('names the receiver of what the viewer sent', async () => {
        client.getFeedback.mockResolvedValue(feedbackTab({sent: [feedbackItem({giver: fperson('me', '나'), receiver: fperson('u9', '준호')})]}));
        await mount();
        expect(headings()).toEqual(['보낸 피드백']);
        expect(text()).toContain('준호에게 · 출시 발표 어땠나요');
    });

    test('invites a first request when there is nothing yet', async () => {
        client.getFeedback.mockResolvedValue(feedbackTab());
        await mount();
        expect(headings()).toEqual([]);
        expect(text()).toContain('아직 주고받은 피드백이 없어요. 동료에게 요청해 보세요.');
        expect(ui.buttonNamed('피드백 요청')).toBeDefined();
    });

    test('says it is loading, and offers to try again when it fails', async () => {
        const first = deferred<never>();
        client.getFeedback.mockReturnValueOnce(first.promise);
        await mount();
        expect(text()).toContain('피드백을 불러오는 중…');
        first.reject(new Error('down'));
        await flush();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toContain('피드백을 불러오지 못했어요.');
        client.getFeedback.mockResolvedValue(feedbackTab());
        click(ui.buttonNamed('다시 시도'));
        await flush();
        expect(text()).toContain('아직 주고받은 피드백이 없어요.');
    });

    test('answering a request tells so and reads the lists again', async () => {
        client.getFeedback.mockResolvedValue(feedbackTab({
            to_answer: [{id: 'q2', requester: fperson('u9', '준호'), topic: '회고 진행', due_on: '2027-01-05', source_post_id: null}],
        }));
        client.getFeedbackRequest.mockResolvedValue(requestView({id: 'q2'}));
        client.answerFeedback.mockResolvedValue(feedbackItem());
        await mount();
        click(ui.buttonNamed('응답하기'));
        await flush();
        expect(client.getFeedbackRequest).toHaveBeenCalledWith('t1', 'q2');
        const strengths = ui.container.querySelector('#rr-feedback-answer-strengths') as HTMLTextAreaElement;
        const {typeInto} = jest.requireActual('../awards/test_fixtures');
        typeInto(strengths, '흐름이 분명해서 따라가기 쉬웠어요');
        click(ui.container.querySelector('button[type="submit"]'));
        await flush();
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('피드백을 보냈어요');
        expect(client.getFeedback).toHaveBeenCalledTimes(2);
    });

    test('opens what it was asked to from outside the panel, once', async () => {
        client.getFeedback.mockResolvedValue(feedbackTab());
        client.getFeedbackRequest.mockResolvedValue(requestView());
        await mount({kind: 'answer', requestId: 'q1'});
        expect(client.getFeedbackRequest).toHaveBeenCalledWith('t1', 'q1');
        expect(onPendingDone).toHaveBeenCalledTimes(1);
        ui.unmount();

        await mount({kind: 'answer', requestId: 'q1', teamId: 't9'});
        expect(client.getFeedbackRequest).toHaveBeenLastCalledWith('t9', 'q1');
        ui.unmount();

        await mount({kind: 'request', sourcePostId: 'p1', sourcePreview: '배포 장애를 밤새 막았어요'});
        expect(ui.container.querySelector('#rr-feedback-request-topic')).not.toBeNull();
        expect(text()).toContain('배포 장애를 밤새 막았어요');
        expect(onPendingDone).toHaveBeenCalledTimes(3);
    });

    test('gives feedback first from its button or from outside the panel', async () => {
        client.getFeedback.mockResolvedValue(feedbackTab());
        await mount();
        click(ui.buttonNamed('피드백 주기'));
        await flush();
        expect(ui.container.querySelector('#rr-feedback-give-person')).not.toBeNull();
        expect(text()).toContain('보낸 뒤에는 고칠 수 없어요.');
        click(ui.buttonNamed('취소'));
        await flush();
        expect(ui.container.querySelector('#rr-feedback-give-person')).toBeNull();
        ui.unmount();

        await mount({kind: 'give'});
        expect(ui.container.querySelector('#rr-feedback-give-person')).not.toBeNull();
        expect(onPendingDone).toHaveBeenCalledTimes(1);
    });

    // Opened from a card or a post menu, there may be no place to go back to: the focus then
    // goes into the tab instead of falling to the page (specs/034-a11y-followup FR-001).
    test('closing a dialog that was opened from outside leaves the focus in the tab', async () => {
        client.getFeedback.mockResolvedValue(feedbackTab());
        await mount({kind: 'give'});
        expect(ui.container.querySelector('#rr-feedback-give-person')).not.toBeNull();
        click(ui.buttonNamed('취소'));
        await flush();
        expect(ui.container.querySelector('#rr-feedback-give-person')).toBeNull();
        expect(document.activeElement).not.toBe(document.body);
        expect(ui.container.contains(document.activeElement)).toBe(true);
    });

    test('says where each feedback stands on going public, with the card when it is out', async () => {
        const navigate = jest.fn();
        client.getFeedback.mockResolvedValue(feedbackTab({
            received: [
                feedbackItem({id: 'f1', publish: 'asked'}),
                feedbackItem({id: 'f2', publish: 'declined'}),
                feedbackItem({id: 'f3', publish: 'published', recognition_post_id: 'rp1'}),
                feedbackItem({id: 'f4', publish: 'withdrawn'}),
            ],
            sent: [feedbackItem({id: 'f5', giver: fperson('me', '나'), receiver: fperson('u9', '준호'), publish: 'published', recognition_post_id: 'rp2'})],
        }));
        ui = mountUI(
            <FeedbackTab
                client={client}
                teamID='t1'
                currentUserID='me'
                siteURL='http://chat'
                navigate={navigate}
                pending={null}
                onPendingDone={onPendingDone}
            />,
        );
        await flush();
        expect(text()).toContain('동의를 기다려요');
        expect(text()).toContain('공개하지 않기로 했어요');
        expect(text()).toContain('공개를 취소했어요');
        const links = Array.from(ui.container.querySelectorAll('a')).filter((a) => a.textContent === '공개했어요');
        expect(links.map((a) => a.getAttribute('href'))).toEqual(['http://chat/_redirect/pl/rp1', 'http://chat/_redirect/pl/rp2']);
        click(links[0]);
        expect(navigate).toHaveBeenCalledWith('/_redirect/pl/rp1');
        expect(ui.buttonNamed('공개 칭찬으로')).toBeUndefined();
    });

    test('asks to make received feedback public when there is a recognition channel', async () => {
        client.getFeedback.mockResolvedValue(feedbackTab({received: [feedbackItem()], sent: [feedbackItem({id: 'f5', giver: fperson('me', '나'), receiver: fperson('u9', '준호')})]}));
        client.askToPublishFeedback.mockResolvedValue(feedbackItem({publish: 'asked'}));
        await mount();
        const buttons = Array.from(ui.container.querySelectorAll('button')).filter((b) => b.textContent === '공개 칭찬으로');
        expect(buttons).toHaveLength(1);
        click(buttons[0]);
        await flush();
        click(ui.buttonNamed('요청하기'));
        await flush();
        expect(client.askToPublishFeedback).toHaveBeenCalledWith('t1', 'f1');
        expect(ui.container.querySelector('[role="status"]')?.textContent).toBe('동의를 요청했어요');
        expect(client.getFeedback).toHaveBeenCalledTimes(2);
        ui.unmount();

        client.getFeedback.mockResolvedValue(feedbackTab({can_publish: false, received: [feedbackItem()]}));
        await mount();
        expect(ui.buttonNamed('공개 칭찬으로')).toBeUndefined();
    });
});
