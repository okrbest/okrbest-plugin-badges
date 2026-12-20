import React from 'react';
import {FormattedMessage} from 'react-intl';
import {navigateTo} from 'utils/history';

import {sitePath} from '../recognition_panel/panel_item';

// CardLink goes to a recognition's card without reloading the app. A click with a modifier key
// stays the browser's.
const CardLink = ({link}: {link: string}) => (
    <a
        href={link}
        onClick={(ev) => {
            if (ev.button !== 0 || ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey) {
                return;
            }
            ev.preventDefault();
            navigateTo(sitePath(link, ''));
        }}
    >
        <FormattedMessage
            id='rr.points_admin.view_card'
            defaultMessage='View card'
        />
    </a>
);

export default CardLink;
