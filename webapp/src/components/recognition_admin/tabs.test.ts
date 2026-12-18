import {adminTabs, readTab} from './tabs';

describe('admin tabs', () => {
    test('members see settings and values', () => {
        expect(adminTabs(false, false)).toEqual(['settings', 'values']);
    });

    test('reward managers also see rewards, after celebrations', () => {
        expect(adminTabs(false, true)).toEqual(['settings', 'values', 'rewards', 'redemptions']);
        expect(adminTabs(true, false)).toEqual(['settings', 'values', 'celebrations']);
    });

    test('reward managers see the requests tab after rewards', () => {
        expect(adminTabs(true, true)).toEqual(['settings', 'values', 'celebrations', 'rewards', 'redemptions']);
    });

    test('team admins see the points tab last, also without the rewards tabs', () => {
        expect(adminTabs(false, false, true)).toEqual(['settings', 'values', 'points']);
        expect(adminTabs(true, true, true)).toEqual(['settings', 'values', 'celebrations', 'rewards', 'redemptions', 'points']);
        expect(adminTabs(true, true, false)).not.toContain('points');
    });

    test('the points tab can be opened from the address', () => {
        expect(readTab('?tab=points')).toBe('points');
    });

    test('the rewards tab can be opened from the address', () => {
        expect(readTab('?tab=rewards')).toBe('rewards');
        expect(readTab('?tab=redemptions')).toBe('redemptions');
        expect(readTab('?tab=other')).toBe('settings');
    });
});
