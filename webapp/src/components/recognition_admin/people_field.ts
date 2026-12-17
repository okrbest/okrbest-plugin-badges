import {useRef, useState} from 'react';

import {Client4} from 'mattermost-redux/client';

import type {ManagerChoice, ManagersField} from './celebration_fields';
import type {ComboboxOption} from './combobox';

export function displayName(user: {username: string; nickname?: string; first_name?: string; last_name?: string}): string {
    const full = `${user.first_name ?? ''} ${user.last_name ?? ''}`.trim();
    return user.nickname || full || user.username;
}

export type UserLike = {id: string; username: string; nickname?: string; first_name?: string; last_name?: string; roles?: string; is_bot?: boolean};

export function managerChoice(user: UserLike, active: boolean): ManagerChoice {
    const name = displayName(user);
    return {id: user.id, name, label: `${name} (@${user.username})`, active};
}

// managerOptions keeps the people who can be named: not chosen yet, not guests or bots.
export function managerOptions(users: UserLike[], chosen: string[]): ComboboxOption[] {
    return users.
        filter((u) => !chosen.includes(u.id) && !u.is_bot && !(u.roles ?? '').split(' ').includes('system_guest')).
        map((u) => ({value: u.id, label: displayName(u), detail: `@${u.username}`}));
}

// usePeopleSearch finds people in the team for a people field; a late answer to an older
// query is dropped.
export function usePeopleSearch(teamID: string) {
    const [found, setFound] = useState<UserLike[]>([]);
    const latest = useRef(0);
    const onQuery = async (text: string) => {
        const n = ++latest.current;
        try {
            const result = await Client4.autocompleteUsers(text, teamID, '');
            if (n === latest.current) {
                setFound(result.users ?? []);
            }
        } catch {
            if (n === latest.current) {
                setFound([]);
            }
        }
    };
    return {found, onQuery};
}

// peopleField wires a list of chosen people to a people field.
export function peopleField(
    chosen: ManagerChoice[],
    search: {found: UserLike[]; onQuery: (text: string) => void},
    set: (update: (now: ManagerChoice[] | null) => ManagerChoice[] | null) => void,
    edited: () => void,
): ManagersField {
    return {
        chosen,
        options: managerOptions(search.found, chosen.map((m) => m.id)),
        onQuery: search.onQuery,
        onAdd: (option) => {
            const user = search.found.find((u) => u.id === option.value);
            if (user) {
                set((now) => (now && !now.some((m) => m.id === user.id) ? [...now, managerChoice(user, true)] : now));
                edited();
            }
        },
        onRemove: (id) => {
            set((now) => now && now.filter((m) => m.id !== id));
            edited();
        },
    };
}
