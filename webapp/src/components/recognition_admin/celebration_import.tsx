import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useRef, useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {FormattedMessage, defineMessages, useIntl} from 'react-intl';

import type {CelebrationImportReason, CelebrationImportResult} from 'types/recognition';

import Icon from './icons';

// A file over 1 MiB is not sent; the server takes up to 2 MiB (contracts/ui.md 3).
export const MAX_CSV_BYTES = 1024 * 1024;

const ids = {
    title: 'rr-celebration-import-title',
    file: 'rr-celebration-import-file',
    help: 'rr-celebration-import-help',
};

const reasonText = defineMessages<CelebrationImportReason>({
    user_not_found: {id: 'rr.celebrations.import.reason.user_not_found', defaultMessage: "Can't find this user"},
    not_member: {id: 'rr.celebrations.import.reason.not_member', defaultMessage: 'Not a member of this team'},
    bad_birthday: {id: 'rr.celebrations.import.reason.bad_birthday', defaultMessage: 'The birthday is not in the right form'},
    bad_hire_date: {id: 'rr.celebrations.import.reason.bad_hire_date', defaultMessage: 'The hire date is not in the right form'},
    duplicate: {id: 'rr.celebrations.import.reason.duplicate', defaultMessage: 'This person already appears above'},
    empty: {id: 'rr.celebrations.import.reason.empty', defaultMessage: 'Both the birthday and the hire date are empty'},
});

function readAs(file: File, encoding: string): Promise<string> {
    return new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(String(reader.result ?? ''));
        reader.onerror = () => reject(reader.error);
        reader.readAsText(file, encoding);
    });
}

// readText reads the file as UTF-8, or as CP949 (EUC-KR), the encoding Excel in Korean saves
// CSV in by default, when UTF-8 leaves replacement characters (research R8).
async function readText(file: File): Promise<string> {
    const text = await readAs(file, 'utf-8');
    return text.includes('�') ? readAs(file, 'euc-kr') : text;
}

type Props = {
    show: boolean;
    client: Client;
    teamID: string;

    // onApplied gets how many people were saved.
    onApplied: (count: number) => void;
    onCancel: () => void;
    onExited: () => void;
};

