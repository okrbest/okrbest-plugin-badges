import {RecognitionApiError} from 'client/api';
import type Client from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';
import {saveFile} from 'utils/download';

import type {Payout, Settlement, SettlementCount} from 'types/recognition';

// Settlement tab of the recognition admin screen (specs/020-krw-settlement/contracts/ui.md §1):
// what the team owes now, then what it paid in one month. The two are never on the same line.

type Props = {
    client: Client;
    teamID: string;
};

const MONTH_ID = 'rr-settlement-month';
const SEP = ' · ';

// monthsBack lists the months from the newest to the first, as YYYY-MM.
function monthsBack(current: string, first: string | null): string[] {
    const index = (m: string) => (Number(m.slice(0, 4)) * 12) + (Number(m.slice(5)) - 1);
    const newest = index(current);
    const count = first ? Math.max(newest - index(first), 0) + 1 : 1;
    return Array.from({length: count}, (_, i) => {
        const m = newest - i;
        return `${String(Math.floor(m / 12)).padStart(4, '0')}-${String((m % 12) + 1).padStart(2, '0')}`;
    });
}

const SettlementTab = ({client, teamID}: Props) => {
    const intl = useIntl();

    // data is the newest answer; month is the one chosen, empty until the server names this month.
    const [data, setData] = useState<Settlement | null>(null);
    const [month, setMonth] = useState('');
    const [state, setState] = useState<'loading' | 'error' | 'ready'>('loading');
    const [moreFailed, setMoreFailed] = useState(false);
    const [saving, setSaving] = useState(false);
    const [saveError, setSaveError] = useState('');
    const [announcement, setAnnouncement] = useState('');
    const latest = useRef(0);
    const readingMore = useRef(false);

    const points = (n: number) => intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(n)});
    const won = (n: number) => intl.formatMessage({id: 'rr.audit.value.won', defaultMessage: '₩{won}'}, {won: intl.formatNumber(n)});
    const sum = (s: {points: number; krw_amount: number | null}) => (s.krw_amount === null ? points(s.points) : points(s.points) + SEP + won(s.krw_amount));
    const requests = (c: SettlementCount) => intl.formatMessage({id: 'rr.settlement.requests', defaultMessage: '{count, plural, one {# request} other {# requests}}'}, {count: c.count}) + SEP + sum(c);
    const paidText = (s: Settlement) => (s.paid.count === 0 ?
        intl.formatMessage({id: 'rr.settlement.empty', defaultMessage: 'No rewards were delivered this month.'}) :
        intl.formatMessage({id: 'rr.settlement.delivered', defaultMessage: '{count, plural, one {# delivery} other {# deliveries}}'}, {count: s.paid.count}) + SEP + sum(s.paid));

    // The server names days and months in the team's zone, so they are shown without moving them
    // to the viewer's.
    const dayText = (date: string) => intl.formatDate(`${date}T00:00:00Z`, {month: 'long', day: 'numeric', timeZone: 'UTC'});
    const monthText = (m: string) => intl.formatDate(`${m}-01T00:00:00Z`, {year: 'numeric', month: 'long', timeZone: 'UTC'});

    // Only the newest request may update the screen, so a late answer for another month is dropped.
    const load = useCallback(async (m: string): Promise<Settlement | null> => {
        const n = ++latest.current;
        readingMore.current = false;
        setMonth(m);
        setState('loading');
        setMoreFailed(false);
        setSaveError('');
        setAnnouncement('');
        try {
            const next = await client.getSettlement(teamID, m);
            if (n !== latest.current) {
                return null;
            }
            setData(next);
            setState('ready');
            return next;
        } catch {
            if (n === latest.current) {
                setState('error');
            }
            return null;
        }
    }, [client, teamID]);

    useEffect(() => {
        load('');
    }, [load]);

    const choose = async (m: string) => {
        const next = await load(m);
        if (next) {
            setAnnouncement(`${monthText(next.month)}: ${paidText(next)}`);
        }
    };

    const more = async () => {
        if (!data || readingMore.current) {
            return;
        }
        readingMore.current = true;
        const n = latest.current;
        try {
            const page = await client.getSettlementPayouts(teamID, data.month, data.next_cursor);
            if (n === latest.current) {
                setData({...data, items: [...data.items, ...page.items], next_cursor: page.next_cursor});
                setMoreFailed(false);
            }
        } catch {
            if (n === latest.current) {
                setMoreFailed(true);
            }
        }
        if (n === latest.current) {
            readingMore.current = false;
        }
    };

    const download = async () => {
        if (!data || saving) {
            return;
        }
        const n = latest.current;
        setSaving(true);
        setSaveError('');
        try {
            const file = await client.getSettlementFile(teamID, data.month);
            saveFile(file.blob, file.filename);
        } catch (err) {
            // Another month may be on screen by now, so the message names the one that failed.
            const named = intl.formatMessage({id: 'rr.settlement.csv_failed', defaultMessage: "Couldn't download the CSV for {month}. Try again."}, {month: monthText(data.month)});
            setSaveError((n === latest.current && err instanceof RecognitionApiError && err.body.message) || named);
        }
        setSaving(false);
    };

    const skeleton = (
        <div
            className='RecognitionAdmin__skeleton'
            aria-hidden='true'
        >
            <span/>
            <span/>
            <span/>
        </div>
    );
    const failed = (
        <div className='RecognitionAdmin__notice'>
            <p role='alert'>
                <FormattedMessage
                    id='rr.settlement.load_failed'
                    defaultMessage="Couldn't load the settlement."
                />
            </p>
            <button
                type='button'
                className='btn btn-tertiary'
                onClick={() => choose(month)}
            >
                <FormattedMessage
                    id='rr.admin.retry'
                    defaultMessage='Try again'
                />
            </button>
        </div>
    );

    if (!data) {
        return state === 'error' ? failed : skeleton;
    }

    // excluded says which deliveries the won sum leaves out, and why.
    const excluded = () => {
        const {unknown_count: unknown, none_count: none} = data.paid;
        if (unknown > 0 && none > 0) {
            return intl.formatMessage({id: 'rr.settlement.excluded_both', defaultMessage: 'The KRW total leaves out {unknown} with an unknown value at delivery and {none} with no KRW value.'}, {unknown, none});
        }
        if (unknown > 0) {
            return intl.formatMessage({id: 'rr.settlement.excluded_unknown', defaultMessage: 'The KRW total leaves out {unknown} with an unknown value at delivery.'}, {unknown});
        }
        return none > 0 ? intl.formatMessage({id: 'rr.settlement.excluded_none', defaultMessage: 'The KRW total leaves out {none} with no KRW value.'}, {none}) : '';
    };

    const wonCell = (p: Payout) => {
        if (p.krw_status === 'recorded' && p.krw_amount !== null && p.krw_value !== null) {
            return (
                <>
                    {won(p.krw_amount)}
                    <span className='SettlementTab__sub'>
                        {intl.formatMessage({id: 'rr.audit.won_per_point', defaultMessage: '{won} per point'}, {won: won(p.krw_value)})}
                    </span>
                </>
            );
        }
        return (
            <span className='SettlementTab__noAmount'>
                {p.krw_status === 'none' ?
                    intl.formatMessage({id: 'rr.settlement.value_none', defaultMessage: 'No KRW value'}) :
                    intl.formatMessage({id: 'rr.settlement.value_unknown', defaultMessage: 'Value unknown'})}
            </span>
        );
    };

    const row = (p: Payout) => (
        <tr key={p.id}>
            <td className='SettlementTab__date'><time dateTime={p.fulfilled_date}>{dayText(p.fulfilled_date)}</time></td>
            <td className='SettlementTab__person'>
                {p.user.username ? `${p.user.display_name} (@${p.user.username})` : p.user.id}
                {p.user.org_unit_name && <span className='SettlementTab__sub'>{p.user.org_unit_name}</span>}
            </td>
            <td className='SettlementTab__reward'>{p.departed ? intl.formatMessage({id: 'rr.settlement.departed_row', defaultMessage: 'Departed member settlement'}) : p.reward_name}</td>
            <td className='SettlementTab__number'>{points(p.price)}</td>
            <td className='SettlementTab__number'>{wonCell(p)}</td>
        </tr>
    );

    let paid: React.ReactNode;
    if (state === 'loading') {
        paid = skeleton;
    } else if (state === 'error') {
        paid = failed;
    } else if (data.paid.count === 0) {
        paid = <p className='RecognitionAdmin__help'>{paidText(data)}</p>;
    } else {
        paid = (
            <>
                <div>
                    <p className='SettlementTab__total'>{paidText(data)}</p>
                    {excluded() && <p className='RecognitionAdmin__help'>{excluded()}</p>}
                </div>
                <div
                    className='SettlementTab__scroll'
                    role='region'
                    aria-label={intl.formatMessage({id: 'rr.settlement.table_label', defaultMessage: 'Deliveries in {month}'}, {month: monthText(data.month)})}
                    tabIndex={0}
                >
                    <table className='RecognitionAdmin__table SettlementTab__table'>
                        <thead>
                            <tr>
                                <th scope='col'>
                                    <FormattedMessage
                                        id='rr.settlement.col_date'
                                        defaultMessage='Delivered'
                                    />
                                </th>
                                <th scope='col'>
                                    <FormattedMessage
                                        id='rr.settlement.col_person'
                                        defaultMessage='Recipient'
                                    />
                                </th>
                                <th scope='col'>
                                    <FormattedMessage
                                        id='rr.settlement.col_reward'
                                        defaultMessage='Reward'
                                    />
                                </th>
                                <th
                                    scope='col'
                                    className='SettlementTab__number'
                                >
                                    <FormattedMessage
                                        id='rr.settlement.col_points'
                                        defaultMessage='Points'
                                    />
                                </th>
                                <th
                                    scope='col'
                                    className='SettlementTab__number'
                                >
                                    <FormattedMessage
                                        id='rr.settlement.col_won'
                                        defaultMessage='KRW'
                                    />
                                </th>
                            </tr>
                        </thead>
                        <tbody>{data.items.map(row)}</tbody>
                    </table>
                </div>
                {moreFailed && (
                    <p
                        className='RecognitionAdmin__fieldError'
                        role='alert'
                    >
                        <FormattedMessage
                            id='rr.settlement.more_failed'
                            defaultMessage="Couldn't load more deliveries."
                        />
                    </p>
                )}
                {data.next_cursor && (
                    <button
                        type='button'
                        className='btn btn-tertiary SettlementTab__more'
                        onClick={more}
                    >
                        <FormattedMessage
                            id='rr.points_admin.more'
                            defaultMessage='Show more'
                        />
                    </button>
                )}
            </>
        );
    }

    return (
        <div className='SettlementTab'>
            <p
                className='sr-only'
                role='status'
                aria-live='polite'
            >{announcement}</p>
            <section
                className='SettlementTab__section'
                aria-labelledby='rr-settlement-owed-heading'
            >
                <h2
                    id='rr-settlement-owed-heading'
                    className='RecognitionAdmin__sectionTitle'
                >
                    <FormattedMessage
                        id='rr.settlement.owed_heading'
                        defaultMessage='Points not paid out yet'
                    />
                </h2>
                <dl className='SettlementTab__owed'>
                    <div>
                        <dt>
                            <FormattedMessage
                                id='rr.settlement.outstanding'
                                defaultMessage='Balances not exchanged'
                            />
                        </dt>
                        <dd>{sum(data.outstanding)}</dd>
                    </div>
                    {data.departed && (
                        <div>
                            <dt>
                                <FormattedMessage
                                    id='rr.settlement.departed'
                                    defaultMessage='Of which, people who left'
                                />
                            </dt>
                            <dd>{sum(data.departed)}</dd>
                        </div>
                    )}
                    <div>
                        <dt>
                            <FormattedMessage
                                id='rr.settlement.requested'
                                defaultMessage='To deliver, awaiting approval'
                            />
                        </dt>
                        <dd>{requests(data.pending.requested)}</dd>
                    </div>
                    <div>
                        <dt>
                            <FormattedMessage
                                id='rr.settlement.approved'
                                defaultMessage='To deliver, approved'
                            />
                        </dt>
                        <dd>{requests(data.pending.approved)}</dd>
                    </div>
                </dl>
                <p className='RecognitionAdmin__help'>
                    {data.krw_value === null ? (
                        <FormattedMessage
                            id='rr.settlement.no_value'
                            defaultMessage='Set the KRW value of a point in Settings to see these in KRW too.'
                        />
                    ) : (
                        <FormattedMessage
                            id='rr.settlement.now'
                            defaultMessage='As of now. KRW uses the current value of a point ({won}).'
                            values={{won: won(data.krw_value)}}
                        />
                    )}
                </p>
            </section>
            <section
                className='SettlementTab__section'
                aria-labelledby='rr-settlement-paid-heading'
                aria-busy={state === 'loading'}
            >
                <h2
                    id='rr-settlement-paid-heading'
                    className='RecognitionAdmin__sectionTitle'
                >
                    <FormattedMessage
                        id='rr.settlement.paid_heading'
                        defaultMessage='Deliveries'
                    />
                </h2>
                <div className='SettlementTab__bar'>
                    <label
                        className='sr-only'
                        htmlFor={MONTH_ID}
                    >
                        <FormattedMessage
                            id='rr.settlement.month'
                            defaultMessage='Month'
                        />
                    </label>
                    <select
                        id={MONTH_ID}
                        className='form-control SettlementTab__month'
                        value={month || data.month}
                        onChange={(e) => choose(e.target.value)}
                    >
                        {monthsBack(data.current_month, data.first_month).map((m) => (
                            <option
                                key={m}
                                value={m}
                            >
                                {monthText(m)}
                            </option>
                        ))}
                    </select>
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        disabled={state !== 'ready' || data.paid.count === 0}
                        aria-disabled={saving || undefined}
                        onClick={download}
                    >
                        {saving ? (
                            <FormattedMessage
                                id='rr.settlement.csv_busy'
                                defaultMessage='Downloading…'
                            />
                        ) : (
                            <FormattedMessage
                                id='rr.settlement.csv'
                                defaultMessage='Download CSV'
                            />
                        )}
                    </button>
                </div>
                {saveError && (
                    <p
                        className='RecognitionAdmin__fieldError'
                        role='alert'
                    >{saveError}</p>
                )}
                {paid}
            </section>
            <p className='RecognitionAdmin__help'>
                <FormattedMessage
                    id='rr.settlement.tax_note'
                    defaultMessage='Rewards given to employees may be taxed as earned income. Your company decides how to handle tax.'
                />
            </p>
        </div>
    );
};

export default SettlementTab;
