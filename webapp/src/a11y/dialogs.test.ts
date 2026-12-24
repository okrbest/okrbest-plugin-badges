import fs from 'fs';
import path from 'path';

// Every dialog of the plugin is the shared one that keeps Tab inside
// (components/utils/dialog.tsx, specs/032-accessibility FR-005).
const SRC = path.join(__dirname, '..');
const SHARED = 'components/utils/dialog.tsx';

// Upstream's own screens are not ours to change.
const UPSTREAM = ['components/rhs/', 'components/user_popover/'];

function sources(dir: string): string[] {
    return fs.readdirSync(path.join(SRC, dir), {withFileTypes: true}).flatMap((e) => {
        const rel = path.posix.join(dir, e.name);
        if (e.isDirectory()) {
            return sources(rel);
        }
        return (/\.tsx?$/).test(e.name) && !e.name.includes('.test.') && !UPSTREAM.some((u) => rel.startsWith(u)) ? [rel] : [];
    });
}

test('only the shared dialog takes the host modal', () => {
    const takers = sources('components').filter((f) => (/from 'react-bootstrap'/).test(fs.readFileSync(path.join(SRC, f), 'utf8')));
    expect(takers).toEqual([SHARED]);
});

test('the dialogs use the shared one', () => {
    const users = sources('components').filter((f) => (/import \{Modal\} from 'components\/utils\/dialog'/).test(fs.readFileSync(path.join(SRC, f), 'utf8')));
    expect(users.length).toBeGreaterThanOrEqual(19);
});
