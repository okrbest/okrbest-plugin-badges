import React from 'react';
import type {IntlShape} from 'react-intl';
import {injectIntl} from 'react-intl';

import {systemEmojis} from 'mattermost-redux/actions/emojis';

import AllBadgesRow from './all_badges_row';
import RHSScrollbars from './rhs_scrollbars';

import Client from '../../client/api';
import {IMAGE_TYPE_EMOJI, RHS_STATE_DETAIL} from '../../constants';
import type {BadgeID, AllBadgesBadge} from '../../types/badges';
import type {RHSState} from '../../types/general';

import './all_badges.scss';

type Props = {
    intl: IntlShape;
    actions: {
        setRHSView: (view: RHSState) => void;
        setRHSBadge: (badge: BadgeID | null) => void;
        getCustomEmojisByName: (names: string[]) => void;
    };
}

type State = {
    loading: boolean;
    badges?: AllBadgesBadge[];
}

class AllBadges extends React.PureComponent<Props, State> {
    constructor(props: Props) {
        super(props);

        this.state = {
            loading: true,
        };
    }

    componentDidMount() {
        const c = new Client();
        c.getAllBadges().then((badges) => {
            this.setState({badges, loading: false});
        });
    }

    componentDidUpdate(prevProps: Props, prevState: State) {
        if (this.state.badges !== prevState.badges) {
            const names: string[] = [];
            this.state.badges?.forEach((badge) => {
                if (badge.image_type === IMAGE_TYPE_EMOJI) {
                    names.push(badge.image);
                }
            });
            const toLoad = names.filter((v) => !systemEmojis.has(v));
            this.props.actions.getCustomEmojisByName(toLoad);
        }
    }

    onBadgeClick = (badge: AllBadgesBadge) => {
        this.props.actions.setRHSBadge(badge.id);
        this.props.actions.setRHSView(RHS_STATE_DETAIL);
    };

    render() {
        const {intl} = this.props;

        if (this.state.loading) {
            return (<div className='AllBadges'>{intl.formatMessage({id: 'Common.loading', defaultMessage: 'Loading...'})}</div>);
        }

        if (!this.state.badges || this.state.badges.length === 0) {
            return (<div className='AllBadges'>{intl.formatMessage({id: 'AllBadges.noBadges', defaultMessage: 'No badges yet.'})}</div>);
        }

        const content = this.state.badges.map((badge) => {
            return (
                <AllBadgesRow
                    key={badge.id}
                    badge={badge}
                    onClick={this.onBadgeClick}
                />
            );
        });
        return (
            <div className='AllBadges'>
                <div><b>{intl.formatMessage({id: 'AllBadges.title', defaultMessage: 'All badges'})}</b></div>
                <RHSScrollbars>{content}</RHSScrollbars>
            </div>
        );
    }
}

export default injectIntl(AllBadges);
