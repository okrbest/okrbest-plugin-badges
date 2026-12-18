import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import type {AdjustmentRequest, AdjustmentResult} from 'types/recognition';

import {AdjustDialog} from './adjust_dialog';

import {deferred, mountUI} from '../recognition_card/test_mount';

// The dialog renders in place: Escape hides it, and it reports when it has opened.
jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const {useEffect} = jest.requireActual('react');
    const Modal = ({show, onHide, onEntered, children}: {show: boolean; onHide: () => void; onEntered?: () => void; children?: React.ReactNode}) => {
        useEffect(() => {
            if (show) {
                onEntered?.();
            }
        }, [show]); // eslint-disable-line react-hooks/exhaustive-deps
        if (!show) {
            return null;
        }
        return (
            <div
                data-modal='true'
                onKeyDown={(e) => e.key === 'Escape' && onHide()}
            >
                {children}
            </div>
        );
    };
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

const RESULT: AdjustmentResult = {
    user_id: 'u1',
    balance: 70,
    redeemable: 50,
    entry: {id: 'l9', kind: 'adjustment', delta: 10, actor_id: 'me', recognition_id: null, permalink: null, private: false, reason: '행사 상품 누락', created_at: 9000},
};

function fakeClient() {
    const calls: Array<{request: AdjustmentRequest; answer: ReturnType<typeof deferred<AdjustmentResult>>}> = [];
    return {
        calls,
        adjustPoints: jest.fn((_teamID: string, request: AdjustmentRequest) => {
            const answer = deferred<AdjustmentResult>();
            calls.push({request, answer});
            return answer.promise;
        }),
    };
}

function mount(client = fakeClient(), onClose = jest.fn(), onDone = jest.fn()) {
    const ui = mountUI(
        <AdjustDialog
            client={client}
            teamID='t1'
            person={{id: 'u1', name: '준호'}}
            balance={60}
            redeemable={40}
            onClose={onClose}
            onDone={onDone}
        />,
    );
    const q = <T extends Element>(sel: string) => document.querySelector<T>(sel);
    const setValue = (el: HTMLInputElement | HTMLTextAreaElement, value: string) => {
        const proto = el instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
        act(() => {
            Object.getOwnPropertyDescriptor(proto, 'value')?.set?.call(el, value);
            el.dispatchEvent(new Event('input', {bubbles: true}));
        });
    };
    return {
        ui,
        client,
        onClose,
        onDone,
        text: () => document.querySelector('[data-modal]')?.textContent ?? '',
        amount: () => q<HTMLInputElement>('#rr-adjust-amount')!,
        reason: () => q<HTMLTextAreaElement>('#rr-adjust-reason')!,
        submit: () => q<HTMLButtonElement>('[data-modal] button[type="submit"]')!,
        type: setValue,
        choose: (dir: 'up' | 'down') => act(() => {
            q<HTMLInputElement>(`#rr-adjust-${dir}`)!.click();
        }),
        send: () => act(() => {
            q<HTMLButtonElement>('[data-modal] button[type="submit"]')!.click();
        }),
    };
}

