import fs from 'fs';
import path from 'path';

import {checkScss} from './design_rules';

// Every plugin stylesheet keeps to the OKR.BEST design (spec-docs/design.md).
const SRC = path.resolve(__dirname, '..');

// The original Badges stylesheets stay untouched for upstream syncs;
// styles/okrbest_overrides.scss brings their screens to the design instead.
// Nothing else may be left out.
const ORIGINAL_BADGE_STYLES = [
    'components/rhs/all_badges.scss',
    'components/rhs/all_badges_row.scss',
    'components/rhs/badge_details.scss',
    'components/rhs/user_badge_row.scss',
    'components/rhs/user_badges.scss',
    'components/rhs/user_row.scss',
    'components/user_popover/badge_list.scss',
];

function stylesheets(dir: string): string[] {
    return fs.readdirSync(dir, {withFileTypes: true}).flatMap((entry) => {
        const full = path.join(dir, entry.name);
        if (entry.isDirectory()) {
            return stylesheets(full);
        }
        return entry.name.endsWith('.scss') ? [full] : [];
    });
}

describe('plugin stylesheets', () => {
    test('the left-out list names only files that exist', () => {
        const missing = ORIGINAL_BADGE_STYLES.filter((file) => !fs.existsSync(path.join(SRC, file)));
        expect(missing).toEqual([]);
    });

    // Jest stubs stylesheets, so only the source shows that the left-out screens still get their finish.
    test('the override layer is loaded by the plugin bundle', () => {
        const register = fs.readFileSync(path.join(SRC, 'components/recognition_panel/register.tsx'), 'utf8');
        expect(register).toMatch(/^import 'styles\/okrbest_overrides\.scss';$/m);
    });

    test('keep to the design rules', () => {
        const files = stylesheets(SRC).
            map((full) => path.relative(SRC, full).split(path.sep).join('/')).
            filter((file) => !ORIGINAL_BADGE_STYLES.includes(file));
        expect(files.length).toBeGreaterThan(0);

        const report = files.
            flatMap((file) => checkScss(fs.readFileSync(path.join(SRC, file), 'utf8'), file)).
            map((v) => `${v.file}:${v.line} ${v.rule} ${v.text}`);
        expect(report).toEqual([]);
    });
});
