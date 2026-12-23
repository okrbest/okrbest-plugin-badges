import {RecognitionApiError} from 'client/api';
import type Client from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';
import {saveFile} from 'utils/download';

import type {AnalyticsCounts, AnalyticsFlowUnit, AnalyticsRange, AnalyticsSummary} from 'types/recognition';

import {change, crossRate, horizontalRate, rate, unitOptions, unknownRate} from './analytics_format';
import type {Change} from './analytics_format';
import {Bars, Tile, Weeks} from './analytics_parts';

// Analytics tab of the recognition admin screen (specs/026-admin-analytics/contracts/ui.md):
// how recognition is going, in totals. No person is named and no number belongs to one person.

type Props = {
    client: Client;
    teamID: string;
};

type Period = 7 | 30 | 90 | 'custom';

const PERIODS: Array<7 | 30 | 90> = [7, 30, 90];
const HEADING_ID = 'rr-analytics-heading';
const UNIT_ID = 'rr-analytics-unit';
const FROM_ID = 'rr-analytics-from';
const TO_ID = 'rr-analytics-to';
const DATE_ERROR_ID = 'rr-analytics-date-error';
const RANGE_INVALID = 'rr.analytics.range_invalid';
const UNIT_INVALID = 'rr.analytics.unit_invalid';

