// Where the focus goes when what held it is gone (specs/034-a11y-followup FR-001).

const OFF = ':not([disabled]):not([tabindex="-1"])';
const CONTROLS = ['a[href]', 'button', 'input:not([type="hidden"])', 'select', 'textarea', '[tabindex]'].map((c) => c + OFF).join(', ');

// focusInside puts the focus on the first control inside the place, or on the place itself
// when it has none (the place then needs tabindex -1). It says whether the focus moved there.
export function focusInside(place: HTMLElement | null | undefined): boolean {
    if (!place) {
        return false;
    }
    const first = place.querySelector<HTMLElement>(CONTROLS);
    const target = first ?? place;

    // Without scrolling: the focus goes back near where the reader was, and the page stays.
    target.focus({preventScroll: true});
    return document.activeElement === target;
}

// focusLost says the focus is nowhere useful: on the page itself, or on something that is no
// longer in the page.
export function focusLost(): boolean {
    const active = document.activeElement;
    return !active || active === document.body || !active.isConnected;
}
