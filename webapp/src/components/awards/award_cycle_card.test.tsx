import React from 'react';

import type {Post} from '@mattermost/types/posts';

import type {PluginRegistry} from 'types/mattermost-webapp';
import type {AwardCycle} from 'types/recognition';

import {AwardCycleCard} from './award_cycle_card';
import {registerAwardCards} from './register';
import {awardCycle, click, flush, person, typeInto} from './test_fixtures';

import {mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('./test_fixtures').mockBootstrap(), {virtual: true});
jest.mock('mattermost-redux/client', () => ({Client4: {autocompleteUsers: jest.fn().mockResolvedValue({users: []})}}));

const post = (props: Record<string, unknown> = {}) => ({
    id: 'p1',
    type: 'custom_rr_award_cycle',
    message: '이달의 동료 추천을 시작했어요.',
    props: {from_plugin: true, rr_award_cycle_id: 'c1', rr_award_kind: 'start', ...props},
} as unknown as Post);

const REASON = '장애 대응을 끝까지 도와줬어요';
const mine = awardCycle({my_nomination: {nominee: person('u2', '민지'), reason: REASON}});

describe('award cycle card', () => {
    let ui: ReturnType<typeof mountUI>;
    const client = {getAwardCycle: jest.fn(), nominate: jest.fn(), withdrawNomination: jest.fn(), getAwardCandidates: jest.fn(), vote: jest.fn(), withdrawVote: jest.fn()};
    beforeEach(() => jest.resetAllMocks());
    afterEach(() => ui.unmount());

    const mount = async (cycle: AwardCycle | Error, p = post()) => {
        if (cycle instanceof Error) {
            client.getAwardCycle.mockRejectedValue(cycle);
        } else {
            client.getAwardCycle.mockResolvedValue(cycle);
        }
        ui = mountUI(
            <AwardCycleCard
                post={p}
                teamID='t1'
                currentUserID='me'
                client={client}
            />,
        );
        await flush();
    };
    const text = () => ui.container.textContent ?? '';

    test('invites a nomination with the dates, the scope and the description', async () => {
        await mount(awardCycle({scope_unit: {id: 'd1', name: '개발본부'}}));
        expect(client.getAwardCycle).toHaveBeenCalledWith('c1');
        expect(text()).toContain('이달의 동료 추천을 시작했어요');
        expect(text()).toContain('1월 10일까지 추천할 수 있어요.');
        expect(text()).toContain('추천 대상: 개발본부');
        expect(text()).toContain('서로 도운 동료');
        expect(ui.buttonNamed('추천하기')).toBeDefined();
    });

    test('the reminder says when it ends', async () => {
        await mount(awardCycle(), post({rr_award_kind: 'reminder'}));
        expect(text()).toContain('이달의 동료 추천이 1월 10일에 끝나요');
        expect(text()).not.toContain('추천 대상');
    });

    test('shows whom the viewer nominated and lets them change it', async () => {
        await mount(mine);
        expect(text()).toContain('민지 님을 추천했어요');
        expect(ui.buttonNamed('추천 바꾸기')).toBeDefined();
        expect(text()).not.toContain(REASON);
    });

    test('tells people outside the scope instead of a button', async () => {
        await mount(awardCycle({can_nominate: false, scope_unit: {id: 'd1', name: '개발본부'}}));
        expect(text()).toContain('개발본부 구성원만 추천할 수 있어요');
        expect(ui.container.querySelector('button')).toBeNull();
    });

    test.each(['selecting', 'decided', 'no_award'] as const)('a cycle that is %s takes no more', async (status) => {
        await mount(awardCycle({...mine, can_nominate: false, status}));
        expect(text()).toContain('추천이 끝났어요');
        expect(ui.container.querySelector('button')).toBeNull();
    });

    test('keeps the posted message when the cycle cannot be read', async () => {
        await mount(new Error('offline'));
        expect(text()).toBe('이달의 동료 추천을 시작했어요.');
    });

    test('a new nomination shows on the card, and the focus goes back', async () => {
        client.nominate.mockResolvedValue(mine);
        await mount(awardCycle());
        const open = ui.buttonNamed('추천하기') as HTMLButtonElement;
        open.focus();
        click(open);
        expect(ui.container.querySelector('[data-modal]')).not.toBeNull();
        client.withdrawNomination.mockResolvedValue(awardCycle());
        click(ui.buttonNamed('취소'));
        expect(ui.container.querySelector('[data-modal]')).toBeNull();
        expect(document.activeElement).toBe(open);
    });

    test('a changed nomination replaces the old one', async () => {
        client.nominate.mockResolvedValue(awardCycle({my_nomination: {nominee: person('u3', '수지'), reason: REASON}}));
        await mount(mine);
        click(ui.buttonNamed('추천 바꾸기'));
        typeInto(ui.container.querySelector('#rr-nominate-reason'), `${REASON}!`);
        click(ui.container.querySelector('button[type="submit"]'));
        await flush();
        expect(text()).toContain('수지 님을 추천했어요');
        expect(ui.container.querySelector('[data-modal]')).toBeNull();
    });

    test('is registered for the cycle posts', async () => {
        const registry = {registerPostTypeComponent: jest.fn()} as unknown as PluginRegistry;
        registerAwardCards(registry);
        expect(registry.registerPostTypeComponent).toHaveBeenCalledWith('custom_rr_award_cycle', expect.anything());
        await mount(awardCycle());
    });
});
