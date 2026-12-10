import React, {useRef} from 'react';
import {useIntl} from 'react-intl';

import type {RecognitionCardState} from 'types/recognition';

type Props = {
    state: RecognitionCardState;

    // onChange receives each state the card should show: the guess at once, then the answer.
    onChange: (state: RecognitionCardState) => void;
    onError: (text: string) => void;

    // toggle asks the server to add (cosign true) or withdraw the viewer's cosign.
    toggle: (id: string, cosign: boolean) => Promise<RecognitionCardState>;
};

// CosignButton lets a colleague join a public recognition (contracts/ui.md "함께 칭찬").
// Those who may not cosign see the count as text, never a button they cannot press.
export function CosignButton({state, onChange, onError, toggle}: Props) {
    const intl = useIntl();
    const asking = useRef(false);
    const count = state.cosign_count;
    const label = count > 0 ? intl.formatMessage({id: 'rr.card.cosign_count', defaultMessage: 'Cosign {count}'}, {count}) : intl.formatMessage({id: 'rr.card.cosign', defaultMessage: 'Cosign'});

    if (state.visibility !== 'public') {
        return null;
    }
    if (!state.viewer.can_cosign) {
        return count > 0 ? <span className='RecognitionCard__cosignCount'>{label}</span> : null;
    }

    const cosigned = state.viewer.cosigned;
    const onClick = async () => {
        if (asking.current) {
            return;
        }
        asking.current = true;
        const before = state;
        onChange({
            ...state,
            cosign_count: count + (cosigned ? -1 : 1),
            viewer: {...state.viewer, cosigned: !cosigned},
        });
        try {
            onChange(await toggle(state.id, !cosigned));
        } catch {
            onChange(before);
            onError(intl.formatMessage({id: 'rr.card.cosign_error', defaultMessage: 'Your cosign did not go through. Try again in a moment.'}));
        } finally {
            asking.current = false;
        }
    };

    return (
        <button
            type='button'
            className='RecognitionCard__cosignButton'
            aria-pressed={cosigned}
            onClick={onClick}
        >
            <i
                className={cosigned ? 'icon icon-star' : 'icon icon-star-outline'}
                aria-hidden='true'
            />
            {label}
        </button>
    );
}
