import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import type {AwardProgram, AwardProgramList} from 'types/recognition';

import AwardsTab from './awards_tab';

import {deferred, mountUI} from '../recognition_card/test_mount';

const mockAutocompleteUsers = jest.fn();
jest.mock('mattermost-redux/client', () => ({
    Client4: {autocompleteUsers: (...args: unknown[]) => mockAutocompleteUsers(...args)},
}));
jest.mock('../utils/badge_image', () => ({
    __esModule: true,
    default: ({badge}: {badge: {image: string}}) => <i data-badge={badge.image}/>,
}));

// The dialog renders in place: Escape asks it to close.
jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const Modal = ({show, onHide, children}: {show: boolean; onHide: () => void; children?: React.ReactNode}) => (show ? (
        <div
            data-modal='true'
            onKeyDown={(e) => e.key === 'Escape' && onHide()}
        >{children}</div>
    ) : null);
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

const person = (id: string, name: string, active = true) => ({id, username: id, display_name: name, active});
const BADGE = {id: 'b1', name: '이달의 배지', image: 'trophy', image_type: 'emoji'};

const program = (patch: Partial<AwardProgram> = {}): AwardProgram => ({
    id: 'p1',
    name: '이달의 동료',
    description: '서로 돕는 동료',
    cadence: 'monthly',
    active: true,
    next: {start_on: '2027-01-01', end_on: '2027-01-10'},
    scope_unit: null,
    badge: BADGE,
    committee: [person('u1', '준호'), person('u2', '민지')],
    cycles: [],
    ...patch,
});

const listOf = (patch: Partial<AwardProgramList> = {}): AwardProgramList => ({
    today: '2026-12-20',
    channel_ready: true,
    programs: [program()],
    units: [{id: 'd1', name: '개발본부'}, {id: 'd2', name: '영업본부'}],
    badges: [BADGE, {id: 'b2', name: '도움왕', image: 'star', image_type: 'emoji'}],
    ...patch,
});

const flush = () => act(async () => {
    for (let i = 0; i < 5; i++) {
        await Promise.resolve(); // eslint-disable-line no-await-in-loop
    }
});

function fakeClient(list = listOf(), over: Partial<Record<keyof Client, jest.Mock>> = {}) {
    return {
        getAwardPrograms: jest.fn().mockResolvedValue(list),
        createAwardProgram: jest.fn().mockResolvedValue(program({id: 'p9', name: '분기 시상'})),
        updateAwardProgram: jest.fn().mockResolvedValue(program()),
        endAwardProgram: jest.fn().mockResolvedValue(undefined),
        ...over,
    } as unknown as Client & Record<string, jest.Mock>;
}

