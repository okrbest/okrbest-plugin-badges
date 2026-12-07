export type AdminTab = 'settings' | 'values';

export const ADMIN_TABS: AdminTab[] = ['settings', 'values'];

// readTab returns the tab named in a location search string, or settings.
export function readTab(search: string): AdminTab {
    const tab = new URLSearchParams(search).get('tab');
    return tab === 'values' ? 'values' : 'settings';
}

// writeTab returns the search string for a tab, keeping other parameters.
export function writeTab(search: string, tab: AdminTab): string {
    const params = new URLSearchParams(search);
    params.set('tab', tab);
    return `?${params.toString()}`;
}