const AnalyticsTab = ({client, teamID}: Props) => {
    const intl = useIntl();
    const [data, setData] = useState<AnalyticsSummary | null>(null);
    const [state, setState] = useState<'loading' | 'error' | 'ready'>('loading');
    const [period, setPeriod] = useState<Period>(30);
    const [unitID, setUnitID] = useState('');
    const [from, setFrom] = useState('');
    const [to, setTo] = useState('');
    const [dateError, setDateError] = useState(false);
    const [exporting, setExporting] = useState(false);
    const [exportFailed, setExportFailed] = useState(false);

    // asked is the request being made, for trying it again; shown is the one whose answer is on
    // screen, which a change of unit and the export go by.
    const asked = useRef<{range: AnalyticsRange; unitID: string}>({range: {days: 30}, unitID: ''});
    const shown = useRef<{range: AnalyticsRange; unitID: string}>({range: {days: 30}, unitID: ''});
    const latest = useRef(0);
    const fromInput = useRef<HTMLInputElement>(null);

    // Only the newest request may update the screen, so a late answer for another range is dropped.
    const load = useCallback(async (range: AnalyticsRange, chosen: string) => {
        const n = ++latest.current;
        setState('loading');
        setDateError(false);
        const failedWith = (err: unknown, id: string) => err instanceof RecognitionApiError && err.body.id === id;
        let unit = chosen;
        for (;;) {
            asked.current = {range, unitID: unit};
            try {
                // eslint-disable-next-line no-await-in-loop
                const next = await client.getAnalyticsSummary(teamID, range, unit);
                if (n === latest.current) {
                    shown.current = {range, unitID: unit};
                    setData(next);
                    setState('ready');
                }
                return;
            } catch (err) {
                if (n !== latest.current) {
                    return;
                }
                if (unit && failedWith(err, UNIT_INVALID)) {
                    // The unit was removed since the list was read: show everyone instead.
                    unit = '';
                    setUnitID('');
                    continue;
                }
                if (failedWith(err, RANGE_INVALID)) {
                    setDateError(true);
                    setState(data ? 'ready' : 'error');
                    fromInput.current?.focus();
                    return;
                }
                setState('error');
                return;
            }
        }
    }, [client, teamID, data]);

    useEffect(() => {
        load({days: 30}, '');

        // The first read happens once for a team; later reads come from the controls.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [client, teamID]);

    const count = (n: number) => intl.formatNumber(n);
    const percent = (r: number) => intl.formatNumber(r, {style: 'percent', maximumFractionDigits: 0});
    const recognitions = (n: number) => intl.formatMessage({id: 'rr.analytics.recognitions_value', defaultMessage: '{count}'}, {count: count(n)});
    const noData = intl.formatMessage({id: 'rr.analytics.no_data', defaultMessage: 'No data'});

    // The server names days in the team's zone, so they are shown without moving them to the viewer's.
    const day = (date: string) => intl.formatDate(`${date}T00:00:00Z`, {month: 'long', day: 'numeric', timeZone: 'UTC'});

    const choosePeriod = (next: Period) => {
        setPeriod(next);
        if (next === 'custom') {
            setFrom(data?.range.from ?? '');
            setTo(data?.range.to ?? '');
            setDateError(false);
            return;
        }
        load({days: next}, unitID);
    };

    const showDates = (e: React.FormEvent) => {
        e.preventDefault();
        if (!from || !to || from > to) {
            setDateError(true);
            fromInput.current?.focus();
            return;
        }
        load({from, to}, unitID);
    };

    // exportFile saves the numbers on screen: the range and the unit last asked for.
    const exportFile = async () => {
        if (exporting || state !== 'ready' || !data) {
            return;
        }
        setExporting(true);
        setExportFailed(false);
        try {
            // The file is of the days on screen, whatever was asked since: a range the server
            // refused, or "the last 30 days" after midnight, would give other numbers.
            const file = await client.getAnalyticsFile(teamID, {from: data.range.from, to: data.range.to}, data.viewer === 'leader' ? '' : shown.current.unitID);
            saveFile(file.blob, file.filename);
        } catch {
            setExportFailed(true);
        }
        setExporting(false);
    };

    const chooseUnit = (next: string) => {
        setUnitID(next);
        load(shown.current.range, next);
    };

    // changed describes a change for the tile: what is shown and what is read out.
    const changed = (c: Change | null, amount: (n: number) => string) => {
        if (!c) {
            return null;
        }
        if (c.direction === 'same') {
            return {direction: c.direction, shown: intl.formatMessage({id: 'rr.analytics.change.same', defaultMessage: 'No change'}), spoken: ''};
        }
        const shown = amount(c.amount);
        const spoken = c.direction === 'up' ?
            intl.formatMessage({id: 'rr.analytics.change.up', defaultMessage: 'Up {amount} from the previous period'}, {amount: shown}) :
            intl.formatMessage({id: 'rr.analytics.change.down', defaultMessage: 'Down {amount} from the previous period'}, {amount: shown});
        return {direction: c.direction, shown, spoken};
    };
    const points = (n: number) => intl.formatMessage({id: 'rr.analytics.change.points', defaultMessage: '{amount} pts'}, {amount: count(n)});

    const flowUnit = (u: AnalyticsFlowUnit) => {
        if (u.kind === 'small') {
            return intl.formatMessage({id: 'rr.analytics.unit.small', defaultMessage: 'Small departments'});
        }
        return u.kind === 'gone' ? intl.formatMessage({id: 'rr.analytics.unit.gone', defaultMessage: 'Former departments'}) : u.name;
    };

    // rateTile is a tile of a share: the percent, what it is out of, and its change.
    const rateTile = (label: string, now: number | null, before: number | null, detail: string) => (
        <Tile
            label={label}
            value={now === null ? noData : percent(now)}
            detail={now === null ? undefined : detail}
            change={now === null ? null : changed(change(now, before, 'points'), points)}
        />
    );

    const numbers = (summary: AnalyticsSummary, current: AnalyticsCounts, previous: AnalyticsCounts | undefined) => {
        const ofMembers = (n: number) => intl.formatMessage({id: 'rr.analytics.of_members', defaultMessage: '{count} of {members} members'}, {count: count(n), members: count(summary.members)});
        const ofPairs = (n: number, total: number) => intl.formatMessage({id: 'rr.analytics.of_pairs', defaultMessage: '{count} of {total}'}, {count: count(n), total: count(total)});
        const relations = current.relations;
        const pairUnits = current.units;
        const empty = (
            <p className='RecognitionAdmin__note'>
                <FormattedMessage
                    id='rr.analytics.empty'
                    defaultMessage='No recognitions in this period.'
                />
            </p>
        );
        const valueRows = [
            ...(summary.values ?? []).map((v) => ({key: v.id, name: v.name, count: v.count})),
            ...(summary.no_value ? [{key: '', name: intl.formatMessage({id: 'rr.analytics.no_value', defaultMessage: 'No value'}), count: summary.no_value}] : []),
        ];
        const unknown = unknownRate(relations);
        return (
            <>
                <dl className='AnalyticsTab__tiles'>
                    <Tile
                        label={intl.formatMessage({id: 'rr.analytics.tile.recognitions', defaultMessage: 'Recognitions'})}
                        value={recognitions(current.recognitions)}
                        change={changed(change(current.recognitions, previous ? previous.recognitions : null, 'count'), recognitions)}
                    />
                    {rateTile(
                        intl.formatMessage({id: 'rr.analytics.tile.participation', defaultMessage: 'Participation'}),
                        rate(current.participants, summary.members),
                        previous ? rate(previous.participants, summary.members) : null,
                        ofMembers(current.participants),
                    )}
                    {rateTile(
                        intl.formatMessage({id: 'rr.analytics.tile.reach', defaultMessage: 'Recognition reach'}),
                        rate(current.recipients, summary.members),
                        previous ? rate(previous.recipients, summary.members) : null,
                        ofMembers(current.recipients),
                    )}
                    {relations && rateTile(
                        intl.formatMessage({id: 'rr.analytics.tile.horizontal', defaultMessage: 'Peer and upward share'}),
                        horizontalRate(relations),
                        horizontalRate(previous?.relations),
                        ofPairs(relations.peer + relations.up, relations.peer + relations.up + relations.down),
                    )}
                    {pairUnits && rateTile(
                        intl.formatMessage({id: 'rr.analytics.tile.cross', defaultMessage: 'Cross-department share'}),
                        crossRate(pairUnits),
                        crossRate(previous?.units),
                        ofPairs(pairUnits.cross, pairUnits.same + pairUnits.cross),
                    )}
                </dl>
                {!summary.org_available && (
                    <p className='RecognitionAdmin__note'>
                        <FormattedMessage
                            id='rr.analytics.no_org'
                            defaultMessage="There's no organization data, so peer and department numbers aren't shown."
                        />
                    </p>
                )}
                <section className='AnalyticsTab__section'>
                    <h3 className='AnalyticsTab__heading'>
                        <FormattedMessage
                            id='rr.analytics.weeks'
                            defaultMessage='Recognitions by week'
                        />
                    </h3>
                    <Weeks
                        weeks={(summary.weeks ?? []).map((w) => ({
                            start: w.start,
                            date: day(w.start),
                            count: w.count,
                            title: intl.formatMessage({id: 'rr.analytics.week_title', defaultMessage: 'Week of {date}: {count}'}, {date: day(w.start), count: recognitions(w.count)}),
                        }))}
                        format={count}
                        maxLabel={intl.formatMessage({id: 'rr.analytics.week_max', defaultMessage: 'Highest: {count}'}, {count: recognitions(Math.max(0, ...(summary.weeks ?? []).map((w) => w.count)))})}
                        caption={intl.formatMessage({id: 'rr.analytics.weeks', defaultMessage: 'Recognitions by week'})}
                        dateHeader={intl.formatMessage({id: 'rr.analytics.week_start', defaultMessage: 'Week of'})}
                        countHeader={intl.formatMessage({id: 'rr.analytics.tile.recognitions', defaultMessage: 'Recognitions'})}
                    />
                </section>
                <div className='AnalyticsTab__columns'>
                    <section className='AnalyticsTab__section'>
                        <h3 className='AnalyticsTab__heading'>
                            <FormattedMessage
                                id='rr.analytics.values'
                                defaultMessage='Values'
                            />
                        </h3>
                        {valueRows.length === 0 && empty}
                        <Bars
                            rows={valueRows}
                            format={count}
                        />
                    </section>
                    {relations && (
                        <section className='AnalyticsTab__section'>
                            <h3 className='AnalyticsTab__heading'>
                                <FormattedMessage
                                    id='rr.analytics.relations'
                                    defaultMessage='Relations'
                                />
                            </h3>
                            <Bars
                                rows={[
                                    {key: 'peer', name: intl.formatMessage({id: 'rr.analytics.relation.peer', defaultMessage: 'Peer'}), count: relations.peer},
                                    {key: 'up', name: intl.formatMessage({id: 'rr.analytics.relation.up', defaultMessage: 'Upward'}), count: relations.up},
                                    {key: 'down', name: intl.formatMessage({id: 'rr.analytics.relation.down', defaultMessage: 'Downward'}), count: relations.down},
                                    {key: 'unknown', name: intl.formatMessage({id: 'rr.analytics.relation.unknown', defaultMessage: 'Unknown'}), count: relations.unknown},
                                ]}
                                format={count}
                            />
                            <p className='RecognitionAdmin__note'>
                                {unknown !== null && intl.formatMessage({id: 'rr.analytics.unknown_share', defaultMessage: 'Relation unknown: {rate}'}, {rate: percent(unknown)})}
                                {unknown !== null && ' '}
                                <FormattedMessage
                                    id='rr.analytics.pairs_note'
                                    defaultMessage='Relations and departments count once per recipient.'
                                />
                            </p>
                        </section>
                    )}
                    {summary.flows && (
                        <section className='AnalyticsTab__section'>
                            <h3 className='AnalyticsTab__heading'>
                                <FormattedMessage
                                    id='rr.analytics.flows'
                                    defaultMessage='Between departments'
                                />
                            </h3>
                            {summary.flows.length === 0 && empty}
                            <Bars
                                rows={summary.flows.map((f, i) => ({
                                    key: String(i),
                                    name: intl.formatMessage({id: 'rr.analytics.flow', defaultMessage: '{from} → {to}'}, {from: flowUnit(f.from), to: flowUnit(f.to)}),
                                    count: f.count,
                                }))}
                                format={count}
                            />
                        </section>
                    )}
                    {summary.idle_units && (
                        <section className='AnalyticsTab__section'>
                            <h3 className='AnalyticsTab__heading'>
                                <FormattedMessage
                                    id='rr.analytics.idle'
                                    defaultMessage='Departments with no activity'
                                />
                            </h3>
                            {summary.idle_units.length === 0 ? (
                                <p className='RecognitionAdmin__note'>
                                    <FormattedMessage
                                        id='rr.analytics.idle_none'
                                        defaultMessage='Every department took part.'
                                    />
                                </p>
                            ) : (
                                <ul className='AnalyticsTab__idle'>
                                    {summary.idle_units.map((u) => (
                                        <li key={u.name}>
                                            {intl.formatMessage({id: 'rr.analytics.idle_unit', defaultMessage: '{name} · {members} members'}, {name: u.name, members: count(u.members)})}
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </section>
                    )}
                </div>
            </>
        );
    };

    let body: React.ReactNode = null;
    if (!data && state === 'loading') {
        body = (
            <p className='RecognitionAdmin__note'>
                <FormattedMessage
                    id='rr.analytics.loading'
                    defaultMessage='Loading analytics…'
                />
            </p>
        );
    } else if (state === 'error') {
        body = (
            <div
                className='RecognitionAdmin__notice'
                role='alert'
            >
                <p>
                    <FormattedMessage
                        id='rr.analytics.failed'
                        defaultMessage="Couldn't load analytics."
                    />
                </p>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    onClick={() => load(asked.current.range, asked.current.unitID)}
                >
                    <FormattedMessage
                        id='rr.admin.retry'
                        defaultMessage='Try again'
                    />
                </button>
            </div>
        );
    } else if (data?.too_few) {
        body = (
            <p className='RecognitionAdmin__note'>
                {data.viewer === 'leader' ? (
                    <FormattedMessage
                        id='rr.analytics.too_few_leader'
                        defaultMessage="Numbers aren't shown for fewer than 3 members besides you."
                    />
                ) : (
                    <FormattedMessage
                        id='rr.analytics.too_few'
                        defaultMessage="Numbers aren't shown for fewer than 3 members."
                    />
                )}
            </p>
        );
    } else if (data?.current) {
        body = numbers(data, data.current, data.previous);
    }

    return (
        <section
            className='AnalyticsTab'
            aria-labelledby={HEADING_ID}
        >
            <div>
                <h2
                    id={HEADING_ID}
                    className='RecognitionAdmin__sectionTitle'
                >
                    <FormattedMessage
                        id='rr.analytics.title'
                        defaultMessage='Analytics'
                    />
                </h2>
                <p className='RecognitionAdmin__note'>
                    <FormattedMessage
                        id='rr.analytics.intro'
                        defaultMessage="See how recognition is changing, in totals. No one's own numbers are shown."
                    />
                </p>
                {data?.viewer === 'leader' && (
                    <p className='RecognitionAdmin__note'>
                        <FormattedMessage
                            id='rr.analytics.leader_note'
                            defaultMessage='These are the numbers of your department.'
                        />
                    </p>
                )}
            </div>
            <div className='AnalyticsTab__filters'>
                <div
                    className='AnalyticsTab__periods'
                    role='group'
                    aria-label={intl.formatMessage({id: 'rr.analytics.period', defaultMessage: 'Period'})}
                >
                    {PERIODS.map((days) => (
                        <button
                            key={days}
                            type='button'
                            className='AnalyticsTab__period'
                            aria-pressed={period === days}
                            onClick={() => choosePeriod(days)}
                        >
                            {intl.formatMessage({id: 'rr.analytics.period.days', defaultMessage: 'Last {days} days'}, {days})}
                        </button>
                    ))}
                    <button
                        type='button'
                        className='AnalyticsTab__period'
                        aria-pressed={period === 'custom'}
                        onClick={() => choosePeriod('custom')}
                    >
                        <FormattedMessage
                            id='rr.analytics.period.custom'
                            defaultMessage='Choose dates'
                        />
                    </button>
                </div>
                {data?.viewer === 'leader' && data.unit && (
                    <p className='AnalyticsTab__scope'>
                        {intl.formatMessage({id: 'rr.analytics.scope', defaultMessage: 'Scope: {name}'}, {name: data.unit.name})}
                    </p>
                )}
                {data?.org_available && data.viewer !== 'leader' && (
                    <div className='AnalyticsTab__unit'>
                        <label
                            htmlFor={UNIT_ID}
                            className='RecognitionAdmin__label'
                        >
                            <FormattedMessage
                                id='rr.analytics.unit'
                                defaultMessage='Department'
                            />
                        </label>
                        <select
                            id={UNIT_ID}
                            className='form-control'
                            value={unitID}
                            onChange={(e) => chooseUnit(e.target.value)}
                        >
                            <option value=''>{intl.formatMessage({id: 'rr.analytics.unit.all', defaultMessage: 'Everyone'})}</option>
                            {unitOptions(data.units).map((u) => (
                                <option
                                    key={u.id}
                                    value={u.id}
                                >
                                    {'\u00a0\u00a0'.repeat(u.depth) + u.name}
                                </option>
                            ))}
                        </select>
                    </div>
                )}
                {data?.current && (
                    <div className='AnalyticsTab__export'>
                        <button
                            type='button'
                            className='btn btn-tertiary'
                            disabled={state !== 'ready'}
                            aria-disabled={exporting || undefined}
                            onClick={exportFile}
                        >
                            {exporting ? (
                                <FormattedMessage
                                    id='rr.analytics.exporting'
                                    defaultMessage='Exporting…'
                                />
                            ) : (
                                <FormattedMessage
                                    id='rr.analytics.export'
                                    defaultMessage='Export CSV'
                                />
                            )}
                        </button>
                        {exportFailed && (
                            <p
                                className='RecognitionAdmin__fieldError'
                                role='alert'
                            >
                                <FormattedMessage
                                    id='rr.analytics.export_failed'
                                    defaultMessage="Couldn't export. Try again."
                                />
                            </p>
                        )}
                    </div>
                )}
            </div>
            {period === 'custom' && (
                <form
                    className='AnalyticsTab__dates'
                    noValidate={true}
                    onSubmit={showDates}
                >
                    <div className='AnalyticsTab__dateRow'>
                        <div className='AnalyticsTab__date'>
                            <label
                                htmlFor={FROM_ID}
                                className='RecognitionAdmin__label'
                            >
                                <FormattedMessage
                                    id='rr.analytics.from'
                                    defaultMessage='From'
                                />
                            </label>
                            <input
                                ref={fromInput}
                                id={FROM_ID}
                                name='from'
                                type='date'
                                autoComplete='off'
                                className='form-control'
                                value={from}
                                aria-invalid={dateError || undefined}
                                aria-describedby={dateError ? DATE_ERROR_ID : undefined}
                                onChange={(e) => setFrom(e.target.value)}
                            />
                        </div>
                        <div className='AnalyticsTab__date'>
                            <label
                                htmlFor={TO_ID}
                                className='RecognitionAdmin__label'
                            >
                                <FormattedMessage
                                    id='rr.analytics.to'
                                    defaultMessage='To'
                                />
                            </label>
                            <input
                                id={TO_ID}
                                name='to'
                                type='date'
                                autoComplete='off'
                                className='form-control'
                                value={to}
                                aria-invalid={dateError || undefined}
                                aria-describedby={dateError ? DATE_ERROR_ID : undefined}
                                onChange={(e) => setTo(e.target.value)}
                            />
                        </div>
                        <button
                            type='submit'
                            className='btn btn-primary'
                        >
                            <FormattedMessage
                                id='rr.analytics.show'
                                defaultMessage='Show'
                            />
                        </button>
                    </div>
                    {dateError && (
                        <p
                            id={DATE_ERROR_ID}
                            className='RecognitionAdmin__fieldError'
                            role='alert'
                        >
                            <FormattedMessage
                                id='rr.analytics.range_invalid'
                                defaultMessage='Check the dates. The end can be today at the latest, and the range at most 366 days.'
                            />
                        </p>
                    )}
                </form>
            )}
            {data && (
                <p
                    className='RecognitionAdmin__status'
                    role='status'
                >
                    {intl.formatMessage(
                        {id: 'rr.analytics.summary', defaultMessage: '{from} – {to} · {members, plural, one {# member} other {# members}} · Previous: {previous_from} – {previous_to}'},
                        {from: day(data.range.from), to: day(data.range.to), members: data.members, previous_from: day(data.range.previous_from), previous_to: day(data.range.previous_to)},
                    )}
                </p>
            )}
            <div
                className='AnalyticsTab__body'
                aria-busy={state === 'loading'}
            >
                {body}
            </div>
        </section>
    );
};

export default AnalyticsTab;
