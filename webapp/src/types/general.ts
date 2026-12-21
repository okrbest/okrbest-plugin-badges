import type {BadgeID} from './badges';

export type RHSState = string;

export type PanelTab = 'all' | 'department' | 'received' | 'sent' | 'feedback' | 'awards' | 'points' | 'rewards' | 'badges';

export type PluginState = {
    showRHS: (() => void)| null;
    rhsView: RHSState;
    rhsUser: string | null;
    rhsBadge: BadgeID | null;
    recognitionRefresh: Record<string, number>;
    panelTab: PanelTab;
    pendingFeedback: PendingFeedback | null;
}

// PendingFeedback is what the feedback tab opens once it shows: a request to answer from a DM
// card, or a new request from a post's menu (specs/025-peer-feedback/research.md R12).
export type PendingFeedback =
    | {kind: 'answer'; requestId: string; teamId?: string}
    | {kind: 'request'; sourcePostId?: string; sourcePreview?: string}
    | {kind: 'give'}
    | {kind: 'publish'; feedbackId: string};
