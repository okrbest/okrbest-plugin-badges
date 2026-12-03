import React from 'react';
import type {IntlShape} from 'react-intl';
import {injectIntl} from 'react-intl';
import {markdown} from 'utils/markdown';

import {systemEmojis} from 'mattermost-redux/actions/emojis';

import RHSScrollbars from './rhs_scrollbars';
import UserRow from './user_row';

import Client from '../../client/api';
import {RHS_STATE_MY, RHS_STATE_OTHER} from '../../constants';
import type {BadgeDetails, BadgeID, Ownership} from '../../types/badges';
import type {RHSState} from '../../types/general';
import BadgeImage from '../utils/badge_image';

import './badge_details.scss';

type Props = {
    intl: IntlShape;
    badgeID: BadgeID | null;
    currentUserID: string;
    actions: {
        setRHSView: (view: RHSState) => void;
        setRHSUser: (user: string | null) => void;
        getCustomEmojiByName: (names: string) => void;
    };
}

type State = {
    loading: boolean;
    badge?: BadgeDetails | null;
}

class BadgeDetailsComponent extends React.PureComponent<Props, State> {
    constructor(props: Props) {
        super(props);

        this.state = {
            loading: true,
        };
    }

    componentDidMount() {
        if (this.props.badgeID === null) {
            return;
        }

        const c = new Client();
        c.getBadgeDetails(this.props.badgeID).then((badge) => {
            this.setState({badge, loading: false});
        });
    }

    componentDidUpdate(prevProps: Props, prevState: State) {
        if (this.state.badge !== prevState.badge && this.state.badge && !systemEmojis.has(this.state.badge.name)) {
            this.props.actions.getCustomEmojiByName(this.state.badge.name);
        }

        if (this.props.badgeID === prevProps.badgeID) {
            return;
        }

        if (this.props.badgeID === null) {
            return;
        }

        const c = new Client();
        c.getBadgeDetails(this.props.badgeID).then((badge) => {
            this.setState({badge, loading: false});
        });
    }

    onRemoveUser = (ownership: Ownership) => {
        if (!this.state.badge) {
            return;
        }
        const c = new Client();
        c.ungrantBadge(this.state.badge.id, ownership.user, ownership.time).then((success) => {
            if (success && this.props.badgeID) {
                c.getBadgeDetails(this.props.badgeID).then((badge) => {
                    this.setState({badge});
                });
            }
        });
    };

    onUserClick = (user: string) => {
        if (user === this.props.currentUserID) {
            this.props.actions.setRHSView(RHS_STATE_MY);
            return;
        }

        this.props.actions.setRHSUser(user);
        this.props.actions.setRHSView(RHS_STATE_OTHER);
    };

    render() {
        const {intl} = this.props;
        const {badge, loading} = this.state;
        if (this.props.badgeID == null) {
            return (<div>{intl.formatMessage({id: 'BadgeDetails.notFound', defaultMessage: 'Badge not found.'})}</div>);
        }

        if (loading) {
            return (<div>{intl.formatMessage({id: 'Common.loading', defaultMessage: 'Loading...'})}</div>);
        }

        if (!badge) {
            return (<div>{intl.formatMessage({id: 'BadgeDetails.notFound', defaultMessage: 'Badge not found.'})}</div>);
        }

        const content = badge.owners.map((ownership) => {
            return (
                <UserRow
                    key={ownership.time}
                    ownership={ownership}
                    onClick={this.onUserClick}
                    {...(badge.can_ungrant && {onRemove: this.onRemoveUser})}
                />
            );
        });
        return (
            <div className='BadgeDetails'>
                <div><b>{intl.formatMessage({id: 'BadgeDetails.title', defaultMessage: 'Badge Details'})}</b></div>
                <div className='badge-info'>
                    <span className='badge-icon'>
                        <BadgeImage
                            badge={badge}
                            size={32}
                        />
                    </span>
                    <div className='badge-text'>
                        <div className='badge-name'>{badge.name}</div>
                        <div className='badge-description'>{markdown(badge.description)}</div>
                        <div className='badge-type'>{intl.formatMessage({id: 'BadgeDetails.type', defaultMessage: 'Type: {typeName}'}, {typeName: badge.type_name})}</div>
                        <div className='created-by'>{intl.formatMessage({id: 'BadgeDetails.createdBy', defaultMessage: 'Created by: {username}'}, {username: badge.created_by_username})}</div>
                    </div>
                </div>
                <div><b>{intl.formatMessage({id: 'BadgeDetails.grantedTo', defaultMessage: 'Granted to:'})}</b></div>
                <RHSScrollbars>{content}</RHSScrollbars>
            </div>
        );
    }
}

export default injectIntl(BadgeDetailsComponent);
