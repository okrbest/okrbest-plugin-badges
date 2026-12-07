import React from 'react';

// Glyphs from the Material Design Icons set that compass icons are built on.
// Each is decorative: the control that holds it carries the accessible name.
const PATHS = {
    check: 'M21,7L9,19L3.5,13.5L4.91,12.09L9,16.17L19.59,5.59L21,7Z',
    alert: 'M11,15H13V17H11V15M11,7H13V13H11V7M12,2C6.47,2 2,6.5 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4A8,8 0 0,1 20,12A8,8 0 0,1 12,20Z',
    chevronUp: 'M7.41,15.41L12,10.83L16.59,15.41L18,14L12,8L6,14L7.41,15.41Z',
    chevronDown: 'M7.41,8.58L12,13.17L16.59,8.58L18,10L12,16L6,10L7.41,8.58Z',
    pencil: 'M14.06,9L15,9.94L5.92,19H5V18.08L14.06,9M17.66,3C17.41,3 17.15,3.1 16.96,3.29L15.13,5.12L18.88,8.87L20.71,7.04C21.1,6.65 21.1,6 20.71,5.63L18.37,3.29C18.17,3.09 17.92,3 17.66,3M14.06,6.19L3,17.25V21H6.75L17.81,9.94L14.06,6.19Z',
    plus: 'M19,13H13V19H11V13H5V11H11V5H13V11H19V13Z',
    chevronLeft: 'M15.41,16.58L10.83,12L15.41,7.41L14,6L8,12L14,18L15.41,16.58Z',
};

export type IconName = keyof typeof PATHS;

type Props = {
    name: IconName;
    size?: 16 | 20;
};

const Icon = ({name, size = 16}: Props) => (
    <svg
        className='RecognitionAdmin__icon'
        width={size}
        height={size}
        viewBox='0 0 24 24'
        aria-hidden='true'
        focusable='false'
    >
        <path
            d={PATHS[name]}
            fill='currentColor'
        />
    </svg>
);

export default Icon;
