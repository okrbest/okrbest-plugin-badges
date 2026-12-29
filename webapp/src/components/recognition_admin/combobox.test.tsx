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

// The list is not seen by everyone: how many choices there are is said, and a choice is not
// taken from a list that is about to be replaced (specs/034-a11y-followup FR-006).
describe('combobox: what the list holds', () => {
    let ui: ReturnType<typeof mountUI>;
    beforeAll(() => {
        Element.prototype.scrollIntoView = jest.fn();
    });
    afterEach(() => {
        ui?.unmount();
        jest.useRealTimers();
    });

    const box = (options: Array<{value: string; label: string}>, onSelect = jest.fn()) => (
        <>
            <label htmlFor='c'>{'채널'}</label>
            <Combobox
                id='c'
                selectedLabel=''
                selectedValue=''
                options={options}
                onQueryChange={jest.fn()}
                onSelect={onSelect}
                emptyText='맞는 채널이 없어요.'
            />
        </>
    );
    const input = () => ui.container.querySelector('#c') as HTMLInputElement;
    const said = () => ui.container.querySelector('[role="status"]')?.textContent;
    const type = (text: string) => act(() => {
        const set = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!;
        set.call(input(), text);
        input().dispatchEvent(new Event('input', {bubbles: true}));
    });
    const enter = () => act(() => {
        input().dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', bubbles: true, cancelable: true}));
    });

    test('says how many choices there are while the list is open, and when there are none', () => {
        ui = mountUI(box([{value: 'a', label: '칭찬'}, {value: 'b', label: '공지'}]));
        expect(said()).toBe('');
        act(() => input().focus());
        expect(said()).toBe('2개');

        ui.show(box([]));
        expect(said()).toBe('맞는 채널이 없어요.');

        act(() => input().blur());
        expect(said()).toBe('');
    });

    test('Enter right after typing waits for the new list instead of taking from the old one', () => {
        jest.useFakeTimers();
        const onSelect = jest.fn();
        const old = [{value: '', label: '없음'}, {value: 'a', label: '칭찬'}];
        ui = mountUI(box(old, onSelect));
        act(() => input().focus());
        type('공');
        enter();
        expect(onSelect).not.toHaveBeenCalled();
        expect(input().getAttribute('aria-expanded')).toBe('true');

        // The list for what was typed arrives: Enter takes from it.
        ui.show(box([{value: 'b', label: '공지'}], onSelect));
        enter();
        expect(onSelect).toHaveBeenCalledWith('b');
    });

    test('a list that does not change with what is typed is taken from after a moment', () => {
        jest.useFakeTimers();
        const onSelect = jest.fn();
        const fixed = [{value: 'a', label: '칭찬'}];
        ui = mountUI(box(fixed, onSelect));
        act(() => input().focus());
        type('칭');
        enter();
        expect(onSelect).not.toHaveBeenCalled();
        act(() => {
            jest.advanceTimersByTime(500);
        });
        enter();
        expect(onSelect).toHaveBeenCalledWith('a');
    });
});
