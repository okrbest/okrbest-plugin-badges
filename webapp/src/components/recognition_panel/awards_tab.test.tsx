import React, {act} from 'react';

import type {AwardCycle, AwardResult} from 'types/recognition';

import {AwardsTab} from './awards_tab';

import {awardCycle, click, flush, person, votingCycle} from '../awards/test_fixtures';
import {mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('../awards/test_fixtures').mockBootstrap(), {virtual: true});

const client = {
    nominate: jest.fn(),
    withdrawNomination: jest.fn(),
    getAwardNominations: jest.fn(),
    decideAward: jest.fn(),
    searchUsers: jest.fn(),
    getAwardCandidates: jest.fn(),
    vote: jest.fn(),
    withdrawVote: jest.fn(),
};
const reload = jest.fn();
const navigate = jest.fn();

let ui: ReturnType<typeof mountUI>;

const tab = (cycles: AwardCycle[], results: AwardResult[] = []) => (
    <AwardsTab
        client={client}
        teamID='team1'
        currentUserID='me'
        siteURL='http://localhost'
        navigate={navigate}
        awards={{cycles, results}}
        reload={reload}
    />
);
const mount = (cycles: AwardCycle[], results: AwardResult[] = []) => {
    ui = mountUI(tab(cycles, results));
};
const text = () => ui.container.textContent ?? '';
const notice = () => ui.container.querySelector('.AwardsTab [role="status"]');
const dialog = () => ui.container.querySelector('[data-modal]');
const press = async (name: string) => {
    click(ui.buttonNamed(name));
    await flush();
};

beforeEach(() => {
    jest.resetAllMocks();
    client.getAwardNominations.mockResolvedValue({
        cycle: awardCycle({status: 'selecting', is_committee: true}),
        nominees: [{user: person('u2', '민지'), can_win: true, nominations: [{nominator: person('u3', '지훈'), reason: '도와준 사유'}]}],
    });
});
afterEach(() => ui.unmount());

describe('awards tab', () => {
    test('shows an open award with its last day, whom it is open to and the viewer\'s nomination', () => {
        mount([awardCycle({scope_unit: {id: 'dev', name: '개발본부'}, my_nomination: {nominee: person('u2', '민지'), reason: '도와준 사유'}})]);
        expect(text()).toContain('진행 중인 시상');
        expect(text()).toContain('이달의 동료');
        expect(text()).toContain('서로 도운 동료');
        expect(text()).toContain('1월 10일까지 추천할 수 있어요.');
        expect(text()).toContain('추천 대상: 개발본부');
        expect(text()).toContain('민지 님을 추천했어요');
        expect(text()).not.toContain('지난 수상');

        const change = ui.buttonNamed('추천 바꾸기');
        expect(document.getElementById(change?.getAttribute('aria-describedby') ?? '')?.textContent).toBe('이달의 동료');
        expect(ui.buttonNamed('추천 보기')).toBeUndefined();
    });

    test('has no button for someone who may not nominate', () => {
        mount([awardCycle({can_nominate: false})]);
        expect(ui.container.querySelectorAll('button')).toHaveLength(0);
    });

    test('lets the committee read the nominations, then choose the winners', () => {
        mount([
            awardCycle({is_committee: true}),
            awardCycle({id: 'c2', name: '분기 시상', status: 'selecting', can_nominate: false, is_committee: true}),
            awardCycle({id: 'c3', name: '다른 시상', status: 'selecting', can_nominate: false}),
        ]);
        expect(Array.from(ui.container.querySelectorAll('button')).map((b) => b.textContent)).toEqual(['추천하기', '추천 보기', '수상자 정하기']);
        expect(text()).toContain('추천이 끝났어요. 위원이 수상자를 정하고 있어요.');
    });

    test('opens the nomination dialog, gives the focus back and reads the list again when it was out of date', async () => {
        client.withdrawNomination.mockResolvedValue(awardCycle());
        mount([awardCycle({my_nomination: {nominee: person('u2', '민지'), reason: '열 글자가 넘는 추천 사유'}})]);
        ui.buttonNamed('추천 바꾸기')?.focus();
        await press('추천 바꾸기');
        expect(dialog()?.textContent).toContain('이달의 동료 추천하기');
        await press('추천 거두기');
        await press('거두기');
        expect(client.withdrawNomination).toHaveBeenCalledWith('c1');
        expect(dialog()).toBeNull();
        expect(notice()?.textContent).toBe('이달의 동료 추천을 거뒀어요.');
        expect(reload).toHaveBeenCalledTimes(1);
        expect(document.activeElement?.textContent).toBe('추천 바꾸기');
    });

    test('tells that the winners are announced, and keeps the focus when the button goes away', async () => {
        client.decideAward.mockResolvedValue({cycle: awardCycle({status: 'decided'}), unposted: 0});
        mount([awardCycle({status: 'selecting', can_nominate: false, is_committee: true})]);
        ui.buttonNamed('수상자 정하기')?.focus();
        await press('수상자 정하기');
        click(ui.container.querySelector('input[type="checkbox"]'));
        await press('확정하기');
        await press('확정하고 발표하기');
        expect(notice()?.textContent).toBe('이달의 동료 수상자를 발표했어요.');
        expect(reload).toHaveBeenCalledTimes(1);

        ui.show(tab([], [{id: 'c1', name: '이달의 동료', decided_at: 1, winners: []}]));
        expect(document.activeElement).toBe(notice());
    });

    test.each([
        ['cards that are not out yet', {cycle: awardCycle({status: 'decided'}), unposted: 2}, '수상 카드 2장을 아직 올리지 못했어요'],
        ['a cycle that ended without a winner', {cycle: awardCycle({status: 'no_award'}), unposted: 0}, '이달의 동료 회차를 수상 없이 마쳤어요.'],
    ])('tells about %s', async (_, decision, message) => {
        client.decideAward.mockResolvedValue(decision);
        mount([awardCycle({status: 'selecting', can_nominate: false, is_committee: true})]);
        await press('수상자 정하기');
        await press('수상 없이 마치기');
        await press('마치기');
        expect(notice()?.textContent).toContain(message);
    });

    test('lists past awards with links to the cards that are there', () => {
        const year = new Date().getFullYear();
        mount([], [
            {id: 'r1',
                name: '이달의 동료',
                decided_at: new Date(year, 0, 12, 12).getTime(),
                winners: [
                    {user: person('u2', '민지'), permalink: 'http://localhost/dev/pl/card1'},
                    {user: person('u3', '지훈'), permalink: ''},
                ]},
            {id: 'r2', name: '분기 시상', decided_at: new Date(year - 1, 11, 12, 12).getTime(), winners: []},
        ]);
        expect(text()).not.toContain('진행 중인 시상');
        const rows = Array.from(ui.container.querySelectorAll('.AwardsTab__result')).map((r) => r.textContent);
        expect(rows).toHaveLength(2);
        expect(rows[0]).toContain('1월 12일');
        expect(rows[0]).toContain('민지, 지훈');
        expect(rows[1]).toContain(`${year - 1}년 12월 12일`);
        expect(rows[1]).toContain('수상 없음');

        const links = ui.container.querySelectorAll<HTMLAnchorElement>('a');
        expect(links).toHaveLength(1);
        expect(links[0].getAttribute('href')).toBe('http://localhost/dev/pl/card1');
        act(() => {
            links[0].dispatchEvent(new MouseEvent('click', {bubbles: true, cancelable: true}));
        });
        expect(navigate).toHaveBeenCalledWith('/dev/pl/card1');
    });
});

