import React, {act} from 'react';
import {createRoot} from 'react-dom/client';
import {IntlProvider} from 'react-intl';

import type {RecognitionCardState} from 'types/recognition';

import {CosignButton} from './cosign_button';
import {cardState} from './test_fixtures';

import {messages, render} from '../recognition_admin/test_utils';

function viewer(state: RecognitionCardState, edit: Partial<RecognitionCardState['viewer']>, count = state.cosign_count) {
    return {...state, cosign_count: count, viewer: {...state.viewer, ...edit}};
}

// mount renders the button with a parent that keeps the state it is handed, like the card does.
function mount(start: RecognitionCardState, toggle: (id: string, cosign: boolean) => Promise<RecognitionCardState>) {
    (globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;
    const errors: string[] = [];
    const container = document.createElement('div');
    const root = createRoot(container);
    function Parent() {
        const [state, setState] = React.useState(start);
        return (
            <CosignButton
                state={state}
                onChange={setState}
                onError={(text) => errors.push(text)}
                toggle={toggle}
            />
        );
    }
    act(() => {
        root.render(
            <IntlProvider
                locale='ko'
                messages={messages('ko')}
            >
                <Parent/>
            </IntlProvider>,
        );
    });
    const button = () => container.querySelector('button')!;
    return {container, button, errors, unmount: () => act(() => root.unmount())};
}

function deferred<T>() {
    let resolve!: (v: T) => void;
    let reject!: (e: unknown) => void;
    const promise = new Promise<T>((res, rej) => {
        resolve = res;
        reject = rej;
    });
    return {promise, resolve, reject};
}

describe('cosign button', () => {
    const noToggle = jest.fn();

    test('is a toggle button for those who may cosign', () => {
        const html = render(
            <CosignButton
                state={cardState()}
                onChange={jest.fn()}
                onError={jest.fn()}
                toggle={noToggle}
            />,
        );
        expect(html).toMatch(/^<button type="button" class="RecognitionCard__cosignButton" aria-pressed="false">/);
        expect(html).toContain('<i class="icon icon-star-outline" aria-hidden="true"></i>함께 칭찬 3</button>');

        const pressed = render(
            <CosignButton
                state={viewer(cardState(), {cosigned: true}, 0)}
                onChange={jest.fn()}
                onError={jest.fn()}
                toggle={noToggle}
            />,
        );
        expect(pressed).toContain('aria-pressed="true"');
        expect(pressed).toContain('<i class="icon icon-star" aria-hidden="true"></i>함께 칭찬</button>');
    });

    test('is plain text for others, and nothing without cosigns', () => {
        const others = viewer(cardState(), {can_cosign: false});
        const html = render(
            <CosignButton
                state={others}
                onChange={jest.fn()}
                onError={jest.fn()}
                toggle={noToggle}
            />,
        );
        expect(html).toBe('<span class="RecognitionCard__cosignCount">함께 칭찬 3</span>');
        expect(render(
            <CosignButton
                state={{...others, cosign_count: 0}}
                onChange={jest.fn()}
                onError={jest.fn()}
                toggle={noToggle}
            />,
        )).toBe('');
    });

    test('shows the change at once, then takes the answer', async () => {
        const answer = deferred<RecognitionCardState>();
        const toggle = jest.fn(() => answer.promise);
        const ui = mount(cardState(), toggle);

        act(() => ui.button().click());
        expect(toggle).toHaveBeenCalledWith('rec1', true);
        expect(ui.button().getAttribute('aria-pressed')).toBe('true');
        expect(ui.button().textContent).toBe('함께 칭찬 4');

        await act(async () => answer.resolve(viewer(cardState(), {cosigned: true}, 5)));
        expect(ui.button().textContent).toBe('함께 칭찬 5');
        ui.unmount();
    });

    test('ignores a second press while asking', async () => {
        const answer = deferred<RecognitionCardState>();
        const toggle = jest.fn(() => answer.promise);
        const ui = mount(cardState(), toggle);

        act(() => ui.button().click());
        act(() => ui.button().click());
        expect(toggle).toHaveBeenCalledTimes(1);
        await act(async () => answer.resolve(viewer(cardState(), {cosigned: true}, 4)));
        ui.unmount();
    });

    test('goes back and says so when the request fails', async () => {
        const answer = deferred<RecognitionCardState>();
        const ui = mount(viewer(cardState(), {cosigned: true}), () => answer.promise);

        act(() => ui.button().click());
        expect(ui.button().textContent).toBe('함께 칭찬 2');
        await act(async () => answer.reject(new Error('down')));
        expect(ui.button().getAttribute('aria-pressed')).toBe('true');
        expect(ui.button().textContent).toBe('함께 칭찬 3');
        expect(ui.errors).toEqual(['함께 칭찬을 반영하지 못했어요. 잠시 뒤 다시 눌러 주세요.']);
        ui.unmount();
    });
});
