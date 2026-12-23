export type AdminTab = 'settings' | 'values' | 'celebrations' | 'awards' | 'rewards' | 'redemptions' | 'settlement' | 'points' | 'analytics';

export const ADMIN_TABS: AdminTab[] = ['settings', 'values'];

// adminTabs lists the tabs a person sees: the celebrations tab only for team admins and HR
// managers (specs/016-celebrations/contracts/ui.md §3), the rewards tab only for team admins and
// reward managers, followed by their requests tab (specs/018-reward-redemption/contracts/ui.md §3, §4),
// then the settlement tab for team admins and settlement managers
// (specs/020-krw-settlement/contracts/ui.md §1), and the points tab last, only for team admins.
// The awards tab follows celebrations, only for team admins (specs/023-award-programs/contracts/ui.md §1).
// The last two are there also with points off (specs/019-audit-adjustment/contracts/ui.md §1).
// The analytics tab closes the list, for team admins (specs/026-admin-analytics/contracts/ui.md §1).
export function adminTabs(canManageCelebrations: boolean, canManageRewards = false, canManage = false, canViewSettlement = false, canManageAwards = false, canViewAnalytics = false): AdminTab[] {
    const tabs = [...ADMIN_TABS];
    if (canManageCelebrations) {
        tabs.push('celebrations');
    }
    if (canManageAwards) {
        tabs.push('awards');
    }
    if (canManageRewards) {
        tabs.push('rewards', 'redemptions');
    }
    if (canViewSettlement) {
        tabs.push('settlement');
    }
    if (canManage) {
        tabs.push('points');
    }
    if (canViewAnalytics) {
        tabs.push('analytics');
    }
    return tabs;
}

// shownTab is the tab to show: the one asked for when the person sees it, otherwise settings.
export function shownTab(tab: AdminTab, tabs: AdminTab[]): AdminTab {
    return tabs.includes(tab) ? tab : 'settings';
}

// readTab returns the tab named in a location search string, or settings.
export function readTab(search: string): AdminTab {
    const tab = new URLSearchParams(search).get('tab');
    return tab === 'values' || tab === 'celebrations' || tab === 'awards' || tab === 'rewards' || tab === 'redemptions' || tab === 'settlement' || tab === 'points' || tab === 'analytics' ? tab : 'settings';
}

// writeTab returns the search string for a tab, keeping other parameters.
export function writeTab(search: string, tab: AdminTab): string {
    const params = new URLSearchParams(search);
    params.set('tab', tab);
    return `?${params.toString()}`;
}

// canViewAnalytics says whether the analytics tab is shown: the server says for team admins and
// leaders; an older server does not say, and then team admins see it (specs/027-leader-analytics).
export function canViewAnalytics(settings: {can_manage: boolean; can_view_analytics?: boolean} | null | undefined): boolean {
    return Boolean(settings && (settings.can_view_analytics ?? settings.can_manage));
}
