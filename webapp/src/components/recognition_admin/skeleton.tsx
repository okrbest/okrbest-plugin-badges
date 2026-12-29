import React from 'react';
import {useIntl} from 'react-intl';

import {Loading} from 'components/utils/loading';

// Skeleton is the placeholder of a part that is being read: grey shapes for the eye, and the
// words "Loading…" for someone who does not see them (specs/034-a11y-followup FR-002).
const Skeleton = () => {
    const intl = useIntl();
    return (
        <>
            <Loading label={intl.formatMessage({id: 'rr.panel.loading', defaultMessage: 'Loading…'})}/>
            <div
                className='RecognitionAdmin__skeleton'
                aria-hidden='true'
            >
                <span/>
                <span/>
                <span/>
            </div>
        </>
    );
};

export default Skeleton;
