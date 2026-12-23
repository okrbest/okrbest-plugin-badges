import type {AnalyticsPairUnits, AnalyticsRelations, AnalyticsUnit} from 'types/recognition';

// Rates and changes of the analytics tab (specs/026-admin-analytics/contracts/ui.md §3). The
// server sends counts; the screen shows each rate with the counts it comes from.

// rate divides, or is null when there is nothing to divide by: "no data", never 0%.
export function rate(part: number, whole: number): number | null {
    return whole > 0 ? part / whole : null;
}

// horizontalRate is the share of peer and upward recognition among pairs whose relation is known.
export function horizontalRate(r: AnalyticsRelations | undefined): number | null {
    return r ? rate(r.peer + r.up, r.peer + r.up + r.down) : null;
}

// unknownRate is the share of pairs whose relation is not known.
export function unknownRate(r: AnalyticsRelations | undefined): number | null {
    return r ? rate(r.unknown, r.peer + r.up + r.down + r.unknown) : null;
}

// crossRate is the share of pairs between different units among pairs whose units are known.
export function crossRate(u: AnalyticsPairUnits | undefined): number | null {
    return u ? rate(u.cross, u.same + u.cross) : null;
}

export type Change = {direction: 'up' | 'down' | 'same'; amount: number};

// change compares a value with the one of the range before. Rates are compared as the whole
// percents the screen shows, so the change always equals the difference a reader can see.
export function change(current: number | null, previous: number | null, unit: 'points' | 'count'): Change | null {
    if (current === null || previous === null) {
        return null;
    }
    const diff = unit === 'points' ? Math.round(current * 100) - Math.round(previous * 100) : current - previous;
    if (diff === 0) {
        return {direction: 'same', amount: 0};
    }
    return {direction: diff > 0 ? 'up' : 'down', amount: Math.abs(diff)};
}

export type UnitOption = {id: string; name: string; depth: number};

// unitOptions lists the units as a tree, children by name under their parent. A unit whose
// parent is not in the list is a root.
export function unitOptions(units: AnalyticsUnit[]): UnitOption[] {
    const ids = new Set(units.map((u) => u.id));
    const children = new Map<string, AnalyticsUnit[]>();
    for (const unit of units) {
        const parent = ids.has(unit.parent_id) ? unit.parent_id : '';
        children.set(parent, [...(children.get(parent) ?? []), unit]);
    }
    const byName = (a: AnalyticsUnit, b: AnalyticsUnit) => a.name.localeCompare(b.name) || a.id.localeCompare(b.id);
    const out: UnitOption[] = [];
    const seen = new Set<string>();
    const walk = (parent: string, depth: number) => {
        for (const unit of [...(children.get(parent) ?? [])].sort(byName)) {
            if (!seen.has(unit.id)) {
                seen.add(unit.id);
                out.push({id: unit.id, name: unit.name, depth});
                walk(unit.id, depth + 1);
            }
        }
    };
    walk('', 0);

    // Units in a loop have no root: list them flat so they can still be chosen.
    for (const unit of [...units].sort(byName)) {
        if (!seen.has(unit.id)) {
            seen.add(unit.id);
            out.push({id: unit.id, name: unit.name, depth: 0});
        }
    }
    return out;
}
