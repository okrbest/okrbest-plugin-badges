import {change, crossRate, horizontalRate, rate, unitOptions, unknownRate} from './analytics_format';

// Rates and changes of the analytics tab (specs/026-admin-analytics/contracts/ui.md §3).

describe('analytics format', () => {
    test('a rate is missing, not zero, when there is nothing to divide by', () => {
        expect(rate(30, 42)).toBeCloseTo(0.714, 3);
        expect(rate(0, 42)).toBe(0);
        expect(rate(0, 0)).toBeNull();
    });

    test('the horizontal rate leaves unknown relations out and reports them apart', () => {
        const relations = {up: 2, down: 2, peer: 6, unknown: 5};
        expect(horizontalRate(relations)).toBeCloseTo(0.8);
        expect(unknownRate(relations)).toBeCloseTo(1 / 3);
        expect(horizontalRate({up: 0, down: 0, peer: 0, unknown: 4})).toBeNull();
        expect(unknownRate({up: 0, down: 0, peer: 0, unknown: 0})).toBeNull();
        expect(horizontalRate(undefined)).toBeNull();
    });

    test('the cross-unit rate counts pairs whose two units are known', () => {
        expect(crossRate({same: 6, cross: 2, unknown: 2})).toBeCloseTo(0.25);
        expect(crossRate({same: 0, cross: 0, unknown: 9})).toBeNull();
        expect(crossRate(undefined)).toBeNull();
    });

    test('a change of rates is in whole percentage points of the rounded rates', () => {
        expect(change(0.714, 0.524, 'points')).toEqual({direction: 'up', amount: 19});
        expect(change(0.5, 0.75, 'points')).toEqual({direction: 'down', amount: 25});
        expect(change(0.501, 0.499, 'points')).toEqual({direction: 'same', amount: 0});
        expect(change(null, 0.5, 'points')).toBeNull();
        expect(change(0.5, null, 'points')).toBeNull();
    });

    test('a change of counts is their difference', () => {
        expect(change(120, 90, 'count')).toEqual({direction: 'up', amount: 30});
        expect(change(3, 10, 'count')).toEqual({direction: 'down', amount: 7});
        expect(change(4, 4, 'count')).toEqual({direction: 'same', amount: 0});
    });

    test('units are listed as a tree, by name, with their depth', () => {
        const units = [
            {id: 'design', name: '디자인팀', parent_id: 'hq'},
            {id: 'sales', name: '영업팀', parent_id: ''},
            {id: 'hq', name: '본부', parent_id: ''},
            {id: 'dev', name: '개발팀', parent_id: 'hq'},
            {id: 'fe', name: '프론트', parent_id: 'dev'},
            {id: 'orphan', name: '가', parent_id: 'closed'},
        ];
        expect(unitOptions(units)).toEqual([
            {id: 'orphan', name: '가', depth: 0},
            {id: 'hq', name: '본부', depth: 0},
            {id: 'dev', name: '개발팀', depth: 1},
            {id: 'fe', name: '프론트', depth: 2},
            {id: 'design', name: '디자인팀', depth: 1},
            {id: 'sales', name: '영업팀', depth: 0},
        ]);
        expect(unitOptions([{id: 'a', name: 'A', parent_id: 'b'}, {id: 'b', name: 'B', parent_id: 'a'}]).map((u) => u.id).sort()).toEqual(['a', 'b']);
    });
});
