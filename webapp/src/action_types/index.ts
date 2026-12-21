// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {id as pluginId} from '../manifest';

export default {
    RECEIVED_SHOW_RHS_ACTION: pluginId + '_received_rhs_action',
    RECEIVED_RHS_VIEW: pluginId + '_received_rhs_view',
    RECEIVED_RHS_USER: pluginId + '_received_rhs_user',
    RECEIVED_RHS_BADGE: pluginId + '_received_rhs_badge',
    RECOGNITION_CHANGED: pluginId + '_recognition_changed',
    PANEL_TAB_SELECTED: pluginId + '_panel_tab_selected',
    FEEDBACK_OPENED: pluginId + '_feedback_opened',
    FEEDBACK_PENDING_CLEARED: pluginId + '_feedback_pending_cleared',
};
