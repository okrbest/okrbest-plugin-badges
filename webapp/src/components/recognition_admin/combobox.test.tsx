import React, {act} from 'react';

import Combobox from './combobox';

import {mountUI} from '../recognition_card/test_mount';

// Inside a dialog, Escape closes the list and not the dialog: the host's modal listens for
// Escape on the page (specs/032-accessibility research C5).
describe('combobox inside a dialog', () => {
    let ui: ReturnType<typeof mountUI>;
    const onPage = jest.fn();
    beforeAll(() => {
        // The list scrolls its active option into view; the test page has no layout.
        Element.prototype.scrollIntoView = jest.fn();
    });
    beforeEach(() => document.addEventListener('keydown', onPage));
    afterEach(() => {
        document.removeEventListener('keydown', onPage);
        ui?.unmount();
    });

    const escape = () => act(() => {
        document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true}));
    });

    test('Escape closes the open list and goes no further; with the list closed it goes on', () => {
        const around = jest.fn();
        ui = mountUI(
            <div
                role='presentation'
                onKeyDown={around}
            >
                <label htmlFor='c'>{'채널'}</label>
                <Combobox
                    id='c'
                    selectedLabel=''
                    selectedValue=''
                    options={[{value: 'a', label: '칭찬'}, {value: 'b', label: '공지'}]}
                    onQueryChange={jest.fn()}
                    onSelect={jest.fn()}
                    emptyText='없음'
                />
            </div>,
        );
        const input = ui.container.querySelector('#c') as HTMLInputElement;
        act(() => input.focus());
        expect(input.getAttribute('aria-expanded')).toBe('true');

        escape();
        expect(input.getAttribute('aria-expanded')).toBe('false');
        expect(around).not.toHaveBeenCalled();
        expect(onPage).not.toHaveBeenCalled();

        escape();
        expect(around).toHaveBeenCalledTimes(1);
        expect(onPage).toHaveBeenCalledTimes(1);
    });
});
