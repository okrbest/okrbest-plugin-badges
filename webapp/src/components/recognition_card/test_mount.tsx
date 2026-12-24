import {recordState} from 'a11y/sweep';
import React, {act} from 'react';
import {createRoot} from 'react-dom/client';
import {IntlProvider} from 'react-intl';

import {messages} from '../recognition_admin/test_utils';

// mountUI renders node into a detached container so tests can click and type.
export function mountUI(node: React.ReactElement) {
    (globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    const show = (next: React.ReactElement) => act(() => {
        root.render(
            <IntlProvider
                locale='ko'
                messages={messages('ko')}
            >
                {next}
            </IntlProvider>,
        );
    });
    show(node);

    // Every state a test leaves on the page goes to the accessibility sweep: the whole body,
    // since dialogs are drawn outside the container.
    const keep = () => recordState(document.body.innerHTML);
    const buttonNamed = (text: string) => Array.from(container.querySelectorAll('button')).find((b) => b.textContent === text);
    return {
        container,
        show: (next: React.ReactElement) => {
            keep();
            show(next);
        },
        buttonNamed,
        unmount: () => {
            keep();
            act(() => root.unmount());
            container.remove();
        },
    };
}

export function deferred<T>() {
    let resolve!: (v: T) => void;
    let reject!: (e: unknown) => void;
    const promise = new Promise<T>((res, rej) => {
        resolve = res;
        reject = rej;
    });
    return {promise, resolve, reject};
}
