import {adminTabs, readTab} from './tabs';

describe('admin tabs', () => {
    test('members see settings and values', () => {
        expect(adminTabs(false, false)).toEqual(['settings', 'values']);
    });

    test('reward managers also see rewards, after celebrations', () => {
        expect(adminTabs(false, true)).toEqual(['settings', 'values', 'rewards']);
        expect(adminTabs(true, true)).toEqual(['settings', 'values', 'celebrations', 'rewards']);
        expect(adminTabs(true, false)).toEqual(['settings', 'values', 'celebrations']);
    });

    test('the rewards tab can be opened from the address', () => {
        expect(readTab('?tab=rewards')).toBe('rewards');
        expect(readTab('?tab=other')).toBe('settings');
    });
});
