import React, {useEffect, useId, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import {rowAction} from './row_action';

import './clamped.scss';

const MORE = {id: 'rr.clamp.more', defaultMessage: 'Show more'};
const LESS = {id: 'rr.clamp.less', defaultMessage: 'Show less'};

// Clamped draws a text that its style cuts after a few lines, with a button to read it whole
// when it is in fact cut. The cut text is all there for a screen reader; the button is for
// those who see it cut and cannot hover (specs/034-a11y-followup FR-009).
//
// The class that is passed cuts the text; `is-open` on it lifts the cut.
type Props = {
    text: string;
    className: string;

    // about names what the text describes (the reward, the value), so the button, which is the
    // same on every row, says which one it opens.
    about?: string;
};

export const Clamped = ({text, className, about}: Props) => {
    const intl = useIntl();
    const id = useId();
    const ref = useRef<HTMLSpanElement>(null);
    const [cut, setCut] = useState(false);
    const [open, setOpen] = useState(false);

    // Whether the text is cut depends on its width: measure again when that changes (the panel
    // is resized, a font arrives, a hidden tab is shown).
    useEffect(() => {
        const el = ref.current;
        if (!el || open) {
            return undefined;
        }
        const measure = () => setCut(el.scrollHeight > el.clientHeight + 1);
        measure();
        if (typeof ResizeObserver === 'undefined') {
            return undefined;
        }
        const watch = new ResizeObserver(measure);
        watch.observe(el);
        return () => watch.disconnect();
    }, [text, open]);

    return (
        <>
            <span
                ref={ref}
                id={id}
                className={open ? `${className} is-open` : className}
            >{text}</span>
            {(cut || open) && (
                <button
                    type='button'
                    className='RecognitionClamp__toggle'
                    aria-expanded={open}
                    aria-controls={id}
                    aria-label={about ? rowAction(intl, open ? LESS : MORE, about) : undefined}
                    onClick={() => setOpen((now) => !now)}
                >
                    {intl.formatMessage(open ? LESS : MORE)}
                </button>
            )}
        </>
    );
};
