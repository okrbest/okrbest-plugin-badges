import {moveValue} from './value_order';

describe('moveValue', () => {
    const ids = ['a', 'b', 'c'];

    test('moves a value up or down by one', () => {
        expect(moveValue(ids, 'b', 'up')).toEqual(['b', 'a', 'c']);
        expect(moveValue(ids, 'b', 'down')).toEqual(['a', 'c', 'b']);
        expect(moveValue(ids, 'a', 'down')).toEqual(['b', 'a', 'c']);
        expect(ids).toEqual(['a', 'b', 'c']);
    });

    test('does nothing past either end or for an unknown value', () => {
        expect(moveValue(ids, 'a', 'up')).toBeNull();
        expect(moveValue(ids, 'c', 'down')).toBeNull();
        expect(moveValue(ids, 'x', 'up')).toBeNull();
    });
});
