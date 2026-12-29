import React, {act} from 'react';

import {AnnouncerProvider, useAnnounce, useAnnouncer} from './announcer';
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
