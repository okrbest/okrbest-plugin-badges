import type {IntlShape} from 'react-intl';

import type {AwardUnit} from 'types/recognition';

// awardDay shows a YYYY-MM-DD award date, which has no time zone of its own.
export const awardDay = (intl: IntlShape, day: string) => intl.formatDate(new Date(`${day}T00:00:00Z`), {month: 'long', day: 'numeric', timeZone: 'UTC'});

export const awardDays = (intl: IntlShape, from: string, to: string) => `${awardDay(intl, from)}–${awardDay(intl, to)}`;

// awardScope names whom an award is open to: the whole team, a unit, or a unit that is gone.
export function awardScope(intl: IntlShape, unit: AwardUnit | null): string {
    if (!unit) {
        return intl.formatMessage({id: 'rr.awards.scope_team', defaultMessage: 'Whole team'});
    }
    return unit.name || intl.formatMessage({id: 'rr.awards.scope_gone', defaultMessage: 'Missing department'});
}
