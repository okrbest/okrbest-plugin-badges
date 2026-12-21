import {RecognitionApiError} from 'client/api';
import React from 'react';

import type {AwardCycle, AwardNominee} from 'types/recognition';

import {SelectDialog} from './select_dialog';
import {awardCycle, click, flush, person, pressEscape} from './test_fixtures';

import {deferred, mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('./test_fixtures').mockBootstrap(), {virtual: true});

const refuse = (id: string, status: number) => new RecognitionApiError({id, message: `거절: ${id}`, status_code: status});
const selecting = awardCycle({status: 'selecting', is_committee: true, can_nominate: false});
const nominee = (id: string, name: string, patch: Partial<AwardNominee> = {}): AwardNominee => ({
    user: person(id, name),
    can_win: true,
    nominations: [{nominator: person('n1', '지훈'), reason: `${name} 추천 사유\n둘째 줄`}],
    ...patch,
});

describe('select dialog', () => {
    let ui: ReturnType<typeof mountUI>;
    const onClose = jest.fn();
    const onDone = jest.fn();
    const client = {getAwardNominations: jest.fn(), decideAward: jest.fn()};

    beforeEach(() => jest.resetAllMocks());
    afterEach(() => ui.unmount());

    const mount = async (nominees: AwardNominee[], cycle: AwardCycle = selecting) => {
        client.getAwardNominations.mockResolvedValue({cycle, nominees});
        ui = mountUI(
            <SelectDialog
                client={client}
                currentUserID='me'
                cycle={cycle}
                onClose={onClose}
                onDone={onDone}
            />,
        );
        await flush();
    };
    const boxes = () => Array.from(ui.container.querySelectorAll<HTMLInputElement>('input[type="checkbox"]'));
    const text = () => ui.container.textContent ?? '';
    const press = async (name: string) => {
        click(ui.buttonNamed(name));
        await flush();
    };
    const three = [
        nominee('u2', '민지', {nominations: [{nominator: person('n1', '지훈'), reason: '첫째 사유'}, {nominator: person('n2', '소라'), reason: '둘째 사유'}]}),
        nominee('me', '나', {can_win: false}),
        nominee('u4', '준호', {can_win: false}),
    ];

    test('lists who was nominated with every reason and who cannot be chosen', async () => {
        await mount(three);
        expect(client.getAwardNominations).toHaveBeenCalledWith('c1');
        expect(ui.container.querySelector('h2')?.textContent).toBe('이달의 동료 수상자 정하기');
        const rows = Array.from(ui.container.querySelectorAll('.AwardNominee'));
        expect(rows).toHaveLength(3);
        expect(rows[0].textContent).toContain('추천 2건');
        expect(rows[0].textContent).toContain('첫째 사유');
        expect(rows[0].textContent).toContain('소라');
        expect(boxes().map((b) => b.disabled)).toEqual([false, true, true]);
        expect(rows[1].textContent).toContain('나를 수상자로 정할 수 없어요');
        expect(rows[2].textContent).toContain('지금 이 팀에서 활동하지 않아요');
        expect(document.getElementById(boxes()[1].getAttribute('aria-describedby') ?? '')?.textContent).toContain('나를 수상자로');
        expect(ui.buttonNamed('확정하기')?.hasAttribute('disabled')).toBe(true);
    });

    test('only lists while nominations come in', async () => {
        await mount(three, awardCycle({is_committee: true}));
        expect(ui.container.querySelector('h2')?.textContent).toBe('이달의 동료 추천 보기');
        expect(boxes()).toHaveLength(0);
        expect(text()).toContain('첫째 사유');
        expect(text()).not.toContain('나를 수상자로');
        expect(ui.buttonNamed('확정하기')).toBeUndefined();
        expect(ui.buttonNamed('수상 없이 마치기')).toBeUndefined();
    });

    test('says when no one was nominated yet', async () => {
        await mount([], awardCycle({is_committee: true}));
        expect(text()).toContain('아직 추천이 없어요.');
    });

    test('asks before it announces the winners', async () => {
        const done = {cycle: awardCycle({status: 'decided'}), unposted: 0};
        client.decideAward.mockResolvedValue(done);
        await mount([nominee('u2', '민지'), nominee('u3', '소라')]);
        click(boxes()[1]);
        click(boxes()[0]);
        await press('확정하기');
        expect(text()).toContain('민지, 소라 님으로 확정할까요? 칭찬 채널에 바로 발표하고 되돌릴 수 없어요.');
        expect(client.decideAward).not.toHaveBeenCalled();
        expect(boxes().every((b) => b.disabled)).toBe(true);
        expect(document.activeElement?.textContent).toBe('돌아가기');

        await press('돌아가기');
        expect(text()).not.toContain('확정할까요');
        expect(document.activeElement?.textContent).toBe('확정하기');
        expect(boxes().map((b) => b.checked)).toEqual([true, true]);

        await press('확정하기');
        await press('확정하고 발표하기');
        expect(client.decideAward).toHaveBeenCalledWith('c1', ['u2', 'u3']);
        expect(onDone).toHaveBeenCalledWith(done);
    });

    test('takes five at most', async () => {
        await mount(Array.from({length: 7}, (_, i) => nominee(`u${i + 2}`, `동료${i}`)));
        expect(text()).toContain('고른 수상자 0/5');
        boxes().slice(0, 5).forEach(click);
        expect(text()).toContain('고른 수상자 5/5');
        expect(boxes().map((b) => b.disabled)).toEqual([false, false, false, false, false, true, true]);
        click(boxes()[0]);
        expect(boxes()[6].disabled).toBe(false);
    });

    test('ends without a winner after asking', async () => {
        client.decideAward.mockResolvedValue({cycle: awardCycle({status: 'no_award'}), unposted: 0});
        await mount([nominee('u2', '민지')]);
        await press('수상 없이 마치기');
        expect(text()).toContain('수상자 없이 이번 회차를 마칠까요? 되돌릴 수 없어요.');
        await press('마치기');
        expect(client.decideAward).toHaveBeenCalledWith('c1', []);
        expect(onDone).toHaveBeenCalled();
    });

    test('stays open while the decision is on its way and sends it once', async () => {
        const sent = deferred<never>();
        client.decideAward.mockReturnValue(sent.promise);
        await mount([nominee('u2', '민지')]);
        click(boxes()[0]);
        await press('확정하기');
        await press('확정하고 발표하기');
        expect(ui.buttonNamed('확정하는 중…')?.hasAttribute('disabled')).toBe(true);
        pressEscape(ui.container.querySelector('[data-modal]'));
        expect(onClose).not.toHaveBeenCalled();
        expect(client.decideAward).toHaveBeenCalledTimes(1);
        sent.reject(refuse('rr.awards.already_decided', 409));
        await flush();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('거절: rr.awards.already_decided');
        expect(ui.buttonNamed('확정하기')?.hasAttribute('disabled')).toBe(true);
        expect(ui.buttonNamed('수상 없이 마치기')?.hasAttribute('disabled')).toBe(true);
        await press('닫기');
        expect(onClose).toHaveBeenCalledWith(true);
    });

    test('reads the list again when a chosen person can no longer win', async () => {
        client.decideAward.mockRejectedValue(refuse('rr.awards.winners_invalid', 400));
        await mount([nominee('u2', '민지'), nominee('u3', '소라')]);
        boxes().forEach(click);
        client.getAwardNominations.mockResolvedValue({cycle: selecting, nominees: [nominee('u2', '민지', {can_win: false}), nominee('u3', '소라')]});
        await press('확정하기');
        await press('확정하고 발표하기');
        expect(text()).toContain('거절: rr.awards.winners_invalid');
        expect(boxes().map((b) => b.checked)).toEqual([false, true]);
        expect(ui.buttonNamed('확정하기')?.hasAttribute('disabled')).toBe(false);
    });

    test('keeps the choice when the server cannot be reached', async () => {
        client.decideAward.mockRejectedValue(new Error('offline'));
        await mount([nominee('u2', '민지')]);
        click(boxes()[0]);
        await press('확정하기');
        await press('확정하고 발표하기');
        expect(text()).toContain('확정하지 못했어요. 다시 시도해 주세요.');
        expect(boxes()[0].checked).toBe(true);
        await press('닫기');
        expect(onClose).toHaveBeenCalledWith(false);
    });

    test('offers to read again when the list fails', async () => {
        client.getAwardNominations.mockRejectedValueOnce(new Error('offline'));
        ui = mountUI(
            <SelectDialog
                client={client}
                currentUserID='me'
                cycle={selecting}
                onClose={onClose}
                onDone={onDone}
            />,
        );
        await flush();
        expect(text()).toContain('추천을 불러오지 못했어요.');
        expect(ui.buttonNamed('확정하기')).toBeUndefined();
        client.getAwardNominations.mockResolvedValue({cycle: selecting, nominees: [nominee('u2', '민지')]});
        await press('다시 시도');
        expect(boxes()).toHaveLength(1);
    });
});
