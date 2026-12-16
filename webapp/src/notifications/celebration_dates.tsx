import Client from 'client/api';
import React, {useEffect, useState} from 'react';
import {useIntl} from 'react-intl';
import {useSelector} from 'react-redux';

import {getCurrentTeamId} from 'mattermost-redux/selectors/entities/teams';

import type {CelebrationDates} from 'types/recognition';

import IntlProviderWrapper from '../components/intl_provider_wrapper';

const client = new Client();

export type DatesState = {status: 'loading'} | {status: 'error'} | {status: 'ready'; dates: CelebrationDates};

// CelebrationDatesView is the read-only "등록된 날짜" section of the settings window
// (specs/016-celebrations/contracts/ui.md §5). It uses the host's closed-section look.
export function CelebrationDatesView({state}: {state: DatesState}) {
    const intl = useIntl();
    const t = (id: string, defaultMessage: string, values?: Record<string, string>) => intl.formatMessage({id, defaultMessage}, values);
    const missing = t('rr.notify.celebrate.dates.missing', 'not entered');

    let body: React.ReactNode;
    if (state.status === 'loading') {
        body = <p>{t('rr.notify.celebrate.dates.loading', 'Loading…')}</p>;
    } else if (state.status === 'error') {
        body = <p>{t('rr.notify.celebrate.dates.error', "Can't load this right now.")}</p>;
    } else {
        const {birthday, hire_date: hire} = state.dates;
        const lines = birthday || hire ? [
            t('rr.notify.celebrate.dates.birthday', 'Birthday: {date}', {
                date: birthday ? intl.formatDate(Date.UTC(2000, birthday.month - 1, birthday.day), {month: 'long', day: 'numeric', timeZone: 'UTC'}) : missing,
            }),
            t('rr.notify.celebrate.dates.hire_date', 'Hire date: {date}', {
                date: hire ? intl.formatDate(new Date(`${hire}T00:00:00Z`), {year: 'numeric', month: 'long', day: 'numeric', timeZone: 'UTC'}) : missing,
            }),
        ] : [t('rr.notify.celebrate.dates.none', 'Nothing on file yet.')];
        body = (
            <>
                {lines.map((line) => <p key={line}>{line}</p>)}
                <p>{t('rr.notify.celebrate.dates.ask', 'If something is wrong, tell your HR manager.')}</p>
            </>
        );
    }

    return (
        <div className='section-min CelebrationDates'>
            <div className='section-min__header'>
                <h4 className='section-min__title'>{t('rr.notify.celebrate.dates.title', 'Dates on file')}</h4>
            </div>
            <div
                className='section-min__describe'
                aria-live='polite'
            >
                {body}
            </div>
        </div>
    );
}

function CelebrationDatesLoader() {
    const teamID = useSelector(getCurrentTeamId);
    const [state, setState] = useState<DatesState>({status: 'loading'});
    useEffect(() => {
        if (!teamID) {
            setState({status: 'error'});
            return undefined;
        }
        let live = true;
        setState({status: 'loading'});
        client.getMyCelebrations(teamID).
            then((dates) => live && setState({status: 'ready', dates})).
            catch(() => live && setState({status: 'error'}));
        return () => {
            live = false;
        };
    }, [teamID]);
    return <CelebrationDatesView state={state}/>;
}

// CelebrationDatesSection is the custom section the host renders, with the plugin's messages.
export const CelebrationDatesSection = () => (
    <IntlProviderWrapper>
        <CelebrationDatesLoader/>
    </IntlProviderWrapper>
);
