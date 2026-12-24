import React, {act} from 'react';

import {Modal, keepTabInside} from './dialog';

import {mountUI} from '../recognition_card/test_mount';

// The host's modal does not keep Tab inside (measured, specs/032-accessibility research B4), so
// the plugin's dialogs do it themselves.
jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const M = ({show, children}: {show: boolean; children?: React.ReactNode}) => (show ? (
        <div
            role='dialog'
            aria-label='시험'
            tabIndex={-1}
            data-modal='true'
        >{children}</div>
    ) : null);
    M.Header = pass;
    M.Title = pass;
    M.Body = pass;
    M.Footer = pass;
    return {Modal: M};
}, {virtual: true});

const press = (shiftKey = false) => {
    const event = new KeyboardEvent('keydown', {key: 'Tab', shiftKey, bubbles: true, cancelable: true});
    act(() => {
        (document.activeElement ?? document.body).dispatchEvent(event);
    });
    return event.defaultPrevented;
};
const focus = (el: Element | null) => act(() => (el as HTMLElement).focus());
const active = () => (document.activeElement as HTMLElement | null)?.id || document.activeElement?.tagName;

const page = (show: boolean, inner?: React.ReactNode) => (
    <>
        <button id='behind'>{'뒤'}</button>
        <Modal
            show={show}
            onHide={jest.fn()}
        >
            <Modal.Body>
                <input
                    id='first'
                    aria-label='이름'
                />
                <button
                    id='off'
                    disabled={true}
                >{'꺼짐'}</button>
                <span
                    id='program'
                    tabIndex={-1}
                >{'x'}</span>
                {inner}
            </Modal.Body>
            <Modal.Footer>
                <button id='last'>{'저장'}</button>
            </Modal.Footer>
        </Modal>
    </>
);

describe('dialog focus', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    test('Tab on the last control goes to the first, Shift+Tab on the first to the last', () => {
        ui = mountUI(page(true));
        focus(document.getElementById('last'));
        expect(press()).toBe(true);
        expect(active()).toBe('first');

        expect(press(true)).toBe(true);
        expect(active()).toBe('last');
    });

    test('leaves Tab alone in the middle', () => {
        ui = mountUI(page(true, <button id='middle'>{'가운데'}</button>));
        focus(document.getElementById('middle'));
        expect(press()).toBe(false);
        expect(press(true)).toBe(false);
        expect(active()).toBe('middle');
    });

    test('from the dialog itself, Shift+Tab goes to the last control and Tab is left alone', () => {
        ui = mountUI(page(true));
        const dialog = document.querySelector('[data-modal]');
        focus(dialog);
        expect(press()).toBe(false);
        focus(dialog);
        expect(press(true)).toBe(true);
        expect(active()).toBe('last');
    });

    test('pulls the focus in when it is behind the dialog', () => {
        ui = mountUI(page(true));
        focus(document.getElementById('behind'));
        expect(press()).toBe(true);
        expect(active()).toBe('first');
        focus(document.getElementById('behind'));
        expect(press(true)).toBe(true);
        expect(active()).toBe('last');
    });

    test('does nothing while the dialog is closed, or for other keys', () => {
        ui = mountUI(page(false));
        focus(document.getElementById('behind'));
        expect(press()).toBe(false);
        expect(active()).toBe('behind');

        ui.show(page(true));
        focus(document.getElementById('last'));
        const enter = new KeyboardEvent('keydown', {key: 'Enter', bubbles: true, cancelable: true});
        act(() => {
            document.activeElement!.dispatchEvent(enter);
        });
        expect(enter.defaultPrevented).toBe(false);
        expect(active()).toBe('last');
    });

    test('with a dialog over a dialog, only the upper one keeps the focus', () => {
        ui = mountUI(
            <>
                {page(true)}
                <Modal
                    show={true}
                    onHide={jest.fn()}
                >
                    <button id='yes'>{'예'}</button>
                    <button id='no'>{'아니요'}</button>
                </Modal>
            </>,
        );
        focus(document.getElementById('no'));
        expect(press()).toBe(true);
        expect(active()).toBe('yes');
        focus(document.getElementById('last'));
        press();
        expect(active()).toBe('yes');
    });

    test('a radio group is one stop: the chosen one', () => {
        const box = document.createElement('div');
        box.innerHTML = '<button id="a">a</button><input type="radio" name="g" id="r1" aria-label="하나"><input type="radio" name="g" id="r2" aria-label="둘" checked><input type="radio" name="g" id="r3" aria-label="셋">';
        document.body.appendChild(box);
        (box.querySelector('#r2') as HTMLElement).focus();
        const event = new KeyboardEvent('keydown', {key: 'Tab', cancelable: true});
        keepTabInside(box, event);
        expect(event.defaultPrevented).toBe(true);
        expect(active()).toBe('a');
        box.remove();
    });

    test('keeps the names the dialogs use', () => {
        expect(Modal.Header).toBeDefined();
        expect(Modal.Title).toBeDefined();
        expect(Modal.Body).toBeDefined();
        expect(Modal.Footer).toBeDefined();
    });
});
