import React, {createContext, useCallback, useContext, useMemo, useState} from 'react';

// What changes on the screen without the reader doing it at that spot (a list loaded, a
// request saved) is said through a status region. The region is drawn from the start and only
// its text changes: a region that appears together with its text is often not read
// (specs/034-a11y-followup FR-003).

type Said = {text: string; slot: 0 | 1};

// useAnnouncer gives the region to draw and the function that speaks through it. Saying the
// same text again moves it to the other of two places, so it counts as a change.
export function useAnnouncer(): [React.ReactNode, (text: string) => void] {
    const [said, setSaid] = useState<Said>({text: '', slot: 0});
    const announce = useCallback((text: string) => {
        setSaid((now) => ({text, slot: now.slot === 0 ? 1 : 0}));
    }, []);
    const region = (
        <div
            className='sr-only'
            role='status'
            aria-live='polite'
        >
            <span>{said.slot === 0 ? said.text : ''}</span>
            <span>{said.slot === 1 ? said.text : ''}</span>
        </div>
    );
    return [region, announce];
}

const quiet = () => undefined;
const AnnounceContext = createContext<(text: string) => void>(quiet);

// AnnouncerProvider gives a screen one region that its parts speak through.
export const AnnouncerProvider = ({children}: {children: React.ReactNode}) => {
    const [region, announce] = useAnnouncer();
    const value = useMemo(() => announce, [announce]);
    return (
        <AnnounceContext.Provider value={value}>
            {children}
            {region}
        </AnnounceContext.Provider>
    );
};

// useAnnounce is the screen's way to speak. Outside a screen that has a region it says nothing.
export function useAnnounce(): (text: string) => void {
    return useContext(AnnounceContext);
}

// AnnouncerScreen is the provider for a screen that places the region itself (inside its own
// frame, say): it hands the region to draw.
export const AnnouncerScreen = ({children}: {children: (region: React.ReactNode) => React.ReactNode}) => {
    const [region, announce] = useAnnouncer();
    return (
        <AnnounceContext.Provider value={announce}>
            {children(region)}
        </AnnounceContext.Provider>
    );
};
