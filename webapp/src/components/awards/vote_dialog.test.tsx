import {RecognitionApiError} from 'client/api';
import React from 'react';

import type {AwardCycle} from 'types/recognition';

import {click, flush, person, pressEscape, votingCycle} from './test_fixtures';
import {VoteDialog} from './vote_dialog';

import {deferred, mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('./test_fixtures').mockBootstrap(), {virtual: true});

const refuse = (id: string, status: number, field?: string) => new RecognitionApiError({id, message: `거절: ${id}`, status_code: status, field});

// specs/024-award-voting/contracts/ui.md §4.
describe('vote dialog', () => {
    let ui: ReturnType<typeof mountUI>;
    const onClose = jest.fn();
    const onDone = jest.fn();
    const client = {getAwardCandidates: jest.fn(), vote: jest.fn(), withdrawVote: jest.fn()};

    beforeEach(() => {
        jest.resetAllMocks();
        client.getAwardCandidates.mockResolvedValue({candidates: [person('u2', '김하늘'), person('u3', '박서준'), person('u4', '이도윤')]});
    });
    afterEach(() => ui.unmount());

    const mount = async (cycle = votingCycle()) => {
        ui = mountUI(
            <VoteDialog
                client={client}
                cycle={cycle}
                onClose={onClose}
                onDone={onDone}
            />,
        );
        await flush();
    };
    const $ = (selector: string) => ui.container.querySelector(selector) as HTMLInputElement;
    const text = () => ui.container.textContent ?? '';
    const radio = (id: string) => $(`input[type="radio"][value="${id}"]`);
    const submit = async () => {
        click($('button[type="submit"]'));
        await flush();
    };

    test('lists the candidates as one group of choices and says the vote is secret', async () => {
        await mount();
        expect(client.getAwardCandidates).toHaveBeenCalledWith('c1');
        expect($('#rr-vote-title').textContent).toBe('이달의 동료 투표');
        expect($('fieldset legend').textContent).toBe('1월 13일까지 · 한 명에게 투표해요');
        expect(ui.container.querySelectorAll('input[type="radio"]')).toHaveLength(3);
        expect(text()).toContain('누가 누구에게 투표했는지는 위원과 관리자를 포함해 어느 화면에도 보이지 않아요.');
        expect(ui.buttonNamed('투표 거두기')).toBeUndefined();
        expect($('button[type="submit"]').disabled).toBe(true);
        click(radio('u3'));
        expect($('button[type="submit"]').disabled).toBe(false);
    });

    test('sends the chosen candidate, saying so while it goes', async () => {
        const answer = deferred<AwardCycle>();
        client.vote.mockReturnValue(answer.promise);
        await mount();
        click(radio('u3'));
        await submit();
        expect(client.vote).toHaveBeenCalledWith('c1', 'u3');
        expect($('button[type="submit"]').textContent).toBe('투표하는 중…');
        pressEscape($('[data-modal]'));
        expect(onClose).not.toHaveBeenCalled();
        const done = votingCycle({my_vote: person('u3', '박서준')});
        answer.resolve(done);
        await flush();
        expect(onDone).toHaveBeenCalledWith(done);
    });

    test('a vote can be changed or withdrawn', async () => {
        client.withdrawVote.mockResolvedValue(votingCycle());
        await mount(votingCycle({my_vote: person('u2', '김하늘')}));
        expect(radio('u2').checked).toBe(true);
        expect($('button[type="submit"]').textContent).toBe('투표 바꾸기');
        click(ui.buttonNamed('투표 거두기'));
        await flush();
        expect(client.withdrawVote).toHaveBeenCalledWith('c1');
        expect(onDone).toHaveBeenCalled();
    });

    test('a refused candidate keeps the choice and says why', async () => {
        client.vote.mockRejectedValue(refuse('rr.awards.candidate_invalid', 400, 'nominee_id'));
        await mount();
        click(radio('u4'));
        await submit();
        expect(text()).toContain('거절: rr.awards.candidate_invalid');
        expect(radio('u4').checked).toBe(true);
        expect($('fieldset').getAttribute('aria-describedby')).toContain('rr-vote-error');
        expect($('button[type="submit"]').disabled).toBe(false);
    });

    test('a vote that closed stops sending and closes as out of date', async () => {
        client.vote.mockRejectedValue(refuse('rr.awards.not_voting', 409));
        await mount();
        click(radio('u4'));
        await submit();
        expect($('[role="alert"]').textContent).toBe('거절: rr.awards.not_voting');
        expect($('button[type="submit"]').disabled).toBe(true);
        click(ui.buttonNamed('취소'));
        expect(onClose).toHaveBeenCalledWith(true);
    });

    test('says when there is no one to vote for, or the list did not load', async () => {
        client.getAwardCandidates.mockResolvedValue({candidates: []});
        await mount();
        expect(text()).toContain('투표할 수 있는 후보가 없어요.');
        ui.unmount();
        client.getAwardCandidates.mockRejectedValue(new Error('x'));
        await mount();
        expect(text()).toContain('후보를 불러오지 못했어요.');
    });
});