// specs/024-award-voting/contracts/ui.md §6.
describe('awards tab: a vote', () => {
    const mountWith = (cycles: AwardCycle[], pointsEnabled?: boolean) => {
        ui = mountUI(
            <AwardsTab
                client={client}
                teamID='team1'
                currentUserID='me'
                siteURL='http://localhost'
                navigate={navigate}
                awards={{cycles, results: [], points_enabled: pointsEnabled}}
                reload={reload}
            />,
        );
    };

    test('shows a voting cycle with its last day, the viewer\'s vote and a button to change it', () => {
        mountWith([votingCycle({my_vote: person('u2', '민지')})]);
        expect(text()).toContain('투표 중 · 1월 13일까지');
        expect(text()).toContain('민지 님에게 투표했어요');
        expect(text()).not.toContain('위원이 수상자를');
        const change = ui.buttonNamed('투표 바꾸기');
        expect(document.getElementById(change?.getAttribute('aria-describedby') ?? '')?.textContent).toBe('이달의 동료');
    });

    test('offers a vote to who may vote, the nominations to the committee, and no vote count', () => {
        mountWith([
            votingCycle(),
            votingCycle({id: 'c2', name: '분기 시상', can_vote: false, is_committee: true}),
            votingCycle({id: 'c3', name: '다른 시상', can_vote: false}),
        ]);
        expect(Array.from(ui.container.querySelectorAll('button')).map((b) => b.textContent)).toEqual(['투표하기', '추천 보기']);
        expect(text()).not.toMatch(/\d+표|투표 \d+명/);
    });

    test('votes in the dialog, tells it and reads the list again', async () => {
        client.getAwardCandidates.mockResolvedValue({candidates: [person('u2', '민지')]});
        client.vote.mockResolvedValue(votingCycle({my_vote: person('u2', '민지')}));
        mountWith([votingCycle()]);
        ui.buttonNamed('투표하기')?.focus();
        await press('투표하기');
        expect(dialog()?.textContent).toContain('이달의 동료 투표');
        click(dialog()?.querySelector('input[type="radio"]') ?? null);
        click(Array.from(dialog()?.querySelectorAll('button') ?? []).find((b) => b.textContent === '투표하기') ?? null);
        await flush();
        expect(client.vote).toHaveBeenCalledWith('c1', 'u2');
        expect(dialog()).toBeNull();
        expect(notice()?.textContent).toBe('이달의 동료 투표를 저장했어요.');
        expect(reload).toHaveBeenCalledTimes(1);
        expect(document.activeElement?.textContent).toBe('투표하기');
    });

    test('shows the bonus only while points are on', () => {
        mountWith([votingCycle({bonus_points: 50})], true);
        expect(text()).toContain('수상자 보너스 50P');
        ui.unmount();
        mountWith([votingCycle({bonus_points: 50})], false);
        expect(text()).not.toContain('보너스');
        ui.unmount();
        mountWith([votingCycle({bonus_points: 50})]);
        expect(text()).not.toContain('보너스');
    });

    test('tells the committee and admins how many voted once the vote ended', () => {
        mountWith([
            votingCycle({status: 'selecting', can_vote: false, is_committee: true, voters: 12}),
            votingCycle({id: 'c2', name: '분기 시상', status: 'selecting', can_vote: false, voters: null}),
        ]);
        const rows = Array.from(ui.container.querySelectorAll('.AwardsTab__cycle'));
        expect(rows[0].textContent).toContain('투표 12명');
        expect(rows[0].textContent).toContain('추천이 끝났어요. 위원이 수상자를 정하고 있어요.');
        expect(rows[1].textContent).not.toContain('투표');
    });
});
