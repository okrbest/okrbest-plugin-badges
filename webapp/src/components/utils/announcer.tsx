import React, {createContext, useCallback, useContext, useEffect, useMemo, useRef, useState} from 'react';

// What changes on the screen without the reader doing it at that spot (a list loaded, a
// request saved) is said through a status region. The region is drawn from the start and only
// its text changes: a region that appears together with its text is often not read
// (specs/034-a11y-followup FR-003).

// While a modal is up, the host hides the page behind it from the reader, and it stays hidden
// until the modal has finished closing. What is said meanwhile is lost, so it waits. The mark
// to go by is the one the host puts on the page for that time; elements that only call
// themselves dialogs (the host keeps some on the page for good) hide nothing.
const pageHidden = () => document.body.classList.contains('modal-open');
const DIALOG_CHECK_MS = 100;
const DIALOG_SETTLE_MS = 100;
const DIALOG_WAIT_MS = 5000;

// afterDialogs runs the function now when no dialog is up; otherwise once the dialogs are gone
// (or, when one stays, after a few seconds anyway). It returns a way to call it off.
export function afterDialogs(run: () => void): () => void {
    if (!pageHidden()) {
        run();
        return () => undefined;
    }
    let waited = 0;
    let timer: ReturnType<typeof setTimeout>;
    const look = () => {
        waited += DIALOG_CHECK_MS;
        if (!pageHidden()) {
            timer = setTimeout(run, DIALOG_SETTLE_MS);
        } else if (waited >= DIALOG_WAIT_MS) {
            run();
        } else {
            timer = setTimeout(look, DIALOG_CHECK_MS);
        }
    };
    timer = setTimeout(look, DIALOG_CHECK_MS);
    return () => clearTimeout(timer);
}

// useAfterDialogs gives the text back once no dialog hides the page: for a part that keeps a
// status region of its own.
export function useAfterDialogs(text: string): string {
    // What is so when the part is drawn is not news: it is there at once. Only a change waits.
    const [shown, setShown] = useState(text);
    const first = useRef(true);
    useEffect(() => {
        if (first.current) {
            first.current = false;
            return undefined;
        }
        return afterDialogs(() => setShown(text));
    }, [text]);
    return shown;
}

type Said = {text: string; slot: 0 | 1};

// useAnnouncer gives the region to draw and the function that speaks through it. Saying the
// same text again moves it to the other of two places, so it counts as a change.
export function useAnnouncer(): [React.ReactNode, (text: string) => void] {
    const [said, setSaid] = useState<Said>({text: '', slot: 0});
    const pending = useRef<() => void>(() => undefined);
    useEffect(() => () => pending.current(), []);
    const announce = useCallback((text: string) => {
        pending.current();
        pending.current = afterDialogs(() => setSaid((now) => ({text, slot: now.slot === 0 ? 1 : 0})));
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

// Announce says a text through the screen whenever it changes to something. It draws nothing:
// the text itself is shown wherever the part shows it.
export const Announce = ({text}: {text: string}) => {
    const announce = useAnnounce();
    useEffect(() => {
        if (text) {
            announce(text);
        }
    }, [announce, text]);
    return null;
};

type NoticeProps = {
    text: string;
    className?: string;
    as?: 'p' | 'span';
};

// Notice shows a text that comes and goes, and says it: the text is drawn where it belongs
// when there is one, and a status region that is always there carries it to the reader (held
// back while a dialog hides the page).
export const Notice = ({text, className, as: Tag = 'p'}: NoticeProps) => {
    const said = useAfterDialogs(text);
    return (
        <>
            {text && <Tag className={className}>{text}</Tag>}
            <span
                className='sr-only'
                role='status'
            >{said}</span>
        </>
    );
};

// Held is the text of a status region a part keeps itself, held back while a dialog hides the
// page.
export const Held = ({text}: {text?: string}) => <>{useAfterDialogs(text ?? '')}</>;