// CelebrationImport checks a CSV file with the server, shows what would change, and applies it.
const CelebrationImport = ({show, client, teamID, onApplied, onCancel, onExited}: Props) => {
    const intl = useIntl();
    const [fileName, setFileName] = useState('');
    const [text, setText] = useState('');
    const [preview, setPreview] = useState<CelebrationImportResult | null>(null);
    const [checking, setChecking] = useState(false);
    const [applying, setApplying] = useState(false);
    const [error, setError] = useState('');

    // Only the answer for the newest file may update the dialog.
    const latest = useRef(0);

    const failure = (err: unknown, id: string, defaultMessage: string) => (
        err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body.message : intl.formatMessage({id, defaultMessage})
    );

    const onFile = async (file: File | undefined) => {
        const n = ++latest.current;
        setPreview(null);
        setText('');
        setError('');
        setFileName(file?.name ?? '');
        if (!file) {
            setChecking(false);
            return;
        }
        if (file.size > MAX_CSV_BYTES) {
            setChecking(false);
            setError(intl.formatMessage({id: 'rr.celebrations.import.too_large', defaultMessage: "Files over 1\u00a0MiB can't be uploaded. Split the file and upload each part."}));
            return;
        }
        setChecking(true);
        try {
            const csv = await readText(file);
            const result = await client.importCelebrations(teamID, csv, false);
            if (n === latest.current) {
                setText(csv);
                setPreview(result);
            }
        } catch (err) {
            if (n === latest.current) {
                setError(failure(err, 'rr.celebrations.import.check_error', "Couldn't check the file. Try again."));
            }
        } finally {
            if (n === latest.current) {
                setChecking(false);
            }
        }
    };

    const right = preview ? preview.added + preview.changed : 0;

    const apply = async () => {
        setApplying(true);
        setError('');
        try {
            const result = await client.importCelebrations(teamID, text, true);
            onApplied(result.added + result.changed);
        } catch (err) {
            setError(failure(err, 'rr.celebrations.import.apply_error', "Couldn't apply the file. Try again."));
        } finally {
            setApplying(false);
        }
    };

    let applyLabel: React.ReactNode = (
        <FormattedMessage
            id='rr.celebrations.import.apply_none'
            defaultMessage='Apply'
        />
    );
    if (applying) {
        applyLabel = intl.formatMessage({id: 'rr.settings.saving', defaultMessage: 'Saving…'});
    } else if (preview) {
        applyLabel = (
            <FormattedMessage
                id='rr.celebrations.import.apply'
                defaultMessage='Apply {count, plural, one {# person} other {# people}}'
                values={{count: right}}
            />
        );
    }

    return (
        <Modal
            show={show}
            onHide={onCancel}
            onExited={onExited}
            aria-labelledby={ids.title}
            dialogClassName='RecognitionAdmin__modal'
        >
            <form
                noValidate={true}
                onSubmit={(e) => {
                    e.preventDefault();
                    if (preview && right > 0 && !checking && !applying) {
                        apply();
                    }
                }}
            >
                <Modal.Header closeButton={true}>
                    <Modal.Title id={ids.title}>
                        <FormattedMessage
                            id='rr.celebrations.import.title'
                            defaultMessage='Import from CSV'
                        />
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='RecognitionAdmin__form'>
                        <div
                            id={ids.help}
                            className='RecognitionAdmin__help'
                        >
                            <p>
                                <FormattedMessage
                                    id='rr.celebrations.import.header_help'
                                    defaultMessage='First line: {english} (or {korean})'
                                    values={{
                                        english: <code key='english'>{'username,birthday,hire_date'}</code>,
                                        korean: <code key='korean'>{'사용자명,생일,입사일'}</code>,
                                    }}
                                />
                            </p>
                            <p>
                                <FormattedMessage
                                    id='rr.celebrations.import.format_help'
                                    defaultMessage='Birthdays are MM-DD and hire dates YYYY-MM-DD. Empty cells are left as they are.'
                                />
                            </p>
                        </div>
                        <div className='RecognitionAdmin__fileRow'>
                            <input
                                id={ids.file}
                                type='file'
                                className='sr-only RecognitionAdmin__fileInput'
                                accept='.csv,text/csv'
                                aria-describedby={ids.help}
                                onChange={(e) => {
                                    onFile(e.target.files?.[0]);
                                    e.target.value = '';
                                }}
                            />
                            <label
                                htmlFor={ids.file}
                                className='btn btn-tertiary'
                            >
                                <FormattedMessage
                                    id='rr.celebrations.import.choose'
                                    defaultMessage='Choose file'
                                />
                            </label>
                            {fileName && <span className='RecognitionAdmin__fileName'>{fileName}</span>}
                        </div>

                        <div aria-live='polite'>
                            {checking && (
                                <p className='RecognitionAdmin__help'>
                                    <FormattedMessage
                                        id='rr.celebrations.import.checking'
                                        defaultMessage='Checking…'
                                    />
                                </p>
                            )}
                            {preview && !checking && (
                                <div className='RecognitionAdmin__importPreview'>
                                    <p className='RecognitionAdmin__count'>
                                        <FormattedMessage
                                            id='rr.celebrations.import.summary'
                                            defaultMessage='{added} to add · {changed} to change · {unchanged} unchanged'
                                            values={{added: preview.added, changed: preview.changed, unchanged: preview.unchanged}}
                                        />
                                    </p>
                                    {preview.errors.length > 0 && (
                                        <>
                                            <p className='RecognitionAdmin__label'>
                                                <FormattedMessage
                                                    id='rr.celebrations.import.errors'
                                                    defaultMessage='{count, plural, one {# wrong line} other {# wrong lines}}'
                                                    values={{count: preview.errors.length}}
                                                />
                                            </p>
                                            <ul className='RecognitionAdmin__importErrors'>
                                                {preview.errors.map((e) => (
                                                    <li key={e.line}>
                                                        <FormattedMessage
                                                            id='rr.celebrations.import.error_line'
                                                            defaultMessage='Line {line} {value} — {reason}'
                                                            values={{line: e.line, value: e.value, reason: intl.formatMessage(reasonText[e.reason])}}
                                                        />
                                                    </li>
                                                ))}
                                            </ul>
                                        </>
                                    )}
                                </div>
                            )}
                        </div>

                        {error && (
                            <p
                                className='RecognitionAdmin__saveError'
                                role='alert'
                            >
                                <Icon name='alert'/>
                                <span>{error}</span>
                            </p>
                        )}
                    </div>
                </Modal.Body>
                <Modal.Footer>
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={onCancel}
                    >
                        <FormattedMessage
                            id='rr.celebrations.modal.cancel'
                            defaultMessage='Cancel'
                        />
                    </button>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        disabled={!preview || right === 0 || checking || applying}
                    >
                        {applyLabel}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
};

export default CelebrationImport;
