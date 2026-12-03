import React from 'react';
import {useIntl} from 'react-intl';
import {markdown} from 'utils/markdown';

import {Client4} from '@mattermost/client';
import type {UserCustomStatus} from '@mattermost/types/users';

import type {UserBadge} from '../../types/badges';
import BadgeImage from '../utils/badge_image';

import './user_badge_row.scss';

type Props = {
    badge: UserBadge;
    isCurrentUser: boolean;
    onClick: (badge: UserBadge) => void;
    onRemove?: (badge: UserBadge) => void;
}

const UserBadgeRow: React.FC<Props> = ({badge, onClick, isCurrentUser, onRemove}: Props) => {
    const intl = useIntl();
    const time = new Date(badge.time);
    let reason = null;
    if (badge.reason) {
        reason = (<div className='badge-user-reason'>{intl.formatMessage({id: 'UserBadgeRow.reason', defaultMessage: 'Why? {reason}'}, {reason: badge.reason})}</div>);
    }
    let setStatus = null;
    if (isCurrentUser && badge.image_type === 'emoji') {
        setStatus = (
            <div className='user-badge-set-status'>
                <a
                    onClick={() => {
                        const c = new Client4();

                        // Keep the request body unchanged from before the upgrade (no duration field).
                        c.updateCustomStatus({emoji: badge.image, text: badge.name} as UserCustomStatus);
                    }}
                >
                    {intl.formatMessage({id: 'UserBadgeRow.setStatus', defaultMessage: 'Set status to this badge'})}
                </a>
            </div>
        );
    }
    let removeBadge = null;
    if (isCurrentUser && onRemove) {
        removeBadge = (
            <div className='user-badge-remove'>
                <a onClick={() => onRemove(badge)}>
                    {intl.formatMessage({id: 'UserBadgeRow.remove', defaultMessage: 'Remove badge'})}
                </a>
            </div>
        );
    }
    return (
        <div className='UserBadgesRow'>
            <a onClick={() => onClick(badge)}>
                <span className='user-badge-icon'>
                    <BadgeImage
                        badge={badge}
                        size={32}
                    />
                </span>
            </a>
            <div className='user-badge-text'>
                <div className='user-badge-name'>{badge.name}</div>
                <div className='user-badge-description'>{markdown(badge.description)}</div>
                {reason}
                <div className='user-badge-type'>{intl.formatMessage({id: 'UserBadgeRow.type', defaultMessage: 'Type: {typeName}'}, {typeName: badge.type_name})}</div>
                <div className='user-badge-granted-by'>{intl.formatMessage({id: 'UserBadgeRow.grantedBy', defaultMessage: 'Granted by: {username}'}, {username: badge.granted_by_name})}</div>
                <div className='user-badge-granted-at'>{intl.formatMessage({id: 'UserBadgeRow.grantedAt', defaultMessage: 'Granted at: {date}'}, {date: intl.formatDate(time, {year: 'numeric', month: 'long', day: 'numeric'})})}</div>
                {setStatus}
                {removeBadge}
            </div>
        </div>
    );
};

export default UserBadgeRow;
