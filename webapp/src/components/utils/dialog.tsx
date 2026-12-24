import React, {useEffect, useRef} from 'react';
import {Modal as HostModal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {useIntl} from 'react-intl';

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

// keepTabInside turns a Tab that would leave the box into one that goes round inside it. It
// goes by where the focus is in the page, so a control that was turned off while it held the
// focus (a Save button while saving) still counts as the place Tab leaves from.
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

    // The focus is in the dialog, or on the dialog element that holds the box.
    const here = active !== null && active !== document.body && (box.contains(active) || active.contains(box));
    if (!here) {
        e.preventDefault();
        (e.shiftKey ? last : first).focus();
        return;
    }
    const after = list.some((stop) => stop !== active && (active.compareDocumentPosition(stop) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0);
    const before = list.some((stop) => stop !== active && (active.compareDocumentPosition(stop) & Node.DOCUMENT_POSITION_PRECEDING) !== 0);
    if (e.shiftKey && !before) {
        e.preventDefault();
        last.focus();
    } else if (!e.shiftKey && !after) {
        e.preventDefault();
        first.focus();
    }
}

const DIALOGS = '.modal, [role="dialog"]';

// isCovered says another dialog is over this one: a later one of the plugin's, or one of the
// host's. That one looks after its own focus.
function isCovered(box: HTMLElement): boolean {
    const boxes = document.getElementsByClassName(BOX);
    if (boxes[boxes.length - 1] !== box) {
        return true;
    }
    const laidOut = box.getClientRects().length > 0 || Array.from(box.querySelectorAll('*')).some((el) => el.getClientRects().length > 0);
    return Array.from(document.querySelectorAll<HTMLElement>(DIALOGS)).some((other) => {
        if (other.contains(box) || box.contains(other)) {
            return false;
        }

        // Only a dialog that is drawn counts. Without layout (tests) every one does.
        const drawn = !laidOut || other.getClientRects().length > 0;
        return drawn && (box.compareDocumentPosition(other) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
    });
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

            if (!isCovered(el)) {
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

// The close button of the header says "Close" unless it is told otherwise.
const Header = (props: React.ComponentProps<typeof HostModal.Header>) => {
    const intl = useIntl();
    return (
        <HostModal.Header
            closeLabel={intl.formatMessage({id: 'rr.dialog.close', defaultMessage: 'Close'})}
            {...props}
        />
    );
};

export const Modal = Object.assign(Dialog, {
    Header,
    Title: HostModal.Title,
    Body: HostModal.Body,
    Footer: HostModal.Footer,
});
