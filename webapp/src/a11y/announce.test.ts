import fs from 'fs';
import path from 'path';

// A read that failed is said aloud, not only shown: the message sits in an alert
// (specs/032-accessibility US2, research C7). Read from the source: the tests of each screen
// do not all draw its failure.
const SRC = path.join(__dirname, '..');
const UPSTREAM = ['components/rhs/', 'components/user_popover/'];

function sources(dir: string): string[] {
    return fs.readdirSync(path.join(SRC, dir), {withFileTypes: true}).flatMap((e) => {
        const rel = path.posix.join(dir, e.name);
        if (e.isDirectory()) {
            return sources(rel);
        }
        return e.name.endsWith('.tsx') && !e.name.includes('.test.') && !UPSTREAM.some((u) => rel.startsWith(u)) ? [rel] : [];
    });
}

// HANDED_ON are the failure messages that are handed on as text; where they are shown is
// named, and that place is an alert.
const HANDED_ON: Record<string, string> = {
    'components/feedback/answer_dialog.tsx rr.feedback.answer.load_failed': 'shown by the dialog in its role="alert" paragraph',
    'components/recognition_admin/departed_section.tsx rr.points_admin.load_failed': 'shown by the dialog in its role="alert" paragraph',
};

test('every message of a failed read is in an alert', () => {
    const found = sources('components').flatMap((file) => {
        const lines = fs.readFileSync(path.join(SRC, file), 'utf8').split('\n');
        return lines.flatMap((line, i) => {
            const m = line.match(/id(?:=|: )'(rr\.[a-z_.]*load_(?:error|failed))'/);
            if (!m) {
                return [];
            }

            // The element that holds the message opens within the few lines before it.
            const before = lines.slice(Math.max(0, i - 6), i + 1).join('\n');
            const said = Boolean(HANDED_ON[`${file} ${m[1]}`]) || (/role='alert'/).test(before);
            return [{where: `${file}:${i + 1} ${m[1]}`, said}];
        });
    });
    const seen = found.length;
    const bare = found.filter((f) => !f.said).map((f) => f.where);
    expect(seen).toBeGreaterThanOrEqual(19);
    expect(bare).toEqual([]);
});
