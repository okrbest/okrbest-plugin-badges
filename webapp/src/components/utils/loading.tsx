import React, {useEffect} from 'react';

import {useAnnounce} from './announcer';

// Loading is the words for a part that is being read from the server. The grey placeholder
// shapes say nothing to someone who does not see them; this text is there to be read, and is
// said once through the screen's status region.
export const Loading = ({label}: {label: string}) => {
    const announce = useAnnounce();
    useEffect(() => {
        announce(label);

        // When the part is read, the words go: a status that is over must not stay to be found.
        return () => announce('');
    }, [announce, label]);
    return <span className='RecognitionLoading sr-only'>{label}</span>;
};
