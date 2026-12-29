import React, {act} from 'react';

import {Announce, AnnouncerProvider, Notice, useAfterDialogs, useAnnounce, useAnnouncer} from './announcer';
import {focusInside} from './focus';
import {Loading} from './loading';

import {mountUI} from '../recognition_card/test_mount';

// What changes on the screen is said through a region that is already there
// (specs/034-a11y-followup FR-002, FR-003).
describe('announcer', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    const region = () => ui.container.querySelector('[role="status"]') as HTMLElement;
    const click = (id: string) => act(() => (ui.container.querySelector(`#${id}`) as HTMLElement).click());

    const Local = () => {
        const [node, announce] = useAnnouncer();
        return (
            <div>
                <button
                    id='say'
                    onClick={() => announce('저장했어요')}
                >{'저장'}</button>
                <button
                    id='clear'
                    onClick={() => announce('')}
                >{'지움'}</button>
                {node}
            </div>
        );
    };

    test('the region is there before anything is said, empty and out of sight', () => {
        ui = mountUI(<Local/>);
        expect(region()).not.toBeNull();
        expect(region().textContent).toBe('');
        expect(region().className).toBe('sr-only');
        expect(region().getAttribute('aria-live')).toBe('polite');
    });

    test('says a text, and says the same text again as a change', () => {
        ui = mountUI(<Local/>);
        click('say');
        expect(region().textContent).toBe('저장했어요');
        const first = Array.from(region().children).find((c) => c.textContent) as Element;

        click('say');
        expect(region().textContent).toBe('저장했어요');
        const second = Array.from(region().children).find((c) => c.textContent) as Element;
        expect(second).not.toBe(first);

        click('clear');
        expect(region().textContent).toBe('');
    });

    const Child = ({text}: {text: string}) => {
        const announce = useAnnounce();
        return (
            <button
                id='child'
                onClick={() => announce(text)}
            >{'알림'}</button>
        );
    };

    test('a screen has one region its parts speak through', () => {
        ui = mountUI(
            <AnnouncerProvider>
                <Child text='신청을 승인했어요'/>
            </AnnouncerProvider>,
        );
        expect(ui.container.querySelectorAll('[role="status"]')).toHaveLength(1);
        click('child');
        expect(region().textContent).toBe('신청을 승인했어요');
    });

    test('a part outside such a screen still works: it says nothing', () => {
        ui = mountUI(<Child text='x'/>);
        click('child');
        expect(ui.container.querySelector('[role="status"]')).toBeNull();
    });

    test('loading is words for the one who reads, and is said through the screen', () => {
        ui = mountUI(
            <AnnouncerProvider>
                <Loading label='불러오는 중…'/>
            </AnnouncerProvider>,
        );
        expect(ui.container.querySelector('.RecognitionLoading')?.textContent).toBe('불러오는 중…');
        expect(ui.container.querySelector('.RecognitionLoading')?.className).toContain('sr-only');
        expect(region().textContent).toBe('불러오는 중…');
    });
});

// A notice that comes and goes is shown as it was, and said through a region that is always
// there (specs/034-a11y-followup FR-003).
describe('Notice', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    test('keeps a status region from the start and shows the text only when there is one', () => {
        ui = mountUI(
            <Notice
                text=''
                className='Help'
            />,
        );
        const region = () => ui.container.querySelector('[role="status"]') as HTMLElement;
        expect(region().className).toBe('sr-only');
        expect(region().textContent).toBe('');
        expect(ui.container.querySelector('.Help')).toBeNull();

        ui.show(
            <Notice
                text='지우지 못했어요'
                className='Help'
                as='span'
            />,
        );
        expect(region().textContent).toBe('지우지 못했어요');
        const shown = ui.container.querySelector('.Help') as HTMLElement;
        expect(shown.tagName).toBe('SPAN');
        expect(shown.textContent).toBe('지우지 못했어요');
        expect(shown.hasAttribute('role')).toBe(false);
    });
});

