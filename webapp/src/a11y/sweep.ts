import axe from 'axe-core';

// The accessibility sweep (specs/032-accessibility): the test helpers hand over every screen
// state they draw, and each test file ends by running axe-core over the states it drew. A
// screen test therefore checks its own markup without saying so.

type Store = {states: Map<string, Node[]>; busy: boolean};
const store = globalThis as unknown as {rrA11y?: Store};

function states(): Store {
    if (!store.rrA11y) {
        store.rrA11y = {states: new Map(), busy: false};
    }
    return store.rrA11y;
}

// recordState keeps what is drawn inside the holder (the page body) for the sweep. The same
// markup is checked once. It keeps a copy of the nodes, not their text, so that what only the
// live page knows (a ticked box, a typed value) comes along.
export function recordState(holder: Element) {
    const s = states();
    const html = holder.innerHTML;
    if (s.busy || !html.trim() || s.states.has(html)) {
        return;
    }
    s.states.set(html, Array.from(holder.childNodes).map((n) => n.cloneNode(true)));
}

export function stateCount(): number {
    return states().states.size;
}

// recorded hands out the copies kept, each state in a holder of its own.
export function recorded(): HTMLElement[] {
    return Array.from(states().states.values()).map((nodes) => {
        const box = document.createElement('div');
        box.append(...nodes.map((n) => n.cloneNode(true)));
        return box;
    });
}

// OFF are the rules the sweep cannot judge, each with its reason.
export const OFF: Record<string, string> = {
    'color-contrast': 'jsdom computes no colors; contrast is measured in a browser (accessibility.md)',
    region: 'the states are parts of a page; the host owns the landmarks',
};

// UNSURE are the rules axe answers "cannot tell" for where nothing is laid out. The sweep has a
// check of its own for each; any other rule axe cannot tell about fails the sweep, so that a
// rule is never off without anyone knowing.
export const UNSURE: Record<string, string> = {
    'label-content-name-mismatch': 'axe draws the text to see if it is words; own check: the name holds the words shown',
    'aria-hidden-focus': 'axe needs the layout to know what can take the focus; own check on the markup',
    'duplicate-id-aria': 'axe needs the layout to know which of the two is seen; own check: any repeat counts',
    'form-field-multiple-labels': 'axe needs the layout to know which label is seen; own check: any second label counts',
};

export type Finding = {rule: string; help: string; html: string};

const CONTROLS = 'a[href], button, input, select, textarea, [tabindex]';
const NAMED = 'button, a[href], [role="button"], [role="link"], [role="tab"], [role="menuitem"]';
const words = (text: string) => text.replace(/\s+/g, ' ').trim().toLowerCase();

// shownText is the text a sighted reader gets from the element.
function shownText(el: Element): string {
    const copy = el.cloneNode(true) as Element;
    copy.querySelectorAll('[aria-hidden="true"], [hidden]').forEach((n) => n.remove());
    return words(copy.textContent ?? '');
}

// ownChecks are the sweep's checks for the UNSURE rules.
function ownChecks(box: Element): Finding[] {
    const found: Finding[] = [];
    const add = (rule: string, help: string, el: Element) => found.push({rule, help, html: el.outerHTML.slice(0, 200)});

    for (const el of Array.from(box.querySelectorAll(NAMED))) {
        const name = el.getAttribute('aria-label');
        const shown = shownText(el);
        if (name !== null && shown && !words(name).includes(shown)) {
            add('label-content-name-mismatch', 'The name must hold the words shown', el);
        }
    }
    for (const el of Array.from(box.querySelectorAll<HTMLElement>('[aria-hidden="true"] *'))) {
        if (el.matches(CONTROLS) && el.tabIndex >= 0 && !(el as HTMLButtonElement).disabled && el.getAttribute('type') !== 'hidden') {
            add('aria-hidden-focus', 'A hidden part must hold nothing that takes the focus', el);
        }
    }
    const pointed = new Set<string>();
    for (const el of Array.from(box.querySelectorAll('[aria-labelledby], [aria-describedby], [aria-controls], label[for]'))) {
        for (const attr of ['aria-labelledby', 'aria-describedby', 'aria-controls', 'for']) {
            (el.getAttribute(attr) ?? '').split(/\s+/).filter(Boolean).forEach((id) => pointed.add(id));
        }
    }
    for (const id of Array.from(pointed)) {
        const same = Array.from(box.querySelectorAll('[id]')).filter((el) => el.id === id);
        if (same.length > 1) {
            add('duplicate-id-aria', 'An id that is pointed at must stand once', same[1]);
        }
    }
    for (const el of Array.from(box.querySelectorAll('input, select, textarea'))) {
        const labels = new Set<Element>();
        const around = el.closest('label');
        if (around) {
            labels.add(around);
        }
        if (el.id) {
            Array.from(box.querySelectorAll('label[for]')).filter((l) => l.getAttribute('for') === el.id).forEach((l) => labels.add(l));
        }
        if (labels.size > 1) {
            add('form-field-multiple-labels', 'A field must have one label', el);
        }
    }
    return found;
}

// checkBox runs the rules over one state that is on the page.
async function checkBox(box: Element): Promise<Finding[]> {
    const result = await axe.run(box, {
        rules: Object.fromEntries(Object.keys(OFF).map((id) => [id, {enabled: false}])),
        resultTypes: ['violations', 'incomplete'],
    });
    const found = result.violations.flatMap((v) => v.nodes.map((n) => ({rule: v.id, help: v.help, html: n.html.slice(0, 200)})));
    for (const v of result.incomplete) {
        if (!UNSURE[v.id]) {
            found.push({rule: v.id, help: `axe cannot tell (${v.help}); add a check or list the rule in UNSURE`, html: v.nodes[0]?.html.slice(0, 200) ?? ''});
        }
    }
    return [...found, ...ownChecks(box)];
}

// checkState runs the rules over markup.
export async function checkState(html: string): Promise<Finding[]> {
    const box = document.createElement('div');
    box.innerHTML = html;
    return onPage(box);
}

async function onPage(box: HTMLElement): Promise<Finding[]> {
    const s = states();
    s.busy = true;
    document.body.appendChild(box);
    try {
        return await checkBox(box);
    } finally {
        box.remove();
        s.busy = false;
    }
}

// sweep checks every recorded state and forgets them.
export async function sweep(): Promise<Finding[]> {
    const found: Finding[] = [];
    const seen = new Set<string>();
    for (const box of recorded()) {
        // One at a time: axe refuses to run twice at once.
        // eslint-disable-next-line no-await-in-loop
        for (const f of await onPage(box)) {
            const key = `${f.rule} ${f.html}`;
            if (!seen.has(key)) {
                seen.add(key);
                found.push(f);
            }
        }
    }
    states().states.clear();
    return found;
}
