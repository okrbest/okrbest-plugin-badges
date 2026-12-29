import React, {act, useState} from 'react';

import {useKeepFocus} from './keep_focus';

import {mountUI} from '../recognition_card/test_mount';

// The focus does not fall to the page when what held it goes away
// (specs/034-a11y-followup FR-001).
describe('useKeepFocus', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    // The watcher answers after the page changed, as a browser calls it.
    const settle = () => act(async () => {
        await Promise.resolve();
        await new Promise((r) => setTimeout(r, 0));
    });
    const press = async (id: string) => {
        const el = document.getElementById(id) as HTMLElement;
        act(() => el.focus());
        act(() => el.click());
        await settle();
    };
    const active = () => {
        const a = document.activeElement as HTMLElement | null;
        return a?.id || a?.getAttribute('data-name') || a?.tagName;
    };

    const Screen = ({children}: {children: React.ReactNode}) => {
        const root = useKeepFocus();
        return (
            <div
                ref={root}
                data-name='screen'
            >
                {children}
            </div>
        );
    };

    const List = ({pages}: {pages: number}) => {
        const [shown, setShown] = useState(1);
        return (
            <section data-name='section'>
                <h3>{'내역'}</h3>
                <ul>
                    {Array.from({length: shown * 2}, (_, i) => <li key={i}>{`줄 ${i + 1}`}</li>)}
                </ul>
                {shown < pages && (
                    <button
                        id='more'
                        onClick={() => setShown(shown + 1)}
                    >{'더 보기'}</button>
                )}
            </section>
        );
    };

    test('when "show more" brings the last page and goes away, the focus is on the first new row', async () => {
        ui = mountUI(<Screen><List pages={2}/></Screen>);
        await press('more');
        expect(document.getElementById('more')).toBeNull();
        expect(document.activeElement?.textContent).toBe('줄 3');
        expect(document.activeElement?.getAttribute('tabindex')).toBe('-1');
    });

    test('while "show more" stays, the focus stays on it', async () => {
        ui = mountUI(<Screen><List pages={3}/></Screen>);
        await press('more');
        expect(active()).toBe('more');
    });

    const Retry = () => {
        const [state, setState] = useState<'failed' | 'loading' | 'ready'>('failed');
        return (
            <section data-name='section'>
                {state === 'failed' && (
                    <div>
                        <p>{'불러오지 못했어요.'}</p>
                        <button
                            id='retry'
                            onClick={() => setState('loading')}
                        >{'다시 시도'}</button>
                    </div>
                )}
                {state === 'loading' && (
                    <p>
                        {'불러오는 중…'}
                        <button
                            id='finish'
                            tabIndex={-1}
                            onClick={() => setState('ready')}
                        >{'끝'}</button>
                    </p>
                )}
                {state === 'ready' && <a href='#x'>{'내용'}</a>}
            </section>
        );
    };

    test('after "try again" the focus is on the part that is being read again, and stays there', async () => {
        ui = mountUI(<Screen><Retry/></Screen>);
        await press('retry');
        expect(active()).toBe('section');
        act(() => (document.getElementById('finish') as HTMLElement).click());
        await settle();
        expect(active()).toBe('section');
    });

    const WithDialog = () => {
        const [open, setOpen] = useState(false);
        const [rows, setRows] = useState(['a', 'b']);
        return (
            <>
                <Screen>
                    <ul data-name='list'>
                        {rows.map((r) => (
                            <li key={r}>
                                <button
                                    id={`open-${r}`}
                                    onClick={() => setOpen(true)}
                                >{`처리 ${r}`}</button>
                            </li>
                        ))}
                    </ul>
                </Screen>
                {open && (
                    <div
                        role='dialog'
                        aria-label='창'
                    >
                        <button
                            id='done'
                            onClick={() => {
                                setRows(['b']);
                                setOpen(false);
                            }}
                        >{'처리'}</button>
                        <button
                            id='cancel'
                            onClick={() => setOpen(false)}
                        >{'취소'}</button>
                    </div>
                )}
            </>
        );
    };

    const openDialog = async (id: string) => {
        const opener = document.getElementById(id) as HTMLElement;
        act(() => opener.focus());
        act(() => opener.click());

        // A browser moves the focus into the dialog and tells the opener where it went.
        const inDialog = document.getElementById('cancel') as HTMLElement;
        act(() => {
            opener.dispatchEvent(new FocusEvent('focusout', {bubbles: true, relatedTarget: inDialog}));
            inDialog.focus();
        });
    };

    test('a dialog closes and its opener is still there: the focus goes back to the opener', async () => {
        ui = mountUI(<WithDialog/>);
        await openDialog('open-a');
        act(() => (document.getElementById('cancel') as HTMLElement).click());
        await settle();
        expect(active()).toBe('open-a');
    });

    test('a dialog closes and its opener is gone: the focus goes to what is left around it', async () => {
        ui = mountUI(<WithDialog/>);
        await openDialog('open-a');
        act(() => (document.getElementById('done') as HTMLElement).click());
        await settle();
        expect(document.getElementById('open-a')).toBeNull();
        expect(active()).toBe('open-b');
    });

    test('leaves the focus alone when the reader took it away', async () => {
        ui = mountUI(
            <>
                <Screen><List pages={2}/></Screen>
                <button id='elsewhere'>{'다른 곳'}</button>
            </>,
        );
        const more = document.getElementById('more') as HTMLElement;
        const elsewhere = document.getElementById('elsewhere') as HTMLElement;
        act(() => more.focus());
        act(() => {
            more.dispatchEvent(new FocusEvent('focusout', {bubbles: true, relatedTarget: elsewhere}));
            elsewhere.focus();
        });
        act(() => more.click());
        await settle();
        expect(active()).toBe('elsewhere');

        // Nor when the reader put the focus nowhere (clicked an empty spot).
        act(() => (document.getElementById('elsewhere') as HTMLElement).blur());
        await settle();
        expect(document.activeElement).toBe(document.body);
    });

    // The reader let go of the focus inside the screen (clicked an empty spot): what held it
    // may go away later, and the focus must not come back on its own.
    test('does not take the focus back after the reader let go of it here', async () => {
        ui = mountUI(<Screen><List pages={2}/></Screen>);
        const more = document.getElementById('more') as HTMLElement;
        act(() => more.focus());
        act(() => more.blur());
        await settle();
        act(() => more.click());
        await settle();
        expect(document.getElementById('more')).toBeNull();
        expect(document.activeElement).toBe(document.body);
    });

    test('"show more" pressed again on the last page goes to the first row of that page', async () => {
        ui = mountUI(<Screen><List pages={3}/></Screen>);
        await press('more');
        expect(active()).toBe('more');
        await press('more');
        expect(document.getElementById('more')).toBeNull();
        expect(document.activeElement?.textContent).toBe('줄 5');
    });

    const Rows = () => {
        const [rows, setRows] = useState(['a', 'b', 'c', 'd']);
        return (
            <ul>
                {rows.map((r) => (
                    <li key={r}>
                        <button
                            id={`drop-${r}`}
                            onClick={() => setRows(rows.filter((x) => x !== r))}
                        >{`지우기 ${r}`}</button>
                    </li>
                ))}
            </ul>
        );
    };

    test('a row that goes away leaves the focus on the row that took its place, or the last one', async () => {
        ui = mountUI(<Screen><Rows/></Screen>);
        await press('drop-c');
        expect(active()).toBe('drop-d');
        await press('drop-d');
        expect(active()).toBe('drop-b');
    });

    const Late = () => {
        const root = useKeepFocus();
        const [ready, setReady] = useState(false);
        if (!ready) {
            return (
                <button
                    id='load'
                    onClick={() => setReady(true)}
                >{'불러오기'}</button>
            );
        }
        return (
            <div ref={root}><List pages={2}/></div>
        );
    };

    test('a screen that is drawn later is watched from then on', async () => {
        ui = mountUI(<Late/>);
        act(() => (document.getElementById('load') as HTMLElement).click());
        await settle();
        await press('more');
        expect(document.activeElement?.textContent).toBe('줄 3');
    });

    test('puts the focus back without scrolling the page', async () => {
        ui = mountUI(<Screen><List pages={2}/></Screen>);
        const spy = jest.spyOn(HTMLElement.prototype, 'focus');
        try {
            const more = document.getElementById('more') as HTMLElement;
            act(() => more.focus());
            spy.mockClear();
            act(() => more.click());
            await settle();
            expect(spy).toHaveBeenCalled();
            expect(spy.mock.calls.every((c) => (c[0] as FocusOptions | undefined)?.preventScroll === true)).toBe(true);
        } finally {
            spy.mockRestore();
        }
    });
});
