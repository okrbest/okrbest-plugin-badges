import {useEffect, useState} from 'react';

import {focusInside, focusLost} from './focus';

// useKeepFocus keeps the keyboard focus from falling to the page when what held it goes away
// inside a screen: a "show more" button that brought the last page, a "try again" button
// replaced by what it loaded, a row removed after it was handled in a dialog
// (specs/034-a11y-followup FR-001). It gives the ref to put on the root of the screen; one
// call covers every such place in it, and a root that is drawn later is watched from then on.
//
// It only acts when the focus is truly lost (on the page itself) and it was this screen that
// had it: the element that held it is gone, or a dialog opened from it has closed. A reader
// who moves the focus elsewhere, or lets go of it (clicks an empty spot), is left alone. It
// never scrolls: the focus goes back to where the reader was.

const LISTS = 'ul, ol, tbody';
const ROWS = 'li, tr';
const DIALOGS = '.modal, [role="dialog"]';
const QUIET = {preventScroll: true};

type Anchors = {

    // around are the element's ancestors inside the screen, nearest first.
    around: HTMLElement[];

    // more is the nearest list before the element (what a "show more" button adds to), with
    // how many rows it had.
    more: Element | null;
    rows: number;

    // own is the list the element's own row is in, with the row's place in it.
    own: Element | null;
    place: number;
};

function anchorsOf(el: HTMLElement, root: HTMLElement): Anchors {
    const around: HTMLElement[] = [];
    let more: Element | null = null;
    for (let a: HTMLElement | null = el; a && a !== root; a = a.parentElement) {
        if (a !== el) {
            around.push(a);
        }
        for (let p = a.previousElementSibling; p && !more; p = p.previousElementSibling) {
            if (p.matches(LISTS)) {
                more = p;
            } else {
                const inner = p.querySelectorAll(LISTS);
                more = inner.length > 0 ? inner[inner.length - 1] : null;
            }
        }
    }
    around.push(root);

    const row = el.closest(ROWS);
    const own = row && root.contains(row) ? row.parentElement : null;
    const place = own && row ? Array.prototype.indexOf.call(own.children, row) : -1;
    return {around, more, rows: more ? more.children.length : 0, own, place};
}

// reach puts the focus on a place that is not a control, making it focusable for that.
function reach(place: HTMLElement): boolean {
    if (!place.hasAttribute('tabindex')) {
        place.setAttribute('tabindex', '-1');
    }
    place.focus(QUIET);
    return document.activeElement === place;
}

const usable = (el: HTMLElement | null): el is HTMLElement => Boolean(el && el.isConnected && !(el as HTMLButtonElement).disabled);

export function useKeepFocus(): (node: HTMLElement | null) => void {
    const [root, setRoot] = useState<HTMLElement | null>(null);

    useEffect(() => {
        if (!root) {
            return undefined;
        }
        let mode: 'none' | 'inside' | 'dialog' = 'none';
        let last: HTMLElement | null = null;
        let anchors: Anchors | null = null;
        let letGo: ReturnType<typeof setTimeout> | undefined;

        const restore = () => {
            if (usable(last)) {
                last.focus(QUIET);
                if (document.activeElement === last) {
                    return;
                }
            }
            if (!anchors) {
                return;
            }
            const {more, rows, own, place, around} = anchors;

            // New rows came where the element was: go to the first of them.
            if (more && more.isConnected && more.children.length > rows) {
                const row = more.children[rows] as HTMLElement;
                if (focusInside(row) || reach(row)) {
                    return;
                }
            }

            // Its own row went away: the row that took its place, or the last one.
            if (own && own.isConnected && own.children.length > 0) {
                const row = own.children[Math.min(place, own.children.length - 1)] as HTMLElement;
                if (focusInside(row) || reach(row)) {
                    return;
                }
            }

            // Otherwise the nearest part around it that is still there. The whole screen is
            // taken as it is, not by its first control, which may be far from where the
            // reader was.
            const near = around.find((a) => a.isConnected);
            if (near && (near === root || !focusInside(near))) {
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
                // The focus is somewhere. Here: keep what is around it up to date (a list that
                // grew). In the dialog: wait. Elsewhere: the reader moved on.
                if (active && root.contains(active)) {
                    if (usable(last)) {
                        anchors = anchorsOf(last, root);
                    }
                    return;
                }
                if (mode === 'dialog' && active && active.closest(DIALOGS)) {
                    return;
                }
                mode = 'none';
                watchPage(false);
                return;
            }
            if (mode === 'inside' && usable(last)) {
                // What held the focus is still there: the reader let go of it.
                return;
            }
            watchPage(false);
            mode = 'inside';
            restore();
        };

        const onFocusIn = (e: FocusEvent) => {
            const el = e.target as HTMLElement;
            clearTimeout(letGo);
            mode = 'inside';
            watchPage(false);
            last = el;
            anchors = anchorsOf(el, root);
        };
        const onFocusOut = (e: FocusEvent) => {
            const to = e.relatedTarget as HTMLElement | null;
            if (to && root.contains(to)) {
                return;
            }
            if (!to) {
                // No next place: either the element is being removed (then it is gone in a
                // moment and the focus is ours to put back), or the reader let go of it.
                clearTimeout(letGo);
                letGo = setTimeout(() => {
                    if (mode === 'inside' && usable(last) && focusLost()) {
                        mode = 'none';
                    }
                }, 0);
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
            clearTimeout(letGo);
            inside.disconnect();
            body.disconnect();
            root.removeEventListener('focusin', onFocusIn);
            root.removeEventListener('focusout', onFocusOut);
        };
    }, [root]);

    return setRoot;
}
