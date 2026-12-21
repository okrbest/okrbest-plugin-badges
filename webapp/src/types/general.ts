import type {BadgeID} from './badges';

export type RHSState = string;

export type PanelTab = 'all' | 'department' | 'received' | 'sent' | 'awards' | 'points' | 'rewards' | 'badges';

export type PluginState = {
    showRHS: (() => void)| null;
    rhsView: RHSState;
    rhsUser: string | null;
    rhsBadge: BadgeID | null;
    recognitionRefresh: Record<string, number>;
    panelTab: PanelTab;
}
