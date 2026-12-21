import React from 'react';

import type {Post} from '@mattermost/types/posts';

import type {AwardCycle} from 'types/recognition';

import {AwardCycleCard} from './award_cycle_card';
import {awardCycle, click, flush, person, votingCycle} from './test_fixtures';

import {mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('./test_fixtures').mockBootstrap(), {virtual: true});
jest.mock('mattermost-redux/client', () => ({Client4: {autocompleteUsers: jest.fn().mockResolvedValue({users: []})}}));

const post = (kind: string) => ({
    id: 'p1',
    type: 'custom_rr_award_cycle',
    message: '이달의 동료 투표를 시작했어요.',
    props: {from_plugin: true, rr_award_cycle_id: 'c1', rr_award_kind: kind},
} as unknown as Post);

// specs/024-award-voting/contracts/ui.md §3, §5.
describe('award vote card', () => {
    let ui: ReturnType<typeof mountUI>;
    const client = {getAwardCycle: jest.fn(), nominate: jest.fn(), withdrawNomination: jest.fn(), getAwardCandidates: jest.fn(), vote: jest.fn(), withdrawVote: jest.fn()};
    beforeEach(() => {
        jest.resetAllMocks();
        client.getAwardCandidates.mockResolvedValue({candidates: [person('u2', '김하늘')]});
    });
    afterEach(() => ui.unmount());

    const mount = async (cycle: AwardCycle, kind = 'vote') => {
        client.getAwardCycle.mockResolvedValue(cycle);
        ui = mountUI(
            <AwardCycleCard
                post={post(kind)}
                teamID='t1'
                currentUserID='me'
                client={client}
            />,
        );
        await flush();
    };
    const text = () => ui.container.textContent ?? '';

    test('invites a vote until its last day', async () => {
        await mount(votingCycle());
        expect(text()).toContain('🗳');
        expect(text()).toContain('이달의 동료 투표를 시작했어요');
        expect(text()).toContain('1월 13일까지');
        click(ui.buttonNamed('투표하기'));
        await flush();
        expect(ui.container.querySelector('[data-modal]')).not.toBeNull();
        expect(client.getAwardCandidates).toHaveBeenCalledWith('c1');
    });

    test('closing the vote dialog gives the focus back to its button', async () => {
        await mount(votingCycle());
        const open = ui.buttonNamed('투표하기') as HTMLButtonElement;
        open.focus();
        click(open);
        await flush();
        click(ui.buttonNamed('취소'));
        await flush();
        expect(ui.container.querySelector('[data-modal]')).toBeNull();
        expect(document.activeElement).toBe(ui.buttonNamed('투표하기'));
    });

    test('shows the viewer\'s vote, who cannot vote, and the end', async () => {
        await mount(votingCycle({my_vote: person('u2', '김하늘')}));
        expect(text()).toContain('김하늘 님에게 투표했어요');
        expect(ui.buttonNamed('투표 바꾸기')).toBeDefined();
        ui.unmount();

        await mount(votingCycle({can_vote: false, scope_unit: {id: 'd1', name: '개발본부'}}));
        expect(text()).toContain('개발본부 구성원만 투표할 수 있어요');
        expect(ui.buttonNamed('투표하기')).toBeUndefined();
        ui.unmount();

        await mount(votingCycle({status: 'selecting', can_vote: false}));
        expect(text()).toContain('투표가 끝났어요');
        expect(ui.buttonNamed('투표하기')).toBeUndefined();
    });

    test('the start of a voting cycle says a vote follows', async () => {
        await mount(awardCycle({selection: 'vote', vote_ends_on: '2027-01-13'}), 'start');
        expect(text()).toContain('추천이 끝나면 투표해요.');
        ui.unmount();
        await mount(awardCycle(), 'start');
        expect(text()).not.toContain('투표');
    });

    test('nominating in a voting cycle says the name becomes a candidate', async () => {
        await mount(awardCycle({selection: 'vote', vote_ends_on: '2027-01-13'}), 'start');
        click(ui.buttonNamed('추천하기'));
        expect(text()).toContain('추천받은 동료의 이름은 투표 후보로 공개돼요. 사유는 이 동료가 수상할 때 내 이름과 함께 공개돼요.');
    });
});
