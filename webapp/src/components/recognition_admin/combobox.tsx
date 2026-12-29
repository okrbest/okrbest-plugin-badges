import React, {useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

// ENTER_WAIT_MS is how long Enter waits for the list of what was just typed.
const ENTER_WAIT_MS = 400;

export type ComboboxOption = {
    value: string;
    label: string;
    detail?: string;
};

type Props = {
    id: string;

    // selectedLabel is shown while the list is closed.
    selectedLabel: string;
    selectedValue: string;
    options: ComboboxOption[];
    onQueryChange: (query: string) => void;
    onSelect: (value: string) => void;
    emptyText: string;
    describedBy?: string;
    invalid?: boolean;
    disabled?: boolean;
};

// Combobox is a text box with a list of choices that narrows as the user types
// (WAI-ARIA combobox pattern with a listbox popup).
const Combobox = ({id, selectedLabel, selectedValue, options, onQueryChange, onSelect, emptyText, describedBy, invalid, disabled}: Props) => {
    const intl = useIntl();
    const [open, setOpen] = useState(false);
    const [query, setQuery] = useState('');
    const [active, setActive] = useState(0);
    const listID = `${id}-listbox`;
    const optionID = (i: number) => `${id}-option-${i}`;

    // Keep the highlighted option visible as the arrow keys move it.
    useEffect(() => {
        if (open) {
            document.getElementById(`${id}-option-${active}`)?.scrollIntoView({block: 'nearest'});
        }
    }, [open, active, id]);

    // typedAt is when the reader last typed and the list has not changed since: the list shown
    // may be the one for the text before. Enter then waits, for a moment at most (a list that
    // does not depend on what is typed never changes).
    const typedAt = useRef(0);
    useEffect(() => {
        typedAt.current = 0;
    }, [options]);
    const listIsOld = () => typedAt.current !== 0 && Date.now() - typedAt.current < ENTER_WAIT_MS;

    const openList = () => {
        if (open) {
            return;
        }
        setOpen(true);
        setQuery('');
        onQueryChange('');
        setActive(Math.max(0, options.findIndex((o) => o.value === selectedValue)));
    };

    const choose = (i: number) => {
        const option = options[i];
        if (option) {
            onSelect(option.value);
        }
        setOpen(false);
    };

    const onKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
        switch (e.key) {
        case 'ArrowDown':
            e.preventDefault();
            if (open) {
                setActive((i) => Math.min(options.length - 1, i + 1));
            } else {
                openList();
            }
            break;
        case 'ArrowUp':
            e.preventDefault();
            setActive((i) => Math.max(0, i - 1));
            break;
        case 'Enter':
            if (open) {
                e.preventDefault();
                if (!listIsOld()) {
                    choose(active);
                }
            }
            break;
        case 'Escape':
            if (open) {
                // Close the list only. In a dialog the host's modal also listens for Escape, on
                // the page, and would close the dialog with what was typed in it.
                e.preventDefault();
                e.stopPropagation();
                e.nativeEvent.stopImmediatePropagation();
                setOpen(false);
            }
            break;
        }
    };

    const showList = open && !disabled;

    // How many choices the list holds, for someone who does not see it.
    let countText = '';
    if (showList) {
        countText = options.length === 0 ? emptyText : intl.formatMessage({id: 'rr.combobox.count', defaultMessage: '{count, number} options'}, {count: options.length});
    }

    return (
        <div className='RecognitionAdmin__combobox'>
            <input
                id={id}
                name={id}
                type='text'
                role='combobox'
                className='form-control RecognitionAdmin__input'
                autoComplete='off'
                aria-autocomplete='list'
                aria-expanded={showList}
                aria-controls={listID}
                aria-activedescendant={showList && options[active] ? optionID(active) : undefined}
                aria-describedby={describedBy}
                aria-invalid={invalid || undefined}
                disabled={disabled}
                value={showList ? query : selectedLabel}
                onFocus={openList}
                onClick={openList}
                onBlur={() => setOpen(false)}
                onKeyDown={onKeyDown}
                onChange={(e) => {
                    setOpen(true);
                    setQuery(e.target.value);
                    setActive(0);
                    typedAt.current = Date.now();
                    onQueryChange(e.target.value);
                }}
            />
            <span
                className='sr-only'
                role='status'
            >{countText}</span>
            <ul
                id={listID}
                role='listbox'
                className='RecognitionAdmin__listbox'
                hidden={!showList}
            >
                {options.length === 0 && (
                    <li
                        role='option'
                        aria-disabled='true'
                        aria-selected='false'
                        className='RecognitionAdmin__listboxEmpty'
                    >{emptyText}</li>
                )}
                {options.map((o, i) => (
                    <li
                        key={o.value || '-'}
                        id={optionID(i)}
                        role='option'
                        aria-selected={o.value === selectedValue}
                        className={i === active ? 'RecognitionAdmin__option is-active' : 'RecognitionAdmin__option'}

                        // Keep focus in the text box so the click still lands.
                        onMouseDown={(e) => e.preventDefault()}
                        onMouseEnter={() => setActive(i)}
                        onClick={() => choose(i)}
                    >
                        <span>{o.label}</span>
                        {o.detail && (
                            <span
                                className='RecognitionAdmin__optionDetail'
                                translate='no'
                            >{o.detail}</span>
                        )}
                    </li>
                ))}
            </ul>
        </div>
    );
};

export default Combobox;
