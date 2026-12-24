import fs from 'fs';
import path from 'path';

// Every class the setup screen uses has a rule, and the rule is under .RecognitionAdmin. A rule
// appended under another block compiles to another class name and the screen shows unstyled:
// that happened once, and the tests that render the screen did not notice (specs/031-onboarding).
describe('setup screen styles', () => {
    const source = fs.readFileSync(path.join(__dirname, 'setup_wizard.tsx'), 'utf8');
    const scss = fs.readFileSync(path.join(__dirname, 'recognition_admin.scss'), 'utf8').split('\n');

    // rootOf is the top-level selector the line is nested under.
    const rootOf = (line: number) => {
        for (let i = line; i >= 0; i--) {
            if ((/^[.#@a-zA-Z]/).test(scss[i])) {
                return scss[i].replace(/\s*\{\s*$/, '');
            }
        }
        return '';
    };

    const used = [...new Set([...source.matchAll(/RecognitionAdmin__(setup[A-Za-z]*)/g)].map((m) => m[1]))].sort();

    test('the screen uses setup classes', () => {
        expect(used.length).toBeGreaterThan(10);
    });

    test.each(used)('.RecognitionAdmin__%s has a rule under .RecognitionAdmin', (name) => {
        const lines = scss.map((text, i) => ((new RegExp(`&__${name}\\b`)).test(text) ? i : -1)).filter((i) => i >= 0);
        expect(lines.length).toBeGreaterThan(0);
        expect([...new Set(lines.map(rootOf))]).toEqual(['.RecognitionAdmin']);
    });
});
