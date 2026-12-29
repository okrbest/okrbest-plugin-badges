import React from 'react';
import {FormattedMessage} from 'react-intl';

// A submit button that is off because of what is (not) typed gives no reason on its own, and a
// button that is off cannot be reached by the keyboard to ask. The dialog says it in words next
// to the button, and the button points at them (specs/034-a11y-followup FR-005).

export const submitHintID = (form: string) => `rr-${form}-submit-hint`;

// submitHintFor is what the button points at: the hint while it is shown, nothing otherwise.
export const submitHintFor = (form: string, show: boolean) => (show ? submitHintID(form) : undefined);

type Props = {

    // form names the dialog, for the id.
    form: string;

    // show is true while the form cannot be sent for what is typed.
    show: boolean;
};

export const SubmitHint = ({form, show}: Props) => (show ? (
    <p
        id={submitHintID(form)}
        className='RecognitionAdmin__help RecognitionAdmin__submitHint'
    >
        <FormattedMessage
            id='rr.form.submit_hint'
            defaultMessage='Fill in the required fields and fix the errors shown to use this button.'
        />
    </p>
) : null);
