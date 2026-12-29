// Where the focus goes when what held it is gone (specs/034-a11y-followup FR-001).

const CONTROLS = 'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

// focusInside puts the focus on the first control inside the place, or on the place itself
// when it has none (the place then needs tabindex -1). It says whether the focus moved there.
export function focusInside(place: HTMLElement | null | undefined): boolean {
    if (!place) {
        return false;
    }
    const first = place.querySelector<HTMLElement>(CONTROLS);
    const target = first ?? place;
    target.focus();
    return document.activeElement === target;
}

// focusLost says the focus is nowhere useful: on the page itself, or on something that is no
// longer in the page.
export function focusLost(): boolean {
    const active = document.activeElement;
    return !active || active === document.body || !active.isConnected;
}
