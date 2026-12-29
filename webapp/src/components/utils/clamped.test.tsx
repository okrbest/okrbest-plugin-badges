import React, {act} from 'react';

import {Clamped} from './clamped';

import {mountUI} from '../recognition_card/test_mount';

// A text cut short after two lines can be read whole by anyone, not only by hovering
// (specs/034-a11y-followup FR-009).
describe('Clamped', () => {
    let ui: ReturnType<typeof mountUI>;
    let heights: {scroll: number; client: number};
    const original = {
        scroll: Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'scrollHeight'),
        client: Object.getOwnPropertyDescriptor(Element.prototype, 'clientHeight'),
    };
    beforeEach(() => {
        heights = {scroll: 36, client: 36};
        Object.defineProperty(HTMLElement.prototype, 'scrollHeight', {configurable: true, get: () => heights.scroll});
        Object.defineProperty(HTMLElement.prototype, 'clientHeight', {configurable: true, get: () => heights.client});
    });
    afterEach(() => {
        ui?.unmount();
        delete (HTMLElement.prototype as unknown as Record<string, unknown>).scrollHeight;
        delete (HTMLElement.prototype as unknown as Record<string, unknown>).clientHeight;
        if (original.scroll) {
            Object.defineProperty(HTMLElement.prototype, 'scrollHeight', original.scroll);
        }
        if (original.client) {
            Object.defineProperty(Element.prototype, 'clientHeight', original.client);
        }
    });

    const view = (text: string) => (
        <Clamped
            text={text}
            className='Desc'
        />
    );

    test('a text that fits has no button', () => {
        ui = mountUI(view('짧은 설명'));
        expect(ui.container.querySelector('.Desc')?.textContent).toBe('짧은 설명');
        expect(ui.container.querySelector('button')).toBeNull();
    });

    test('a text that is cut gets a button that shows it whole and folds it again', () => {
        heights = {scroll: 90, client: 36};
        ui = mountUI(view('아주 긴 설명'));
        const button = () => ui.container.querySelector('button') as HTMLButtonElement;
        const text = () => ui.container.querySelector('.Desc') as HTMLElement;
        expect(button().textContent).toBe('더 보기');
        expect(button().getAttribute('aria-expanded')).toBe('false');
        expect(button().getAttribute('aria-controls')).toBe(text().id);
        expect(text().className).toBe('Desc');

        act(() => button().click());
        expect(button().textContent).toBe('접기');
        expect(button().getAttribute('aria-expanded')).toBe('true');
        expect(text().className).toBe('Desc is-open');

        act(() => button().click());
        expect(text().className).toBe('Desc');
    });

    test('the button says what it opens when it is told', () => {
        heights = {scroll: 90, client: 36};
        ui = mountUI(
            <Clamped
                text='아주 긴 설명'
                className='Desc'
                about='커피 쿠폰'
            />,
        );
        const button = ui.container.querySelector('button') as HTMLButtonElement;
        expect(button.getAttribute('aria-label')).toBe('더 보기: 커피 쿠폰');
        expect(button.textContent).toBe('더 보기');
    });
});