describe('adjust dialog', () => {
    test('raises: shows the points after and who will see the reason', () => {
        const d = mount();
        expect(document.activeElement).toBe(document.querySelector('h2 [tabindex="-1"]'));
        expect(document.querySelector('h2')?.textContent).toBe('포인트 조정 · 준호');
        expect(document.querySelector<HTMLInputElement>('#rr-adjust-up')!.checked).toBe(true);
        expect(d.text()).toContain('사유와 조정한 사람 이름은 준호 님에게 보여요.');
        expect(d.text()).toContain('0/500');
        expect(d.text()).not.toContain('까지 줄일 수 있어요');
        expect(d.submit().disabled).toBe(true);

        d.type(d.amount(), '10');
        d.type(d.reason(), ' 행사 상품 누락 ');
        expect(d.text()).toContain('조정 뒤 포인트 70P');
        expect(d.text()).toContain('10/500');
        expect(d.submit().disabled).toBe(false);
        d.ui.unmount();
    });

    test('lowers only as far as the points available now', () => {
        const d = mount();
        d.choose('down');
        expect(d.text()).toContain('지금 쓸 수 있는 포인트 40P까지 줄일 수 있어요.');
        d.type(d.reason(), '중복 지급 회수');

        d.type(d.amount(), '41');
        expect(d.submit().disabled).toBe(true);
        d.type(d.amount(), '5');
        expect(d.text()).toContain('조정 뒤 포인트 55P');
        expect(d.submit().disabled).toBe(false);
        d.ui.unmount();
    });

    test('the adjust button waits for a whole amount and a reason', () => {
        const d = mount();
        d.type(d.reason(), '누락');
        for (const bad of ['', '0', 'abc', '1.5', '-3', '100001']) {
            d.type(d.amount(), bad);
            expect(d.submit().disabled).toBe(true);
        }
        d.type(d.amount(), '100000');
        expect(d.submit().disabled).toBe(false);
        d.type(d.reason(), '   ');
        expect(d.submit().disabled).toBe(true);
        d.ui.unmount();
    });

    test('sends the adjustment and reports what it did', async () => {
        const d = mount();
        d.choose('down');
        d.type(d.amount(), '5');
        d.type(d.reason(), ' 중복 지급 회수 ');
        d.send();

        const call = d.client.calls[0];
        expect(call.request).toEqual({user_id: 'u1', delta: -5, reason: '중복 지급 회수', request_key: expect.any(String)});
        expect(call.request.request_key.length).toBeGreaterThanOrEqual(26);
        expect(d.submit().disabled).toBe(true);
        expect(d.submit().textContent).toBe('조정하는 중…');

        await act(async () => {
            call.answer.resolve(RESULT);
            await call.answer.promise;
        });
        expect(d.onDone).toHaveBeenCalledWith(RESULT, '준호 님의 포인트를 5P 줄였어요.');
        d.ui.unmount();
    });

    test('a server error shows under its field, moves focus there, and a retry keeps the key', async () => {
        const d = mount();
        d.type(d.amount(), '10');
        d.type(d.reason(), '누락');
        d.send();
        await act(async () => {
            d.client.calls[0].answer.reject(new RecognitionApiError({status_code: 400, id: 'rr.adjust.reason_length', message: '사유는 500자까지 쓸 수 있어요.', field: 'reason'}));
            await d.client.calls[0].answer.promise.catch(() => undefined);
        });
        expect(document.querySelector('#rr-adjust-reason-error')?.textContent).toBe('사유는 500자까지 쓸 수 있어요.');
        expect(d.reason().getAttribute('aria-invalid')).toBe('true');
        expect(document.activeElement).toBe(d.reason());

        d.send();
        await act(async () => {
            d.client.calls[1].answer.reject(new RecognitionApiError({status_code: 400, id: 'rr.adjust.amount_invalid', message: '1~100,000 사이의 정수로 써 주세요.', field: 'delta'}));
            await d.client.calls[1].answer.promise.catch(() => undefined);
        });
        expect(document.querySelector('#rr-adjust-amount-error')?.textContent).toBe('1~100,000 사이의 정수로 써 주세요.');
        expect(document.querySelector('#rr-adjust-reason-error')).toBeNull();
        expect(document.activeElement).toBe(d.amount());
        expect(d.client.calls[1].request.request_key).toBe(d.client.calls[0].request.request_key);
        d.ui.unmount();
    });

    test('other failures say so in the dialog', async () => {
        const d = mount();
        d.type(d.amount(), '10');
        d.type(d.reason(), '누락');
        d.send();
        await act(async () => {
            d.client.calls[0].answer.reject(new RecognitionApiError({status_code: 409, id: 'rr.adjust.not_enough_redeemable', message: '지금 쓸 수 있는 포인트보다 많이 줄일 수 없어요.'}));
            await d.client.calls[0].answer.promise.catch(() => undefined);
        });
        expect(document.querySelector('[role="alert"]')?.textContent).toBe('지금 쓸 수 있는 포인트보다 많이 줄일 수 없어요.');

        d.send();
        await act(async () => {
            d.client.calls[1].answer.reject(new Error('network'));
            await d.client.calls[1].answer.promise.catch(() => undefined);
        });
        expect(document.querySelector('[role="alert"]')?.textContent).toBe('포인트를 조정하지 못했어요. 다시 시도해 주세요.');
        expect(d.onDone).not.toHaveBeenCalled();
        d.ui.unmount();
    });

    test('closes on Escape and on cancel', () => {
        const d = mount();
        act(() => {
            document.querySelector('[data-modal]')!.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}));
        });
        expect(d.onClose).toHaveBeenCalledTimes(1);
        act(() => {
            Array.from(document.querySelectorAll<HTMLButtonElement>('[data-modal] button')).find((b) => b.textContent === '취소')!.click();
        });
        expect(d.onClose).toHaveBeenCalledTimes(2);
        d.ui.unmount();
    });
});