// While a dialog is up the page behind it is hidden from the reader, so what is said then is
// lost. It is said once the dialog is gone (specs/034-a11y-followup FR-003).
describe('announcing around a dialog', () => {
    let ui: ReturnType<typeof mountUI>;
    beforeEach(() => jest.useFakeTimers());
    afterEach(() => {
        ui?.unmount();
        document.body.classList.remove('modal-open');
        document.querySelectorAll('[role="dialog"]').forEach((m) => m.remove());
        jest.useRealTimers();
    });

    const region = () => ui.container.querySelector('[role="status"]') as HTMLElement;

    // The host marks the page while a modal hides it; that mark is what the announcer waits on.
    const dialog = () => {
        document.body.classList.add('modal-open');
        return {remove: () => document.body.classList.remove('modal-open')};
    };
    const pass = (ms: number) => act(() => {
        jest.advanceTimersByTime(ms);
    });

    test('waits for the dialog to go, then says it', () => {
        const m = dialog();
        ui = mountUI(
            <AnnouncerProvider>
                <Announce text='신청을 승인했어요'/>
            </AnnouncerProvider>,
        );
        expect(region().textContent).toBe('');
        pass(1000);
        expect(region().textContent).toBe('');

        m.remove();
        pass(400);
        expect(region().textContent).toBe('신청을 승인했어요');
    });

    test('says it at once when no dialog is up, and says nothing for no text', () => {
        ui = mountUI(
            <AnnouncerProvider>
                <Announce text=''/>
            </AnnouncerProvider>,
        );
        expect(region().textContent).toBe('');
        ui.show(
            <AnnouncerProvider>
                <Announce text='가치를 더했어요'/>
            </AnnouncerProvider>,
        );
        expect(region().textContent).toBe('가치를 더했어요');
    });

    test('gives up waiting after a while and says it anyway', () => {
        dialog();
        ui = mountUI(
            <AnnouncerProvider>
                <Announce text='저장했어요'/>
            </AnnouncerProvider>,
        );
        pass(6000);
        expect(region().textContent).toBe('저장했어요');
    });

    // The host keeps some dialog-like elements on the page for good (the mobile sidebar); they
    // hide nothing and must not hold anything back.
    test('an element that only calls itself a dialog holds nothing back', () => {
        const side = document.createElement('div');
        side.setAttribute('role', 'dialog');
        side.setAttribute('aria-label', '옆 메뉴');
        document.body.appendChild(side);
        ui = mountUI(
            <AnnouncerProvider>
                <Announce text='저장했어요'/>
            </AnnouncerProvider>,
        );
        expect(region().textContent).toBe('저장했어요');
    });

    // What is already so when a part is drawn is not news: it is there at once, dialog or not.
    test('text that is there from the start is not held back', () => {
        dialog();
        ui = mountUI(<Own text='응답했어요'/>);
        expect(ui.container.querySelector('p')?.textContent).toBe('응답했어요');
    });

    test('loading is taken out of the region when it ends', () => {
        const Screen = ({loading}: {loading: boolean}) => (
            <AnnouncerProvider>
                {loading && <Loading label='불러오는 중…'/>}
            </AnnouncerProvider>
        );
        ui = mountUI(<Screen loading={true}/>);
        expect(region().textContent).toBe('불러오는 중…');
        ui.show(<Screen loading={false}/>);
        expect(region().textContent).toBe('');
    });

    const Own = ({text}: {text: string}) => <p aria-live='polite'>{useAfterDialogs(text)}</p>;

    test('a region a part keeps itself holds a change back the same way', () => {
        ui = mountUI(<Own text=''/>);
        const own = () => ui.container.querySelector('p')?.textContent;
        const m = dialog();
        ui.show(<Own text='리워드를 신청했어요'/>);
        expect(own()).toBe('');
        m.remove();
        pass(400);
        expect(own()).toBe('리워드를 신청했어요');
    });
});

describe('focusInside', () => {
    test('goes to the first control, or to the place itself when it has none', () => {
        const box = document.createElement('div');
        box.innerHTML = '<p>글</p><button disabled>끔</button><a href="#x" id="link">링크</a><button id="b">버튼</button>';
        document.body.appendChild(box);
        expect(focusInside(box)).toBe(true);
        expect(document.activeElement?.id).toBe('link');

        const bare = document.createElement('div');
        bare.tabIndex = -1;
        bare.id = 'bare';
        document.body.appendChild(bare);
        expect(focusInside(bare)).toBe(true);
        expect(document.activeElement?.id).toBe('bare');

        expect(focusInside(null)).toBe(false);
        box.remove();
        bare.remove();
    });
});
