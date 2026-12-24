import axe from 'axe-core';

// The accessibility sweep (specs/032-accessibility): the test helpers hand over every screen
// state they draw, and each test file ends by running axe-core over the states it drew. A
// screen test therefore checks its own markup without saying so.

type Store = {states: Set<string>};
const store = globalThis as unknown as {rrA11y?: Store};

function states(): Set<string> {
    if (!store.rrA11y) {
        store.rrA11y = {states: new Set()};
    }
    return store.rrA11y.states;
}

// recordState keeps a drawn state for the sweep. The same markup is checked once.
export function recordState(html: string) {
    if (html.trim()) {
        states().add(html);
    }
}

export function stateCount(): number {
    return states().size;
}

// OFF are the rules the sweep cannot judge, each with its reason.
export const OFF: Record<string, string> = {
    'color-contrast': 'jsdom computes no colors; contrast is measured in a browser (accessibility.md)',
    region: 'the states are parts of a page; the host owns the landmarks',
};

export type Finding = {rule: string; help: string; html: string};

// checkState runs the rules over one state.
export async function checkState(html: string): Promise<Finding[]> {
    const box = document.createElement('div');
    box.innerHTML = html;
    document.body.appendChild(box);
    try {
        const result = await axe.run(box, {
            rules: Object.fromEntries(Object.keys(OFF).map((id) => [id, {enabled: false}])),
            resultTypes: ['violations'],
        });
        return result.violations.flatMap((v) => v.nodes.map((n) => ({rule: v.id, help: v.help, html: n.html.slice(0, 200)})));
    } finally {
        box.remove();
    }
}

// sweep checks every recorded state and forgets them.
export async function sweep(): Promise<Finding[]> {
    const found: Finding[] = [];
    const seen = new Set<string>();
    for (const html of Array.from(states())) {
        // One at a time: axe refuses to run twice at once.
        // eslint-disable-next-line no-await-in-loop
        for (const f of await checkState(html)) {
            const key = `${f.rule} ${f.html}`;
            if (!seen.has(key)) {
                seen.add(key);
                found.push(f);
            }
        }
    }
    states().clear();
    return found;
}
