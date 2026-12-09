import React from 'react';
import {useIntl} from 'react-intl';

import type {UserProfile} from '@mattermost/types/users';

import {isGuest, userCommand} from './commands';
import type {RunCommand} from './commands';

type Props = {
    user: UserProfile;
    currentUser: UserProfile | undefined | null;
    hide?: () => void;
    run: RunCommand;
};

function displayName(user: UserProfile): string {
    const fullName = `${user.first_name || ''} ${user.last_name || ''}`.trim();
    return user.nickname || fullName || user.username;
}

// ProfileButton is the "Recognize" action of a colleague's profile popover
// (specs/008-recognition-send/contracts/ui.md).
export function ProfileButton({user, currentUser, hide, run}: Props) {
    const intl = useIntl();
    if (!currentUser || isGuest(currentUser) || user.id === currentUser.id || user.is_bot || isGuest(user)) {
        return null;
    }
    const onClick = () => {
        hide?.();
        run(userCommand(user.username));
    };
    return (
        <button
            type='button'
            className='btn btn-tertiary btn-sm'
            aria-label={intl.formatMessage({id: 'rr.send.profile_button_label', defaultMessage: 'Recognize {name}'}, {name: displayName(user)})}
            onClick={onClick}
        >
            <i
                className='icon icon-star-outline'
                aria-hidden='true'
            />
            {intl.formatMessage({id: 'rr.send.profile_button', defaultMessage: 'Recognize'})}
        </button>
    );
}
