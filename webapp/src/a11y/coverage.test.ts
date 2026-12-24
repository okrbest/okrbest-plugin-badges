import fs from 'fs';
import path from 'path';

// Every screen file is drawn by a test that hands its states to the accessibility sweep
// (specs/032-accessibility FR-002). "Drawn" is read from the imports: a screen counts when a
// test that uses the drawing helpers reaches it. A screen a test imports but never opens is
// not caught here.

const SRC = path.join(__dirname, '..');

// NOT_DRAWN are the files no drawing test reaches, each with the reason that is acceptable.
const NOT_DRAWN: Record<string, string> = {
    'components/channel_header_button/index.tsx': 'an icon only; the host draws the button and names it from the registration',
    'components/feedback/register.tsx': 'registers the feedback cards with the host; the cards are drawn',
    'components/recognition_card/register.tsx': 'registers the card with the host; its own test mounts it off the page, CardView is drawn',
    'components/recognition_admin/index.tsx': 'connects the store to AdminView and the tabs, which are drawn',
    'components/recognition_panel/register.tsx': 'registers the panel with the host; draws through Panel',
    'components/recognition_send/register.tsx': 'registers menu entries the host draws',
};

// UPSTREAM screens are not ours to change (the upstream policy).
const UPSTREAM = ['components/rhs/', 'components/user_popover/'];

function walk(dir: string): string[] {
    return fs.readdirSync(path.join(SRC, dir), {withFileTypes: true}).flatMap((e) => {
        const rel = path.posix.join(dir, e.name);
        return e.isDirectory() ? walk(rel) : [rel];
    });
}

function resolve(from: string, spec: string): string | null {
    const base = spec.startsWith('.') ? path.posix.normalize(path.posix.join(path.posix.dirname(from), spec)) : spec;
    for (const candidate of [`${base}.tsx`, `${base}.ts`, `${base}/index.tsx`, `${base}/index.ts`]) {
        if (fs.existsSync(path.join(SRC, candidate))) {
            return candidate;
        }
    }
    return null;
}

function importsOf(file: string): string[] {
    const text = fs.readFileSync(path.join(SRC, file), 'utf8');
    const found: string[] = [];
    for (const m of text.matchAll(/from '([^']+)'/g)) {
        const to = resolve(file, m[1]);
        if (to) {
            found.push(to);
        }
    }
    return found;
}

const isHelper = (f: string) => f.endsWith('test_utils.tsx') || f.endsWith('test_mount.tsx') || f.endsWith('test_fixtures.tsx');

describe('accessibility sweep coverage', () => {
    const all = walk('components');
    const screens = all.filter((f) => f.endsWith('.tsx') && !f.includes('.test.') && !isHelper(f) && !UPSTREAM.some((u) => f.startsWith(u)));
    const drawing = walk('.').filter((f) => f.endsWith('.test.tsx')).filter((f) => {
        const text = fs.readFileSync(path.join(SRC, f), 'utf8');

        // A test draws when it calls a helper that hands the page to the sweep.
        return (/\bmountUI\(/).test(text) || (/[^.\w]render\(/).test(text);
    });

    const reached = new Set<string>();
    const todo = [...drawing];
    while (todo.length > 0) {
        const f = todo.pop()!;
        if (!reached.has(f)) {
            reached.add(f);
            todo.push(...importsOf(f));
        }
    }

    test('there are screens and tests that draw them', () => {
        expect(screens.length).toBeGreaterThan(60);
        expect(drawing.length).toBeGreaterThan(40);
    });

    test('every screen file is reached by a drawing test, or says why not', () => {
        const missing = screens.filter((f) => !reached.has(f) && !NOT_DRAWN[f]);
        expect(missing).toEqual([]);
    });

    test('the exceptions are still needed', () => {
        const stale = Object.keys(NOT_DRAWN).filter((f) => reached.has(f) || !screens.includes(f));
        expect(stale).toEqual([]);
    });
});
