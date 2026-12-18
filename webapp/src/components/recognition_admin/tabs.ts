export type AdminTab = 'settings' | 'values' | 'celebrations' | 'rewards' | 'redemptions' | 'points';

export const ADMIN_TABS: AdminTab[] = ['settings', 'values'];

// adminTabs lists the tabs a person sees: the celebrations tab only for team admins and HR
// managers (specs/016-celebrations/contracts/ui.md §3), the rewards tab only for team admins and
// reward managers, followed by their requests tab (specs/018-reward-redemption/contracts/ui.md §3, §4),
// and the points tab last, only for team admins, also with points off
// (specs/019-audit-adjustment/contracts/ui.md §1).
export function adminTabs(canManageCelebrations: boolean, canManageRewards = false, canManage = false): AdminTab[] {
    const tabs = [...ADMIN_TABS];
    if (canManageCelebrations) {
        tabs.push('celebrations');
    }
    if (canManageRewards) {
        tabs.push('rewards', 'redemptions');
    }
    if (canManage) {
        tabs.push('points');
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
    return tab === 'values' || tab === 'celebrations' || tab === 'rewards' || tab === 'redemptions' || tab === 'points' ? tab : 'settings';
}

// writeTab returns the search string for a tab, keeping other parameters.
export function writeTab(search: string, tab: AdminTab): string {
    const params = new URLSearchParams(search);
    params.set('tab', tab);
    return `?${params.toString()}`;
}
