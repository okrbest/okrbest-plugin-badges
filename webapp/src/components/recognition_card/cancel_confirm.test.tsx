import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import {CancelConfirm} from './cancel_confirm';
import {deferred, mountUI} from './test_mount';

jest.mock('mattermost-redux/client', () => ({Client4: {getOptions: (o: unknown) => o}}));

describe('cancel confirmation', () => {
    function confirm(cancel: () => Promise<void>, onKeep = jest.fn()) {
        const ui = mountUI(
            <CancelConfirm
                onCancel={cancel}
                onKeep={onKeep}
            />,
        );
        return {ui, onKeep};
    }

    test('asks, with the focus on keeping it', () => {
        const {ui} = confirm(jest.fn());
        expect(ui.container.textContent).toContain('이 칭찬을 취소할까요? 카드와 알림, 배지가 모두 사라져요.');
        expect(document.activeElement).toBe(ui.buttonNamed('그대로 두기'));
        expect(ui.buttonNamed('칭찬 취소')!.className).toContain('RecognitionCard__danger');
        ui.unmount();
    });

    test('Esc and "keep" close it', () => {
        const {ui, onKeep} = confirm(jest.fn());
        act(() => {
            ui.container.querySelector('[role="group"]')!.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}));
        });
        act(() => ui.buttonNamed('그대로 두기')!.click());
        expect(onKeep).toHaveBeenCalledTimes(2);
        ui.unmount();
    });

    test('cancels once, however often it is pressed', async () => {
        const answer = deferred<void>();
        const cancel = jest.fn(() => answer.promise);
        const {ui} = confirm(cancel);
        act(() => ui.buttonNamed('칭찬 취소')!.click());
        act(() => ui.buttonNamed('칭찬 취소')!.click());
        expect(cancel).toHaveBeenCalledTimes(1);
        await act(async () => answer.resolve());
        ui.unmount();
    });

    test('says why it could not cancel', async () => {
        const closed = deferred<void>();
        const first = confirm(() => closed.promise);
        act(() => first.ui.buttonNamed('칭찬 취소')!.click());
        await act(async () => closed.reject(new RecognitionApiError({id: 'rr.recognitions.edit_window_closed', message: '', status_code: 409})));
        expect(first.ui.container.querySelector('[role="alert"]')!.textContent).toBe('15분이 지나 취소할 수 없어요.');
        first.ui.unmount();

        const failed = deferred<void>();
        const second = confirm(() => failed.promise);
        act(() => second.ui.buttonNamed('칭찬 취소')!.click());
        await act(async () => failed.reject(new Error('down')));
        expect(second.ui.container.textContent).toContain('칭찬을 취소하지 못했어요. 잠시 뒤 다시 시도해 주세요.');
        second.ui.unmount();
    });
});
