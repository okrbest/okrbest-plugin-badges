import React, {useEffect, useRef} from 'react';
import {Modal as HostModal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins

// The plugin's dialogs. They are the host's modal, which moves the focus in when it opens and
// back to the opener when it closes, but lets Tab walk out to the page behind it. This one
// keeps Tab inside (OKR.BEST DESIGN.md 9.2, specs/032-accessibility FR-005).

const BOX = 'RecognitionDialog';
const CONTROLS = 'a[href], button, input, select, textarea, [tabindex]';

// stops are the places Tab stops at inside the box, in order.
function stops(box: HTMLElement): HTMLElement[] {
    const all = Array.from(box.querySelectorAll<HTMLElement>(CONTROLS)).filter((el) => {
        if (el.tabIndex < 0 || (el as HTMLButtonElement).disabled || el.getAttribute('type') === 'hidden') {
            return false;
        }
        if (el instanceof HTMLInputElement && el.type === 'radio' && el.name && !el.checked) {
            // A radio group is one stop: the chosen one, or each when none is chosen.
            return !Array.from(box.querySelectorAll<HTMLInputElement>('input[type="radio"]')).some((r) => r.name === el.name && r.checked);
        }
        return !el.closest('[hidden], [aria-hidden="true"]');
    });

    // Leave out what is not drawn. Where nothing has a box (no layout, as in tests) keep all.
    const drawn = all.filter((el) => el.getClientRects().length > 0);
    return drawn.length > 0 ? drawn : all;
}

type TabKey = Pick<KeyboardEvent, 'key' | 'shiftKey' | 'preventDefault'>;

// keepTabInside turns a Tab that would leave the box into one that goes round inside it.
export function keepTabInside(box: HTMLElement, e: TabKey) {
    if (e.key !== 'Tab') {
        return;
    }
    const list = stops(box);
    if (list.length === 0) {
        e.preventDefault();
        return;
    }
    const first = list[0];
    const last = list[list.length - 1];
    const active = document.activeElement;
    const inside = active !== null && box.contains(active);

    if (e.shiftKey && (!inside || active === first)) {
        e.preventDefault();
        last.focus();
    } else if (!e.shiftKey && ((!inside && !isAround(box, active)) || active === last)) {
        e.preventDefault();
        first.focus();
    }
}

// isAround says the focus is on the dialog element itself, which holds the box: Tab from there
// goes to the first control on its own.
function isAround(box: HTMLElement, active: Element | null): boolean {
    return active !== null && active !== document.body && active.contains(box);
}

type Props = React.ComponentProps<typeof HostModal>;

const Dialog = ({children, ...rest}: Props) => {
    const box = useRef<HTMLDivElement>(null);
    const show = Boolean(rest.show);

    useEffect(() => {
        if (!show) {
            return undefined;
        }
        const onKey = (e: KeyboardEvent) => {
            const el = box.current;
            if (!el) {
                return;
            }

            // A dialog opened over this one is later in the page: it alone keeps the focus.
            const open = document.getElementsByClassName(BOX);
            if (open[open.length - 1] === el) {
                keepTabInside(el, e);
            }
        };
        document.addEventListener('keydown', onKey, true);
        return () => document.removeEventListener('keydown', onKey, true);
    }, [show]);

    return (
        <HostModal {...rest}>
            <div
                ref={box}
                className={BOX}
                style={{display: 'contents'}}
            >
                {children}
            </div>
        </HostModal>
    );
};

export const Modal = Object.assign(Dialog, {
    Header: HostModal.Header,
    Title: HostModal.Title,
    Body: HostModal.Body,
    Footer: HostModal.Footer,
});
