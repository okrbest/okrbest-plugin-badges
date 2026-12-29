import React from 'react';

import type {Change} from './analytics_format';

// The pieces of the analytics tab (specs/026-admin-analytics/contracts/ui.md §2): a tile for one
// number and its change, a ranked list of bars, and the weekly columns. Bars are decoration: the
// name and the number next to each are the content.

type TileProps = {
    label: string;
    value: string;

    // detail says what the value is out of, as in "30 of 42 members".
    detail?: string;

    // change is shown as an arrow and an amount, and read out as a sentence.
    change?: {shown: string; spoken: string; direction: Change['direction']} | null;
};

const ARROWS: Record<Change['direction'], string> = {up: '▲', down: '▼', same: ''};

export const Tile = ({label, value, detail, change}: TileProps) => (
    <div className='AnalyticsTile'>
        <dt>{label}</dt>
        <dd className='AnalyticsTile__value'>{value}</dd>
        {detail && <dd className='AnalyticsTile__detail'>{detail}</dd>}
        {change && (
            <dd className='AnalyticsTile__change'>
                {change.direction === 'same' ? change.shown : (
                    <>
                        <span aria-hidden='true'>{`${ARROWS[change.direction]} ${change.shown}`}</span>
                        <span className='sr-only'>{change.spoken}</span>
                    </>
                )}
            </dd>
        )}
    </div>
);

export type Bar = {key: string; name: string; count: number};

// Bars lists rows from the largest, each with a bar as long as its share of the largest.
export const Bars = ({rows, format}: {rows: Bar[]; format: (n: number) => string}) => {
    const sorted = [...rows].sort((a, b) => b.count - a.count);
    const max = Math.max(...sorted.map((r) => r.count), 0);
    return (
        <ul className='AnalyticsBars'>
            {sorted.map((row) => (
                <li key={row.key}>
                    <span className='AnalyticsBars__name'>{row.name}</span>
                    <span
                        className='AnalyticsBars__track'
                        aria-hidden='true'
                    >
                        <span
                            className='AnalyticsBars__fill'
                            style={{width: `${max > 0 ? Math.round((row.count / max) * 100) : 0}%`}}
                        />
                    </span>
                    <span className='AnalyticsBars__count'>{format(row.count)}</span>
                </li>
            ))}
        </ul>
    );
};

export type Week = {start: string; date: string; count: number; title: string};

type WeeksProps = {
    weeks: Week[];
    format: (n: number) => string;

    // maxLabel names the tallest bar's count, shown when the bars are too many to label each.
    maxLabel: string;
    caption: string;
    dateHeader: string;
    countHeader: string;
};

// WEEK_LABELS_MAX is how many columns still have room for a count over each bar.
const WEEK_LABELS_MAX = 14;

// WEEK_COLUMN_MAX is the widest a column gets, gap included, so the dates under the chart line up
// with the first and last bar.
const WEEK_COLUMN_MAX = 42;

// WEEK_CHART_MIN keeps room for the two dates under a chart of one or two columns.
const WEEK_CHART_MIN = 200;

// Weeks draws one column a week, with its count over the bar while the columns are few; more
// columns get the tallest count as a scale. The same numbers are in a table for screen readers.
export const Weeks = ({weeks, format, maxLabel, caption, dateHeader, countHeader}: WeeksProps) => {
    const max = Math.max(...weeks.map((w) => w.count), 0);
    const labelled = weeks.length <= WEEK_LABELS_MAX;

    // The numbers as a table. With few weeks each bar carries its number and the table is for
    // screen readers only; with many, the bars carry none and anyone can open the table.
    const numbers = (className: string) => (
        <table className={className}>
            <caption>{caption}</caption>
            <thead>
                <tr>
                    <th scope='col'>{dateHeader}</th>
                    <th scope='col'>{countHeader}</th>
                </tr>
            </thead>
            <tbody>
                {weeks.map((w) => (
                    <tr key={w.start}>
                        <td>{w.date}</td>
                        <td>{format(w.count)}</td>
                    </tr>
                ))}
            </tbody>
        </table>
    );
    return (
        <>
            <div
                className='AnalyticsWeeks'
                aria-hidden='true'
                style={{maxWidth: `${Math.max(weeks.length * WEEK_COLUMN_MAX, WEEK_CHART_MIN)}px`}}
            >
                {!labelled && <span className='AnalyticsWeeks__max'>{maxLabel}</span>}
                <div className='AnalyticsWeeks__plot'>
                    {weeks.map((w) => (
                        <span
                            key={w.start}
                            className='AnalyticsWeeks__column'
                        >
                            {labelled && <span className='AnalyticsWeeks__count'>{format(w.count)}</span>}
                            <span className='AnalyticsWeeks__area'>
                                <span
                                    className='AnalyticsWeeks__bar'
                                    title={w.title}
                                    style={{height: `${max > 0 ? Math.round((w.count / max) * 100) : 0}%`}}
                                />
                            </span>
                        </span>
                    ))}
                </div>
                <div className='AnalyticsWeeks__axis'>
                    <span>{weeks[0]?.date}</span>
                    {weeks.length > 1 && <span>{weeks[weeks.length - 1].date}</span>}
                </div>
            </div>
            {labelled ? numbers('sr-only') : (
                <details className='AnalyticsWeeks__values'>
                    <summary>{caption}</summary>
                    {numbers('RecognitionAdmin__table')}
                </details>
            )}
        </>
    );
};
