import React, {useEffect, useId, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import './clamped.scss';

// Clamped draws a text that its style cuts after a few lines, with a button to read it whole
// when it is in fact cut. The cut text is all there for a screen reader; the button is for
// those who see it cut and cannot hover (specs/034-a11y-followup FR-009).
//
// The class that is passed cuts the text; `is-open` on it lifts the cut.
export const Clamped = ({text, className}: {text: string; className: string}) => {
    const intl = useIntl();
    const id = useId();
    const ref = useRef<HTMLSpanElement>(null);
    const [cut, setCut] = useState(false);
    const [open, setOpen] = useState(false);

    useEffect(() => {
        const el = ref.current;
        if (el && !open) {
            setCut(el.scrollHeight > el.clientHeight + 1);
        }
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
                    onClick={() => setOpen((now) => !now)}
                >
                    {open ? intl.formatMessage({id: 'rr.clamp.less', defaultMessage: 'Show less'}) : intl.formatMessage({id: 'rr.clamp.more', defaultMessage: 'Show more'})}
                </button>
            )}
        </>
    );
};
