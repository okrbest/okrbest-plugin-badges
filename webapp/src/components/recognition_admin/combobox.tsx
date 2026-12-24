import React, {useEffect, useState} from 'react';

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
                choose(active);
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
                    onQueryChange(e.target.value);
                }}
            />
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
