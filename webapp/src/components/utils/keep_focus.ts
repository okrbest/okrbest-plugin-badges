import {useEffect} from 'react';
import type {RefObject} from 'react';

import {focusInside, focusLost} from './focus';

// useKeepFocus keeps the keyboard focus from falling to the page when what held it goes away
// inside a screen: a "show more" button that brought the last page, a "try again" button
// replaced by what it loaded, a row removed after it was handled in a dialog
// (specs/034-a11y-followup FR-001). One call at the root of a screen covers every such place
// in it.
//
// It only acts when the focus is truly lost (on the page itself) and it was this screen that
// had it: the element that held it is gone, or a dialog opened from it has closed. A reader
// who moves the focus elsewhere, or clicks an empty spot, is left alone.

const LISTS = 'ul, ol, tbody';
const DIALOGS = '.modal, [role="dialog"]';

type Anchors = {

    // around are the element's ancestors inside the screen, nearest first.
    around: HTMLElement[];

    // list is the nearest list before the element (what a "show more" button adds to), with
    // how many rows it had.
    list: Element | null;
    rows: number;
};

function anchorsOf(el: HTMLElement, root: HTMLElement): Anchors {
    const around: HTMLElement[] = [];
    let list: Element | null = null;
    for (let a: HTMLElement | null = el; a && a !== root; a = a.parentElement) {
        if (a !== el) {
            around.push(a);
        }
        for (let p = a.previousElementSibling; p && !list; p = p.previousElementSibling) {
            if (p.matches(LISTS)) {
                list = p;
            } else {
                const inner = p.querySelectorAll(LISTS);
                list = inner.length > 0 ? inner[inner.length - 1] : null;
            }
        }
    }
    around.push(root);
    return {around, list, rows: list ? list.children.length : 0};
}

// reach puts the focus on a place that is not a control, making it focusable for that.
function reach(place: HTMLElement): boolean {
    if (!place.hasAttribute('tabindex')) {
        place.setAttribute('tabindex', '-1');
    }
    place.focus();
    return document.activeElement === place;
}

export function useKeepFocus(ref: RefObject<HTMLElement | null>) {
    useEffect(() => {
        const root = ref.current;
        if (!root) {
            return undefined;
        }
        let mode: 'none' | 'inside' | 'dialog' = 'none';
        let last: HTMLElement | null = null;
        let anchors: Anchors | null = null;

        const restore = () => {
            if (last && last.isConnected && !(last as HTMLButtonElement).disabled) {
                last.focus();
                if (document.activeElement === last) {
                    return;
                }
            }
            if (!anchors) {
                return;
            }

            // New rows came where the element was: go to the first of them.
            const {list, rows, around} = anchors;
            if (list && list.isConnected && list.children.length > rows) {
                const row = list.children[rows] as HTMLElement;
                if (focusInside(row) || reach(row)) {
                    return;
                }
            }

            // Otherwise the nearest part around it that is still there.
            const near = around.find((a) => a.isConnected);
            if (near && !focusInside(near)) {
                reach(near);
            }
        };

        const body = new MutationObserver(() => check());
        const watchPage = (on: boolean) => {
            body.disconnect();
            if (on) {
                body.observe(document.body, {childList: true, subtree: true});
            }
        };

        const check = () => {
            if (mode === 'none') {
                return;
            }
            const active = document.activeElement;
            if (!focusLost()) {
                // The focus is somewhere: note where, and act no more unless it comes back.
                if (active && root.contains(active)) {
                    return;
                }
                if (mode === 'dialog' && active && active.closest(DIALOGS)) {
                    return;
                }
                mode = 'none';
                watchPage(false);
                return;
            }
            if (mode === 'inside' && last && last.isConnected && !(last as HTMLButtonElement).disabled) {
                // What held the focus is still there: the reader let go of it.
                return;
            }
            watchPage(false);
            mode = 'inside';
            restore();
        };

        const onFocusIn = (e: FocusEvent) => {
            const el = e.target as HTMLElement;
            mode = 'inside';
            watchPage(false);
            last = el;
            anchors = anchorsOf(el, root);
        };
        const onFocusOut = (e: FocusEvent) => {
            const to = e.relatedTarget as HTMLElement | null;
            if (!to || root.contains(to)) {
                return;
            }
            if (to.closest(DIALOGS)) {
                // A dialog opened from here: when it is gone the focus comes back.
                mode = 'dialog';
                watchPage(true);
            } else {
                mode = 'none';
            }
        };

        const inside = new MutationObserver(() => check());
        inside.observe(root, {childList: true, subtree: true});
        root.addEventListener('focusin', onFocusIn);
        root.addEventListener('focusout', onFocusOut);
        return () => {
            inside.disconnect();
            body.disconnect();
            root.removeEventListener('focusin', onFocusIn);
            root.removeEventListener('focusout', onFocusOut);
        };
    }, [ref]);
}
