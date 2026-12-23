import {adminTabs, canViewAnalytics, readTab} from './tabs';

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

    test('people who read the settlement see it after the requests and before points', () => {
        expect(adminTabs(false, false, false, true)).toEqual(['settings', 'values', 'settlement']);
        expect(adminTabs(true, true, true, true)).toEqual(['settings', 'values', 'celebrations', 'rewards', 'redemptions', 'settlement', 'points']);
        expect(adminTabs(true, true, true)).not.toContain('settlement');
        expect(readTab('?tab=settlement')).toBe('settlement');
    });

    test('team admins see awards after celebrations', () => {
        expect(adminTabs(true, true, true, true, true)).toEqual(['settings', 'values', 'celebrations', 'awards', 'rewards', 'redemptions', 'settlement', 'points']);
        expect(adminTabs(true, true, true, true)).not.toContain('awards');
        expect(readTab('?tab=awards')).toBe('awards');
    });
});

// The analytics tab comes last, for team admins (specs/026-admin-analytics/contracts/ui.md §1).
describe('analytics tab in the list', () => {
    test('is there only for people who can see analytics', () => {
        expect(adminTabs(true, true, true, true, true, true)).toEqual(['settings', 'values', 'celebrations', 'awards', 'rewards', 'redemptions', 'settlement', 'points', 'analytics']);
        expect(adminTabs(false, false, false, false, false, true)).toEqual(['settings', 'values', 'analytics']);
        expect(adminTabs(true, true, true, true, true)).not.toContain('analytics');
        expect(readTab('?tab=analytics')).toBe('analytics');
    });
});

// Leaders see the analytics tab too; an older server does not say, and then team admins do
// (specs/027-leader-analytics/contracts/ui.md).
describe('who sees the analytics tab', () => {
    test('follows can_view_analytics, or can_manage when the server does not say', () => {
        expect(canViewAnalytics({can_manage: false, can_view_analytics: true})).toBe(true);
        expect(canViewAnalytics({can_manage: true, can_view_analytics: false})).toBe(false);
        expect(canViewAnalytics({can_manage: true})).toBe(true);
        expect(canViewAnalytics({can_manage: false})).toBe(false);
        expect(canViewAnalytics(null)).toBe(false);
    });
});
