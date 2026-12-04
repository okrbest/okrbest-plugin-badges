import React from 'react';
import {useIntl} from 'react-intl';
import {useSelector} from 'react-redux';

import type {GlobalState} from '@mattermost/types/store';
import type {UserProfile} from '@mattermost/types/users';

import {getUser} from 'mattermost-redux/selectors/entities/users';

import type {Ownership} from '../../types/badges';

import './user_row.scss';
type Props = {
    ownership: Ownership;
    onClick: (user: string) => void;
    onRemove?: (ownership: Ownership) => void;
}

const UserBadgeRow: React.FC<Props> = ({ownership, onClick, onRemove}: Props) => {
    const intl = useIntl();
    const user = useSelector<GlobalState, UserProfile>((state) => getUser(state, ownership.user));
    const grantedBy = useSelector<GlobalState, UserProfile>((state) => getUser(state, ownership.granted_by));

    if (!user) {
        return null;
    }

    let grantedByName = intl.formatMessage({id: 'UserRow.unknownUser', defaultMessage: 'unknown'});
    if (grantedBy) {
        grantedByName = '@' + grantedBy.username;
    }

    const time = new Date(ownership.time);
    return (
        <div className='UserRow'>
            <div className='badge-user-username'><a onClick={() => onClick(ownership.user)}>{`@${user.username}`}</a></div>
            <div className='badge-user-granted-by'>{intl.formatMessage({id: 'UserRow.grantedBy', defaultMessage: 'Granted by: {username}'}, {username: grantedByName})}</div>
            <div className='badge-user-granted-at'>{intl.formatMessage({id: 'UserRow.grantedAt', defaultMessage: 'Granted at: {date}'}, {date: intl.formatDate(time, {year: 'numeric', month: 'long', day: 'numeric'})})}</div>
            {ownership.reason && (
                <div className='badge-user-reason'>{intl.formatMessage({id: 'UserRow.reason', defaultMessage: 'Reason: {reason}'}, {reason: ownership.reason})}</div>
            )}
            {onRemove && (
                <div className='badge-user-remove'>
                    <a onClick={() => onRemove(ownership)}>
                        {intl.formatMessage({id: 'UserRow.remove', defaultMessage: 'Remove'})}
                    </a>
                </div>
            )}
        </div>
    );
};

export default UserBadgeRow;
