import fs from 'fs';
import path from 'path';

import {compile, hiddenFocus, motionLeftOn, readCss} from './style_rules';

const SRC = path.join(__dirname, '..');

// The original Badges stylesheets are upstream's; the override layer is ours.
const UPSTREAM = ['components/rhs/', 'components/user_popover/'];

// NO_OUTLINE are the only places that take the focus outline away: places the program moves
// the focus to so that reading goes on from there. None of them can be pressed. The tab panel
// is also a Tab stop, and shows its :focus-visible outline then; the others have tabindex -1.
const NO_OUTLINE: Record<string, string> = {
    '.RecognitionAdmin__panel:focus': 'the tab panel, focused after a tab is chosen',
    '.RedemptionsTab h2:focus': 'the heading of the request list, focused after it is filtered',
    '.RecognitionAdmin__setupQuestion:focus': 'the question of a setup step, focused when the step changes',
    '.AwardsTab:focus': 'the body of the awards tab in the panel, focused when a round opens',
};

function stylesheets(dir: string): string[] {
    return fs.readdirSync(path.join(SRC, dir), {withFileTypes: true}).flatMap((e) => {
        const rel = path.posix.join(dir, e.name);
        if (e.isDirectory()) {
            return stylesheets(rel);
        }
        return e.name.endsWith('.scss') ? [rel] : [];
    });
}

describe('style rules for motion and focus', () => {
    test('read compiled CSS, media blocks included', () => {
        const rules = readCss('.a, .b:hover { transition: opacity 0.1s; } @media (prefers-reduced-motion: reduce) { .a { transition: none; } } @keyframes x { from { opacity: 0; } }');
        expect(rules).toEqual([
            {selector: '.a', media: '', declarations: {transition: 'opacity 0.1s'}},
            {selector: '.b:hover', media: '', declarations: {transition: 'opacity 0.1s'}},
            {selector: '.a', media: '(prefers-reduced-motion: reduce)', declarations: {transition: 'none'}},
        ]);
        expect(motionLeftOn(rules)).toEqual(['.b:hover transition']);
    });

    test('see through nesting', () => {
        const rules = compile('.X { &__y { animation: spin 1s; &:focus { outline: none; } } @media (prefers-reduced-motion: reduce) { &__y { animation: none; } } }');
        expect(motionLeftOn(rules)).toEqual([]);
        expect(hiddenFocus(rules)).toEqual(['.X__y:focus']);
    });
});

describe('plugin stylesheets', () => {
    const files = stylesheets('.').filter((f) => !UPSTREAM.some((u) => f.startsWith(u)));
    const rules = files.flatMap((f) => compile(fs.readFileSync(path.join(SRC, f), 'utf8')));

    test('are found', () => {
        expect(files.length).toBeGreaterThanOrEqual(7);
        expect(rules.length).toBeGreaterThan(500);
    });

    // DESIGN.md 9.1: motion is reduced or turned off on request.
    test('still every transition and animation when less motion is asked for', () => {
        expect(motionLeftOn(rules)).toEqual([]);
    });

    // DESIGN.md 9.2: a control always shows where the keyboard focus is.
    test('take the focus outline away only where the program puts the focus', () => {
        const hidden = hiddenFocus(rules);
        expect(hidden.filter((s) => !NO_OUTLINE[s])).toEqual([]);
        expect(Object.keys(NO_OUTLINE).filter((s) => !hidden.includes(s))).toEqual([]);
    });

    // DESIGN.md 9.1: a pointer target is at least 24px. These two links stand alone (not in a
    // sentence) and measured 18px and 16px tall in the browser (research.md B1, B2). This
    // keeps those two fixed; a new small target shows only when measured in a browser.
    test('give the standalone links a 24px target', () => {
        for (const selector of ['.RecognitionAdmin__back', 'a.RecognitionPanel__where']) {
            const own = rules.filter((r) => r.selector === selector && r.media === '');
            expect([selector, own.some((r) => r.declarations['min-height'] === 'var(--okr-target-s, 24px)')]).toEqual([selector, true]);
        }
    });
});
