import React from 'react';

import type {AdminPointEntry} from 'types/recognition';

import PointEntryRow, {entryNames} from './point_entry_row';
import {render} from './test_utils';

// An award bonus line in the points admin tab (specs/024-award-voting/contracts/ui.md §8).

const bonus: AdminPointEntry = {
    id: 'l1',
    kind: 'award_bonus',
    delta: 50,
    actor_id: null,
    recognition_id: null,
    permalink: null,
    private: false,
    award_name: '이달의 동료',
    created_at: Date.UTC(2027, 0, 14, 0, 0),
};

describe('point entry row', () => {
    test('an award bonus names the award and no one', () => {
        const html = render(
            <ul>
                <PointEntryRow
                    entry={bonus}
                    nameFor={(id) => (id ? '하준' : '알 수 없는 사용자')}
                />
            </ul>,
        );
        expect(html).toContain('<span>시상 보너스 · 이달의 동료</span>');
        expect(html).toContain('+50P');
        expect(html).not.toContain('하준');
        expect(html).not.toContain('알 수 없는');
        expect(entryNames([{...bonus, actor_id: 'a1'}])).toEqual([]);
    });
});
