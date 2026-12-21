import fs from 'fs';
import path from 'path';

import {messages} from './test_utils';

const rrKeys = (catalog: Record<string, string>) => Object.keys(catalog).filter((k) => k.startsWith('rr.')).sort();

// Message ids written as literals in the recognition screens, the menu, the cards and the Settings window.
function usedKeys(): string[] {
    const dir = __dirname;
    const files = fs.readdirSync(dir).
        filter((f) => (/\.tsx?$/).test(f) && !(/\.test\.tsx?$/).test(f)).
        map((f) => path.join(dir, f));
    files.push(path.join(dir, '../../index.tsx'));

    // The send dialog, the cards (016 cheer dialog included) and the Settings window sections.
    for (const other of ['../recognition_send', '../recognition_card', '../celebration_card', '../awards', '../feedback', '../../notifications']) {
        const otherDir = path.join(dir, other);
        files.push(...fs.readdirSync(otherDir).
            filter((f) => (/\.tsx?$/).test(f) && !(/\.test\.tsx?$/).test(f)).
            map((f) => path.join(otherDir, f)));
    }
    const found = new Set<string>();
    for (const file of files) {
        const source = fs.readFileSync(file, 'utf8');
        for (const match of source.matchAll(/(?:id[=:]\s*|\bt\()'(rr\.[a-z0-9_.]+)'/g)) {
            found.add(match[1]);
        }
    }
    return [...found].sort();
}

// The recognition panel's keys (specs/010-recognition-panel/contracts/ui.md "문구 키", and the my
// team tab of specs/012-org-adapter/contracts/ui.md, the points tab of 017 and the rewards tab of
// specs/018-reward-redemption/contracts/ui.md §1).
const panelKeys = ['title', 'open', 'tabs_label', 'tab_all', 'tab_received', 'tab_sent', 'tab_badges', 'compose', 'more', 'loading', 'load_failed', 'retry',
    'empty_all', 'empty_all_hint', 'empty_received', 'empty_received_hint', 'empty_sent', 'empty_sent_hint', 'thank_you', 'unknown_channel', 'list_label',
    'tab_department', 'tab_feedback', 'empty_department_title', 'empty_department_body',
    'tab_points', 'tab_rewards', 'tab_awards'].
    map((k) => `rr.panel.${k}`).sort();

// Any 'rr.panel.*' literal in the panel's code, wherever it is written.
function panelKeysInCode(): string[] {
    const dir = path.join(__dirname, '../recognition_panel');
    const found = new Set<string>();
    for (const f of fs.readdirSync(dir).filter((name) => (/\.tsx?$/).test(name) && !(/\.test\.tsx?$/).test(name))) {
        for (const match of fs.readFileSync(path.join(dir, f), 'utf8').matchAll(/'(rr\.panel\.[a-z0-9_]+)'/g)) {
            found.add(match[1]);
        }
    }
    return [...found].sort();
}

const placeholders = (text: string) => new Set([...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]));

describe('recognition messages', () => {
    const ko = messages('ko');
    const en = messages('en');

    test('Korean and English have the same rr.* keys', () => {
        expect(rrKeys(ko)).toEqual(rrKeys(en));
        expect(rrKeys(ko).length).toBeGreaterThan(0);
    });

    test('every rr.* key used in the code is in both catalogs', () => {
        const used = usedKeys();
        expect(used.length).toBeGreaterThan(20);
        expect(used.filter((k) => !(k in ko))).toEqual([]);
        expect(used.filter((k) => !(k in en))).toEqual([]);
    });

    test('the panel has exactly the keys of its contract, in both catalogs, all used', () => {
        const inCatalog = (catalog: Record<string, string>) => Object.keys(catalog).filter((k) => k.startsWith('rr.panel.')).sort();
        expect(inCatalog(ko)).toEqual(panelKeys);
        expect(inCatalog(en)).toEqual(panelKeys);
        expect(panelKeysInCode()).toEqual(panelKeys);
    });

    test('English uses only placeholders the Korean text also has', () => {
        // Korean adds particle placeholders such as {eul}; English has none of its own.
        const extra = rrKeys(en).filter((k) => [...placeholders(en[k])].some((p) => !placeholders(ko[k]).has(p)));
        expect(extra).toEqual([]);
    });
});