describe('awards tab', () => {
    let ui: ReturnType<typeof mountUI>;
    beforeEach(() => {
        window.requestAnimationFrame = (cb: FrameRequestCallback) => {
            cb(0);
            return 0;
        };
        window.HTMLElement.prototype.scrollIntoView = jest.fn();
        mockAutocompleteUsers.mockReset().mockResolvedValue({users: [{id: 'u3', username: 'suji', first_name: '수지'}]});
    });
    afterEach(() => ui?.unmount());

    const mount = async (client: Client) => {
        ui = mountUI(
            <AwardsTab
                client={client}
                teamID='t1'
            />,
        );
        await flush();
    };
    const $ = (selector: string) => ui.container.querySelector(selector) as HTMLInputElement;
    const text = () => (ui.container.textContent ?? '').replace(/\s+/g, ' ');
    const click = (el: Element | null | undefined) => act(() => {
        (el as HTMLElement).click();
    });
    const type = (id: string, value: string) => act(() => {
        const input = $(`#${id}`);
        const proto = input.tagName === 'TEXTAREA' ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
        Object.getOwnPropertyDescriptor(proto, 'value')?.set?.call(input, value);
        input.dispatchEvent(new Event('input', {bubbles: true}));
    });
    const pick = async (id: string, label: string) => {
        click($(`#${id}`));
        await flush();
        click(Array.from(ui.container.querySelectorAll(`#${id}-listbox li`)).find((o) => (o.textContent ?? '').startsWith(label)));
        await flush();
    };
    const submit = async () => {
        await act(async () => $('button[type="submit"]').click());
        await flush();
    };

    test('a row says how often, for whom, how many choose, the next dates and the open cycle', async () => {
        await mount(fakeClient(listOf({programs: [program({
            scope_unit: {id: 'd1', name: '개발본부'},
            cycles: [
                {id: 'c2', starts_on: '2026-12-01', ends_on: '2026-12-10', status: 'selecting', nominations: 4},
                {id: 'c1', starts_on: '2026-11-01', ends_on: '2026-11-10', status: 'decided', nominations: 3},
            ],
        })]})));
        expect(text()).toContain('이달의 동료');
        expect(text()).toContain('매월');
        expect(text()).toContain('개발본부');
        expect(text()).toContain('위원 2명');
        expect(text()).toContain('다음 추천: 1월 1일–1월 10일');
        expect(text()).toContain('12월 1일–12월 10일, 추천 4건, 수상자 정하는 중');
        expect(text()).toContain('11월 1일–11월 10일, 추천 3건, 수상자 발표');
        expect($('[data-badge="trophy"]')).not.toBeNull();
    });

    test('a whole team program without a next cycle says so, and a missing unit has a name', async () => {
        await mount(fakeClient(listOf({programs: [program({cadence: 'once', next: null}), program({id: 'p2', scope_unit: {id: 'gone', name: ''}})]})));
        expect(text()).toContain('한 번');
        expect(text()).toContain('팀 전체');
        expect(text()).toContain('예정된 회차가 없어요');
        expect(text()).toContain('없어진 부서');
    });

    test('warns when no channel can be used or no one active is on the committee', async () => {
        await mount(fakeClient(listOf({channel_ready: false, programs: [program({committee: [person('u1', '준호', false)]})]})));
        expect(text()).toContain('칭찬 채널이 없거나 쓸 수 없어요');
        expect(text()).toContain('활성 위원이 없어요. 위원을 정해 주세요.');
    });

    test('ended programs are apart and cannot be changed', async () => {
        await mount(fakeClient(listOf({programs: [program({active: false, next: null})]})));
        expect(text()).toContain('끝난 시상 (1)');
        expect(ui.container.querySelector('[aria-label="이달의 동료 고치기"]')).toBeNull();
        expect(text()).not.toContain('예정된 회차가 없어요');
    });

    // An ended program with an open cycle needs someone to decide it (review T018).
    test('an ended program with an open cycle can change only its committee', async () => {
        const open = {id: 'c1', starts_on: '2026-12-15', ends_on: '2026-12-25', status: 'selecting' as const, nominations: 2};
        const client = fakeClient(listOf({programs: [program({active: false, next: null, cycles: [open], committee: [person('u1', '준호', false)]})]}));
        await mount(client);
        expect(ui.container.querySelector('[aria-label="이달의 동료 고치기"]')).toBeNull();
        const change = ui.container.querySelector('[aria-label="이달의 동료 위원 바꾸기"]');
        expect(change?.textContent).toBe('위원 바꾸기');
        click(change);
        expect(ui.container.querySelector('#rr-award-modal-title')?.textContent).toBe('위원 바꾸기');
        expect(text()).toContain('끝낸 시상이에요. 진행 중인 회차의 수상자를 정할 위원만 바꿀 수 있어요.');
        expect($('#rr-award-name')).toBeNull();
        expect($('#rr-award-start_on')).toBeNull();
        expect($('#rr-award-badge_id')).toBeNull();
        expect($('#rr-award-committee_ids')).not.toBeNull();
        await submit();
        expect(client.updateAwardProgram).toHaveBeenCalledWith('t1', 'p1', {
            name: '이달의 동료', description: '서로 돕는 동료', cadence: 'monthly', start_on: null, end_on: null, scope_unit_id: null, badge_id: 'b1', committee_ids: ['u1'],
        });
    });

    test('an empty list invites the first program', async () => {
        await mount(fakeClient(listOf({programs: []})));
        expect(text()).toContain('아직 시상이 없어요.');
    });

    test('a failed load can be tried again', async () => {
        const client = fakeClient();
        (client.getAwardPrograms as jest.Mock).mockRejectedValueOnce(new Error('x'));
        await mount(client);
        click(ui.buttonNamed('다시 시도'));
        await flush();
        expect(text()).toContain('이달의 동료');
    });

    test('a new program is sent with the chosen values', async () => {
        const client = fakeClient();
        await mount(client);
        click(ui.buttonNamed('시상 만들기'));
        expect($('button[type="submit"]').disabled).toBe(true);
        type('rr-award-name', ' 분기 시상 ');
        type('rr-award-description', '한 분기를 빛낸 동료');
        click($('input[type="radio"][value="quarterly"]'));
        type('rr-award-start_on', '2027-01-01');
        type('rr-award-end_on', '2027-01-15');
        await pick('rr-award-scope_unit_id', '영업본부');
        await pick('rr-award-badge_id', '도움왕');
        await pick('rr-award-committee_ids', '수지');
        await submit();
        expect(client.createAwardProgram).toHaveBeenCalledWith('t1', {
            name: '분기 시상',
            description: '한 분기를 빛낸 동료',
            cadence: 'quarterly',
            start_on: '2027-01-01',
            end_on: '2027-01-15',
            scope_unit_id: 'd2',
            badge_id: 'b2',
            committee_ids: ['u3'],
        });
        expect($('[data-modal]')).toBeNull();
        expect(client.getAwardPrograms).toHaveBeenCalledTimes(2);
        expect($('[role="status"]').textContent).toContain('분기 시상');
    });

    test('an end before the start is refused in the form', async () => {
        await mount(fakeClient());
        click(ui.container.querySelector('[aria-label="이달의 동료 고치기"]'));
        type('rr-award-end_on', '2026-12-31');
        expect(text()).toContain('마감일은 시작일과 같거나 뒤여야 해요.');
        expect($('button[type="submit"]').disabled).toBe(true);
    });

    test('editing shows the saved values and says when they apply', async () => {
        const client = fakeClient(listOf({programs: [program({cycles: [{id: 'c1', starts_on: '2026-12-15', ends_on: '2026-12-25', status: 'nominating', nominations: 0}]})]}));
        await mount(client);
        click(ui.container.querySelector('[aria-label="이달의 동료 고치기"]'));
        expect($('#rr-award-name').value).toBe('이달의 동료');
        expect($('#rr-award-start_on').value).toBe('2027-01-01');
        expect($('#rr-award-scope_unit_id').value).toBe('팀 전체');
        expect($('#rr-award-badge_id').value).toBe('이달의 배지');
        expect(text()).toContain('위원 말고는 다음 회차부터 적용돼요.');
        await submit();
        expect(client.updateAwardProgram).toHaveBeenCalledWith('t1', 'p1', expect.objectContaining({start_on: '2027-01-01', end_on: '2027-01-10', scope_unit_id: null, committee_ids: ['u1', 'u2']}));
    });

    test('a program with no next cycle can be saved without dates', async () => {
        const client = fakeClient(listOf({programs: [program({cadence: 'once', next: null})]}));
        await mount(client);
        click(ui.container.querySelector('[aria-label="이달의 동료 고치기"]'));
        expect(text()).toContain('비워 두면 새 회차를 열지 않아요.');
        await submit();
        expect(client.updateAwardProgram).toHaveBeenCalledWith('t1', 'p1', expect.objectContaining({start_on: null, end_on: null}));
    });

    test('a refused value goes under its field, which gets the focus', async () => {
        const refused = new RecognitionApiError({id: 'rr.awards.start_past', message: '시작일은 오늘이나 그 뒤로 정해 주세요.', status_code: 400, field: 'start_on'});
        await mount(fakeClient(listOf(), {updateAwardProgram: jest.fn().mockRejectedValue(refused)}));
        click(ui.container.querySelector('[aria-label="이달의 동료 고치기"]'));
        await submit();
        expect(text()).toContain('시작일은 오늘이나 그 뒤로 정해 주세요.');
        expect($('#rr-award-start_on').getAttribute('aria-invalid')).toBe('true');
        expect(document.activeElement?.id).toBe('rr-award-start_on');
        expect($('#rr-award-name').value).toBe('이달의 동료');
    });

    test('without units there is no scope choice, and without badges nothing can be saved', async () => {
        await mount(fakeClient(listOf({programs: [], units: [], badges: []})));
        click(ui.buttonNamed('시상 만들기'));
        expect($('#rr-award-scope_unit_id')).toBeNull();
        expect(text()).toContain('줄 수 있는 배지가 없어요. 배지를 먼저 만들어 주세요.');
        expect($('button[type="submit"]').disabled).toBe(true);
    });

    // specs/024-award-voting/contracts/ui.md §1.
    test('a row says how winners are found, the bonus and where the vote is', async () => {
        const voting = program({
            selection: 'vote',
            vote_days: 3,
            bonus_points: 50,
            cycles: [
                {id: 'c3', starts_on: '2026-12-01', ends_on: '2026-12-10', status: 'voting', nominations: 4, vote_ends_on: '2026-12-13', voters: null},
                {id: 'c2', starts_on: '2026-11-01', ends_on: '2026-11-10', status: 'selecting', nominations: 3, vote_ends_on: '2026-11-13', voters: 12},
            ],
        });
        const committee = program({id: 'p2', name: '위원 시상', selection: 'committee', vote_days: null, bonus_points: 0});
        await mount(fakeClient(listOf({points_enabled: true, programs: [voting, committee]})));
        expect(text()).toContain('매월팀 전체투표(3일)위원 2명보너스 50P');
        expect(text()).toContain('진행 중: 12월 1일–12월 10일, 추천 4건, 투표 중(12월 13일까지)');
        expect(text()).toContain('진행 중: 11월 1일–11월 10일, 추천 3건, 투표 12명, 수상자 정하는 중');
        const committeeRow = ui.container.querySelectorAll('.RecognitionAdmin__rewardFacts')[1].textContent;
        expect(committeeRow).not.toContain('투표');
        expect(committeeRow).not.toContain('보너스');
    });

    test('a saved bonus in a team without points says points are off', async () => {
        await mount(fakeClient(listOf({points_enabled: false, programs: [program({selection: 'committee', vote_days: null, bonus_points: 50})]})));
        expect(text()).toContain('보너스 50P(포인트 꺼짐)');
    });

    // specs/024-award-voting/contracts/ui.md §2.
    test('a new program can vote and pay a bonus', async () => {
        const client = fakeClient(listOf({points_enabled: true}));
        await mount(client);
        click(ui.buttonNamed('시상 만들기'));
        expect($('#rr-award-vote_days')).toBeNull();
        type('rr-award-name', '분기 시상');
        type('rr-award-start_on', '2027-01-01');
        type('rr-award-end_on', '2027-01-15');
        await pick('rr-award-badge_id', '도움왕');
        await pick('rr-award-committee_ids', '수지');
        click($('input[type="radio"][value="vote"]'));
        expect($('#rr-award-vote_days').value).toBe('3');
        expect(text()).toContain('추천이 끝난 다음 날부터 투표해요. 위원은 득표수를 보고 정해요.');
        type('rr-award-vote_days', '15');
        expect(text()).toContain('투표 기간은 1~14일로 정해 주세요.');
        expect($('#rr-award-vote_days').getAttribute('aria-invalid')).toBe('true');
        expect($('button[type="submit"]').disabled).toBe(true);
        type('rr-award-vote_days', '5');
        type('rr-award-bonus_points', '10001');
        expect(text()).toContain('보너스 포인트는 0~10,000P로 정해 주세요.');
        expect($('button[type="submit"]').disabled).toBe(true);
        type('rr-award-bonus_points', '50');
        expect(text()).toContain('수상자마다 회사 예산으로 줘요. 월 지급 한도와 별개예요. 0이면 주지 않아요.');
        await submit();
        expect(client.createAwardProgram).toHaveBeenCalledWith('t1', expect.objectContaining({selection: 'vote', vote_days: 5, bonus_points: 50}));
    });

    test('a team without points has no bonus field', async () => {
        await mount(fakeClient(listOf({points_enabled: false})));
        click(ui.buttonNamed('시상 만들기'));
        expect($('#rr-award-bonus_points')).toBeNull();
    });

    test('editing sends only the vote and bonus values that changed', async () => {
        const client = fakeClient(listOf({points_enabled: true, programs: [program({selection: 'vote', vote_days: 4, bonus_points: 50})]}));
        await mount(client);
        click(ui.container.querySelector('[aria-label="이달의 동료 고치기"]'));
        expect(($('input[type="radio"][value="vote"]')).checked).toBe(true);
        expect($('#rr-award-vote_days').value).toBe('4');
        expect($('#rr-award-bonus_points').value).toBe('50');
        type('rr-award-bonus_points', '100');
        await submit();
        const input = (client.updateAwardProgram as jest.Mock).mock.calls[0][2];
        expect(input.bonus_points).toBe(100);
        expect('selection' in input).toBe(false);
        expect('vote_days' in input).toBe(false);
    });

    test('switching to committee selection sends it without the days', async () => {
        const client = fakeClient(listOf({points_enabled: true, programs: [program({selection: 'vote', vote_days: 4, bonus_points: 0})]}));
        await mount(client);
        click(ui.container.querySelector('[aria-label="이달의 동료 고치기"]'));
        click($('input[type="radio"][value="committee"]'));
        expect($('#rr-award-vote_days')).toBeNull();
        await submit();
        const input = (client.updateAwardProgram as jest.Mock).mock.calls[0][2];
        expect(input.selection).toBe('committee');
        expect('vote_days' in input).toBe(false);
        expect('bonus_points' in input).toBe(false);
    });

    test('a refused vote period or bonus goes under its field, which gets the focus', async () => {
        const refused = new RecognitionApiError({id: 'rr.awards.period_invalid', message: '투표가 다음 회차 시작일과 겹쳐요.', status_code: 400, field: 'vote_days'});
        const client = fakeClient(listOf({points_enabled: true, programs: [program({selection: 'vote', vote_days: 4, bonus_points: 0})]}), {updateAwardProgram: jest.fn().mockRejectedValue(refused)});
        await mount(client);
        click(ui.container.querySelector('[aria-label="이달의 동료 고치기"]'));
        await submit();
        expect(text()).toContain('투표가 다음 회차 시작일과 겹쳐요.');
        expect(document.activeElement?.id).toBe('rr-award-vote_days');
    });

    test('an open vote counts as an open cycle', async () => {
        await mount(fakeClient(listOf({programs: [program({cycles: [{id: 'c1', starts_on: '2026-12-01', ends_on: '2026-12-10', status: 'voting', nominations: 1}]})]})));
        click(ui.container.querySelector('[aria-label="이달의 동료 고치기"]'));
        expect(text()).toContain('위원 말고는 다음 회차부터 적용돼요.');
    });

    test('ending asks first and stays open while it is sent', async () => {
        const answer = deferred<void>();
        const client = fakeClient(listOf(), {endAwardProgram: jest.fn().mockReturnValue(answer.promise)});
        await mount(client);
        click(ui.container.querySelector('[aria-label="이달의 동료 끝내기"]'));
        expect(text()).toContain('새 회차를 더 열지 않아요. 진행 중인 회차는 발표까지 이어져요.');
        expect(client.endAwardProgram).not.toHaveBeenCalled();
        click($('[data-modal] .btn-danger'));
        act(() => {
            $('[data-modal]').dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}));
        });
        expect($('[data-modal]')).not.toBeNull();
        await act(async () => answer.resolve());
        await flush();
        expect(client.endAwardProgram).toHaveBeenCalledWith('t1', 'p1');
        expect($('[data-modal]')).toBeNull();
        expect(client.getAwardPrograms).toHaveBeenCalledTimes(2);
    });

    test('a failed end says so and can be tried again', async () => {
        await mount(fakeClient(listOf(), {endAwardProgram: jest.fn().mockRejectedValue(new Error('x'))}));
        click(ui.container.querySelector('[aria-label="이달의 동료 끝내기"]'));
        click($('[data-modal] .btn-danger'));
        await flush();
        expect($('[data-modal] [role="alert"]').textContent).toContain('끝내지 못했어요');
        expect($('[data-modal] .btn-danger').disabled).toBe(false);
    });
});
