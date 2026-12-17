import {useCallback, useRef, useState} from 'react';

import type {UserProfile} from '@mattermost/types/users';

import {Client4} from 'mattermost-redux/client';

// useFetchedUsers asks the server for the people the host has not loaded, so a list can name
// them. A failed lookup leaves them with the unknown name.
export function useFetchedUsers(loaded: Record<string, UserProfile>): [Record<string, UserProfile>, (ids: string[]) => void] {
    const [fetched, setFetched] = useState<Record<string, UserProfile>>({});
    const loadedRef = useRef(loaded);
    loadedRef.current = loaded;
    const load = useCallback((ids: string[]) => {
        const missing = ids.filter((id) => !loadedRef.current[id]);
        if (missing.length === 0) {
            return;
        }
        Client4.getProfilesByIds(missing).then(
            (list) => setFetched((f) => ({...f, ...Object.fromEntries(list.map((u) => [u.id, u]))})),
            () => undefined,
        );
    }, []);
    return [fetched, load];
}
