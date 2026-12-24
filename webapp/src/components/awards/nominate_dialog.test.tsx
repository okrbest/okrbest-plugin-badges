import {RecognitionApiError} from 'client/api';
import React from 'react';

import type {AwardCycle} from 'types/recognition';

import {NominateDialog} from './nominate_dialog';
import {awardCycle, click, flush, person, pressEscape, typeInto} from './test_fixtures';

import {deferred, mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => jest.requireActual('./test_fixtures').mockBootstrap(), {virtual: true});
const mockAutocompleteUsers = jest.fn();
jest.mock('mattermost-redux/client', () => ({
    Client4: {autocompleteUsers: (...args: unknown[]) => mockAutocompleteUsers(...args)},
}));

const REASON = '장애 대응을 끝까지 도와줬어요';
const refuse = (id: string, status: number, field?: string) => new RecognitionApiError({id, message: `거절: ${id}`, status_code: status, field});

describe('nominate dialog', () => {
    let ui: ReturnType<typeof mountUI>;
    const onClose = jest.fn();
    const onDone = jest.fn();
    const client = {nominate: jest.fn(), withdrawNomination: jest.fn()};

    beforeEach(() => {
        jest.resetAllMocks();
        window.HTMLElement.prototype.scrollIntoView = jest.fn();
        mockAutocompleteUsers.mockResolvedValue({users: [
            {id: 'me', username: 'me', first_name: '나'},
            {id: 'u2', username: 'minji', first_name: '민지'},
            {id: 'g1', username: 'guest', first_name: '손님', roles: 'system_guest'},
        ]});
    });
    afterEach(() => ui.unmount());

    const mount = (cycle: AwardCycle = awardCycle()) => {
        ui = mountUI(
            <NominateDialog
                client={client}
                teamID='t1'
                currentUserID='me'
                cycle={cycle}
                onClose={onClose}
                onDone={onDone}
            />,
        );
    };
    const $ = (selector: string) => ui.container.querySelector(selector) as HTMLInputElement;
    const text = () => ui.container.textContent ?? '';
    const pick = async (label: string) => {
        click($('#rr-nominate-person'));
        await flush();
        click(Array.from(ui.container.querySelectorAll('[role="option"]')).find((o) => o.textContent?.startsWith(label)));
    };
    const submit = async () => {
        click($('button[type="submit"]'));
        await flush();
    };
    const mine = awardCycle({my_nomination: {nominee: person('u2', '민지'), reason: REASON}});

    test('sends the chosen person and the reason', async () => {
        client.nominate.mockResolvedValue(mine);
        mount();
        expect(text()).toContain('이 동료가 수상하면 추천 사유가 내 이름과 함께 칭찬 채널에 공개돼요. 수상하지 않으면 추천 사유는 위원만 볼 수 있어요.');
        expect(ui.buttonNamed('추천 거두기')).toBeUndefined();
        await pick('민지');
        typeInto($('#rr-nominate-reason'), `  ${REASON} `);
        await submit();
        expect(client.nominate).toHaveBeenCalledWith('c1', 'u2', REASON);
        expect(onDone).toHaveBeenCalledWith(mine, 'saved');
    });

    test('offers neither the viewer nor guests', async () => {
        mount();
        click($('#rr-nominate-person'));
        await flush();
        expect(Array.from(ui.container.querySelectorAll('[role="option"]')).map((o) => o.textContent)).toEqual(['민지@minji']);
    });

    test('asks for a person, then for a longer reason', async () => {
        mount();
        await submit();
        expect(text()).toContain('추천할 동료를 골라 주세요.');
        expect(document.activeElement?.id).toBe('rr-nominate-person');
        await pick('민지');
        typeInto($('#rr-nominate-reason'), ' 고마워요 ');
        expect(text()).toContain('4/500');
        await submit();
        expect(text()).toContain('추천 사유는 10자 이상 적어 주세요.');
        expect(document.activeElement?.id).toBe('rr-nominate-reason');
        expect(client.nominate).not.toHaveBeenCalled();
    });

    test('an earlier nomination fills the dialog and can be changed', async () => {
        client.nominate.mockResolvedValue(mine);
        mount(mine);
        expect($('#rr-nominate-person').value).toBe('민지 (@u2)');
        expect($('#rr-nominate-reason').value).toBe(REASON);
        expect($('button[type="submit"]').textContent).toBe('추천 바꾸기');
        await submit();
        expect(client.nominate).toHaveBeenCalledWith('c1', 'u2', REASON);
    });

    // The two sets of buttons must not be turned into one another: the focus would stay on a
    // button that is gone (specs/032-accessibility research C6).
    test('asking to withdraw puts the focus on "go back", and going back keeps it in the dialog', () => {
        mount(mine);
        ui.buttonNamed('추천 거두기')!.focus();
        click(ui.buttonNamed('추천 거두기'));
        expect(document.activeElement?.textContent).toBe('돌아가기');

        click(ui.buttonNamed('돌아가기'));
        expect(document.activeElement).not.toBe(document.body);
        expect(document.activeElement?.textContent).toBe('추천 거두기');
    });

    test('withdrawing asks first', async () => {
        const gone = awardCycle();
        client.withdrawNomination.mockResolvedValue(gone);
        mount(mine);
        click(ui.buttonNamed('추천 거두기'));
        expect(text()).toContain('추천을 거둘까요? 쓴 사유도 지워져요.');
        expect(client.withdrawNomination).not.toHaveBeenCalled();
        click(ui.buttonNamed('돌아가기'));
        expect($('#rr-nominate-reason').value).toBe(REASON);
        click(ui.buttonNamed('추천 거두기'));
        click(ui.buttonNamed('거두기'));
        await flush();
        expect(client.withdrawNomination).toHaveBeenCalledWith('c1');
        expect(onDone).toHaveBeenCalledWith(gone, 'withdrawn');
    });

    test('a refused value goes under its field and the text stays', async () => {
        client.nominate.mockRejectedValue(refuse('rr.awards.nominee_invalid', 400, 'nominee_id'));
        mount(mine);
        await submit();
        expect($('#rr-nominate-person').getAttribute('aria-invalid')).toBe('true');
        expect(text()).toContain('거절: rr.awards.nominee_invalid');
        expect($('#rr-nominate-reason').value).toBe(REASON);
        expect(onDone).not.toHaveBeenCalled();
    });

    test('once closed nothing more can be sent, and closing asks for a new read', async () => {
        client.nominate.mockRejectedValue(refuse('rr.awards.closed', 409));
        mount(mine);
        await submit();
        expect($('[role="alert"]').textContent).toContain('거절: rr.awards.closed');
        expect($('button[type="submit"]').disabled).toBe(true);
        expect($('#rr-nominate-reason').value).toBe(REASON);
        pressEscape($('[data-modal]'));
        expect(onClose).toHaveBeenCalledWith(true);
    });

    test('stays open while sending and after a failure', async () => {
        const answer = deferred<AwardCycle>();
        client.nominate.mockReturnValue(answer.promise);
        mount(mine);
        await submit();
        expect($('button[type="submit"]').textContent).toBe('보내는 중…');
        pressEscape($('[data-modal]'));
        expect(onClose).not.toHaveBeenCalled();
        answer.reject(new Error('offline'));
        await flush();
        expect($('[role="alert"]').textContent).toContain('추천을 저장하지 못했어요. 다시 시도해 주세요.');
        expect($('button[type="submit"]').disabled).toBe(false);
        pressEscape($('[data-modal]'));
        expect(onClose).toHaveBeenCalledWith(false);
    });
});
