import React, {useRef} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import {Modal} from 'components/utils/dialog';

import type {Reward, RewardInput, RewardLimitPeriod} from 'types/recognition';

import Icon from './icons';
import {SubmitHint, submitHintFor} from './submit_hint';

// Field limits match the server (specs/018-reward-redemption/data-model.md, rr_rewards).
export const REWARD_NAME_MAX = 64;
export const REWARD_DESCRIPTION_MAX = 500;
export const REWARD_NOTE_MAX = 1000;
export const REWARD_PRICE_MAX = 1_000_000;
export const REWARD_STOCK_MAX = 1_000_000;
export const REWARD_LIMIT_MAX = 100;
export const REWARD_IMAGE_MAX_BYTES = 1_048_576;
const EMOJI_PATTERN = /^[a-z0-9_+-]{1,64}$/;
const PERIODS: RewardLimitPeriod[] = ['month', 'quarter', 'year'];

const PERIOD_LABELS: Record<RewardLimitPeriod, {id: string; defaultMessage: string}> = {
    month: {id: 'rr.rewards.form.limit_month', defaultMessage: 'Per month'},
    quarter: {id: 'rr.rewards.form.limit_quarter', defaultMessage: 'Per quarter'},
    year: {id: 'rr.rewards.form.limit_year', defaultMessage: 'Per year'},
};

// RewardDraft is the modal's form. Numbers stay text until saved so a half typed number is kept.
export type RewardDraft = {
    name: string;
    description: string;
    emoji: string;
    price: string;
    unlimited: boolean;
    stock: string;
    limitPeriod: '' | RewardLimitPeriod;
    limitCount: string;
    fulfillNote: string;
    active: boolean;
};

// RewardFieldErrors are the server's field errors, by the request field.
export type RewardFieldErrors = Partial<Record<'name' | 'description' | 'emoji' | 'price' | 'stock' | 'limit_count' | 'fulfill_note', string>>;

export function draftFromReward(r: Reward | null): RewardDraft {
    if (!r) {
        return {name: '', description: '', emoji: '', price: '', unlimited: true, stock: '', limitPeriod: '', limitCount: '1', fulfillNote: '', active: true};
    }
    return {
        name: r.name,
        description: r.description,
        emoji: r.emoji ?? '',
        price: String(r.price),
        unlimited: r.stock === null,
        stock: r.stock === null ? '' : String(r.stock),
        limitPeriod: r.limit_period ?? '',
        limitCount: r.limit_count === null ? '1' : String(r.limit_count),
        fulfillNote: r.fulfill_note,
        active: r.active,
    };
}

const length = (s: string) => Array.from(s).length;

// wholeNumber reads a whole number in [min, max], or null.
function wholeNumber(text: string, min: number, max: number): number | null {
    if (!(/^\d+$/).test(text.trim())) {
        return null;
    }
    const n = Number(text.trim());
    return n >= min && n <= max ? n : null;
}

const priceBad = (d: RewardDraft) => d.price.trim() !== '' && wholeNumber(d.price, 1, REWARD_PRICE_MAX) === null;
const stockBad = (d: RewardDraft) => !d.unlimited && d.stock.trim() !== '' && wholeNumber(d.stock, 0, REWARD_STOCK_MAX) === null;
const limitBad = (d: RewardDraft) => d.limitPeriod !== '' && wholeNumber(d.limitCount, 1, REWARD_LIMIT_MAX) === null;
const emojiBad = (d: RewardDraft) => d.emoji !== '' && !EMOJI_PATTERN.test(d.emoji);

// rewardDraftInvalid says the draft cannot be saved as it is.
export function rewardDraftInvalid(d: RewardDraft): boolean {
    const nameLength = length(d.name.trim());
    return nameLength < 1 || nameLength > REWARD_NAME_MAX ||
        length(d.description) > REWARD_DESCRIPTION_MAX ||
        length(d.fulfillNote) > REWARD_NOTE_MAX ||
        emojiBad(d) ||
        wholeNumber(d.price, 1, REWARD_PRICE_MAX) === null ||
        (!d.unlimited && wholeNumber(d.stock, 0, REWARD_STOCK_MAX) === null) ||
        limitBad(d);
}

// rewardInputFromDraft turns a valid draft into the request; none is sent as null.
export function rewardInputFromDraft(d: RewardDraft): RewardInput {
    return {
        name: d.name.trim(),
        description: d.description,
        emoji: d.emoji === '' ? null : d.emoji,
        price: Number(d.price.trim()),
        stock: d.unlimited ? null : Number(d.stock.trim()),
        limit_count: d.limitPeriod === '' ? null : Number(d.limitCount.trim()),
        limit_period: d.limitPeriod === '' ? null : d.limitPeriod,
        fulfill_note: d.fulfillNote,
        active: d.active,
    };
}

// rewardImageTooLarge stops a file the server would refuse before it is sent.
export function rewardImageTooLarge(file: Pick<File, 'size'>): boolean {
    return file.size > REWARD_IMAGE_MAX_BYTES;
}

type Props = {
    show: boolean;
    mode: 'add' | 'edit';
    draft: RewardDraft;
    onChange: (draft: RewardDraft) => void;
    saving: boolean;
    fieldErrors: RewardFieldErrors;
    formError: string;

    // krwValue is the team's won value of 1P, or null.
    krwValue: number | null;

    // imageURL is the saved item's image; the image area shows only for a saved item.
    imageURL: string | null;
    imageBusy: boolean;
    imageError: string;
    emojiFound: boolean;
    renderEmoji: (name: string) => React.ReactNode;
    onPickImage: (file: File) => void;
    onDeleteImage: () => void;
    onSubmit: () => void;
    onCancel: () => void;
    onExited: () => void;
};

const fieldID = (field: string) => `rr-reward-${field}`;
const errorID = (field: string) => `rr-reward-${field}-error`;
const ids = {
    title: 'rr-reward-modal-title',
    imageHelp: 'rr-reward-image-help',
    imageError: 'rr-reward-image-error',
    priceHelp: 'rr-reward-price-help',
    emojiHelp: 'rr-reward-emoji-help',
    noteHelp: 'rr-reward-fulfill_note-help',
    limitPeriod: 'rr-reward-limit_period',
    unlimited: 'rr-reward-unlimited',
};

const FieldError = ({id, children}: {id: string; children: React.ReactNode}) => (
    <p
        id={id}
        className='RecognitionAdmin__fieldError'
    >
        <Icon name='alert'/>
        <span>{children}</span>
    </p>
);

const describedBy = (...parts: Array<string | false | undefined>) => parts.filter(Boolean).join(' ') || undefined;

// RewardModal adds a reward item or edits one (specs/018-reward-redemption/contracts/ui.md §3).
const RewardModal = (props: Props) => {
    const intl = useIntl();
    const fileInput = useRef<HTMLInputElement>(null);
    const {draft, fieldErrors} = props;
    const invalid = rewardDraftInvalid(draft);
    const set = (patch: Partial<RewardDraft>) => props.onChange({...draft, ...patch});

    // A field shows the server's error first, then what the form itself can tell.
    const errorFor = (field: keyof RewardFieldErrors, local: React.ReactNode | null): React.ReactNode | null => fieldErrors[field] ?? local;
    const priceNumber = wholeNumber(draft.price, 1, REWARD_PRICE_MAX);

    const emojiError = errorFor('emoji', (emojiBad(draft) && (
        <FormattedMessage
            id='rr.rewards.form.emoji_format'
            defaultMessage='Use only lowercase letters, numbers, _ + and -.'
        />
    )) || (draft.emoji !== '' && !props.emojiFound && (
        <FormattedMessage
            id='rr.rewards.form.emoji_not_found'
            defaultMessage="Can't find this emoji"
        />
    )) || null);
    const priceError = errorFor('price', priceBad(draft) ? (
        <FormattedMessage
            id='rr.rewards.form.price_range'
            defaultMessage='Enter a whole number from 1 to 1,000,000.'
        />
    ) : null);
    const stockError = errorFor('stock', stockBad(draft) ? (
        <FormattedMessage
            id='rr.rewards.form.stock_range'
            defaultMessage='Enter a whole number from 0 to 1,000,000.'
        />
    ) : null);
    const limitError = errorFor('limit_count', limitBad(draft) ? (
        <FormattedMessage
            id='rr.rewards.form.limit_range'
            defaultMessage='Enter 1 to 100 times.'
        />
    ) : null);
    const nameError = errorFor('name', null);
    const descriptionError = errorFor('description', null);
    const noteError = errorFor('fulfill_note', null);

    const textField = (field: 'name' | 'description' | 'fulfill_note', value: string, max: number, label: React.ReactNode, error: React.ReactNode | null, onValue: (v: string) => void, help?: React.ReactNode) => {
        const countID = `${fieldID(field)}-count`;
        const helpID = `${fieldID(field)}-help`;
        const common = {
            id: fieldID(field),
            name: fieldID(field),
            className: 'form-control',
            maxLength: max,
            value,
            'aria-invalid': Boolean(error) || undefined,
            'aria-required': field === 'name' || undefined,
            'aria-describedby': describedBy(countID, Boolean(help) && helpID, Boolean(error) && errorID(field)),
        };
        return (
            <div className='RecognitionAdmin__field'>
                <div className='RecognitionAdmin__labelRow'>
                    <label
                        htmlFor={fieldID(field)}
                        className='RecognitionAdmin__label'
                    >{label}</label>
                    <span
                        id={countID}
                        className='RecognitionAdmin__counter'
                    >{`${length(field === 'name' ? value.trim() : value)}/${max}`}</span>
                </div>
                {field === 'name' ? (
                    <input
                        {...common}
                        type='text'
                        autoComplete='off'
                        autoFocus={props.mode === 'add'}
                        onChange={(e) => onValue(e.target.value)}
                    />
                ) : (
                    <textarea
                        {...common}
                        rows={3}
                        onChange={(e) => onValue(e.target.value)}
                    />
                )}
                {help && (
                    <p
                        id={helpID}
                        className='RecognitionAdmin__help'
                    >{help}</p>
                )}
                {error && <FieldError id={errorID(field)}>{error}</FieldError>}
            </div>
        );
    };

    let imageArea: React.ReactNode;
    if (props.mode === 'add') {
        imageArea = (
            <p className='RecognitionAdmin__help'>
                <FormattedMessage
                    id='rr.rewards.form.image_after_save'
                    defaultMessage='You can upload an image after saving.'
                />
            </p>
        );
    } else {
        imageArea = (
            <>
                <div className='RecognitionAdmin__rewardImageRow'>
                    <span className='RecognitionAdmin__rewardThumb RecognitionAdmin__rewardThumb--large'>
                        {props.imageURL ? (
                            <img
                                src={props.imageURL}
                                alt=''
                                width={72}
                                height={72}
                            />
                        ) : (
                            <span className='RecognitionAdmin__rewardGift'>
                                <Icon
                                    name='gift'
                                    size={24}
                                />
                            </span>
                        )}
                    </span>
                    <input
                        ref={fileInput}
                        type='file'
                        className='sr-only'
                        tabIndex={-1}
                        accept='image/png,image/jpeg'
                        aria-hidden='true'
                        onChange={(e) => {
                            const file = e.target.files?.[0];
                            e.target.value = '';
                            if (file) {
                                props.onPickImage(file);
                            }
                        }}
                    />
                    <button
                        type='button'
                        className='btn btn-tertiary btn-sm'
                        disabled={props.imageBusy}
                        aria-describedby={describedBy(ids.imageHelp, Boolean(props.imageError) && ids.imageError)}
                        onClick={() => fileInput.current?.click()}
                    >
                        <FormattedMessage
                            id='rr.rewards.form.image_upload'
                            defaultMessage='Upload image'
                        />
                    </button>
                    {props.imageURL && (
                        <button
                            type='button'
                            className='btn btn-tertiary btn-sm'
                            disabled={props.imageBusy}
                            onClick={props.onDeleteImage}
                        >
                            <FormattedMessage
                                id='rr.rewards.form.image_delete'
                                defaultMessage='Remove image'
                            />
                        </button>
                    )}
                </div>
                <p
                    id={ids.imageHelp}
                    className='RecognitionAdmin__help'
                >
                    <FormattedMessage
                        id='rr.rewards.form.image_help'
                        defaultMessage='PNG or JPEG, up to 1 MB.'
                    />
                </p>
                {props.imageError && <FieldError id={ids.imageError}>{props.imageError}</FieldError>}
            </>
        );
    }

    return (
        <Modal
            show={props.show}
            onHide={props.onCancel}
            onExited={props.onExited}
            aria-labelledby={ids.title}
            dialogClassName='RecognitionAdmin__modal'
        >
            <form
                noValidate={true}
                onSubmit={(e) => {
                    e.preventDefault();
                    if (!invalid && !props.saving) {
                        props.onSubmit();
                    }
                }}
            >
                <Modal.Header closeButton={true}>
                    <Modal.Title id={ids.title}>
                        {props.mode === 'add' ? (
                            <FormattedMessage
                                id='rr.rewards.modal.add_title'
                                defaultMessage='Add reward'
                            />
                        ) : (
                            <FormattedMessage
                                id='rr.rewards.modal.edit_title'
                                defaultMessage='Edit reward'
                            />
                        )}
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='RecognitionAdmin__form'>
                        <div className='RecognitionAdmin__field'>
                            <span className='RecognitionAdmin__label'>
                                <FormattedMessage
                                    id='rr.rewards.form.image'
                                    defaultMessage='Image'
                                />
                            </span>
                            {imageArea}
                        </div>

                        {textField('name', draft.name, REWARD_NAME_MAX, (
                            <FormattedMessage
                                id='rr.rewards.form.name'
                                defaultMessage='Name'
                            />
                        ), nameError, (name) => set({name}))}

                        {textField('description', draft.description, REWARD_DESCRIPTION_MAX, (
                            <FormattedMessage
                                id='rr.rewards.form.description'
                                defaultMessage='Description (optional)'
                            />
                        ), descriptionError, (description) => set({description}))}

                        <div className='RecognitionAdmin__field'>
                            <label
                                htmlFor={fieldID('emoji')}
                                className='RecognitionAdmin__label'
                            >
                                <FormattedMessage
                                    id='rr.rewards.form.emoji'
                                    defaultMessage='Emoji (optional)'
                                />
                            </label>
                            <div className='RecognitionAdmin__emojiRow'>
                                <input
                                    id={fieldID('emoji')}
                                    name={fieldID('emoji')}
                                    type='text'
                                    className='form-control'
                                    autoComplete='off'
                                    spellCheck={false}
                                    value={draft.emoji}
                                    aria-invalid={Boolean(emojiError) || undefined}
                                    aria-describedby={describedBy(ids.emojiHelp, Boolean(emojiError) && errorID('emoji'))}
                                    onChange={(e) => set({emoji: e.target.value.trim()})}
                                />
                                <span
                                    className='RecognitionAdmin__emojiPreview'
                                    aria-hidden='true'
                                >{draft.emoji && !emojiError && props.renderEmoji(draft.emoji)}</span>
                            </div>
                            <p
                                id={ids.emojiHelp}
                                className='RecognitionAdmin__help'
                            >
                                <FormattedMessage
                                    id='rr.rewards.form.emoji_help'
                                    defaultMessage="Shown when there's no image. Type an emoji name, such as rocket."
                                />
                            </p>
                            {emojiError && <FieldError id={errorID('emoji')}>{emojiError}</FieldError>}
                        </div>

                        <div className='RecognitionAdmin__field'>
                            <label
                                htmlFor={fieldID('price')}
                                className='RecognitionAdmin__label'
                            >
                                <FormattedMessage
                                    id='rr.rewards.form.price'
                                    defaultMessage='Price (P)'
                                />
                            </label>
                            <input
                                id={fieldID('price')}
                                name={fieldID('price')}
                                type='text'
                                inputMode='numeric'
                                className='form-control RecognitionAdmin__number'
                                autoComplete='off'
                                value={draft.price}
                                aria-invalid={Boolean(priceError) || undefined}
                                aria-describedby={describedBy(props.krwValue !== null && priceNumber !== null && ids.priceHelp, Boolean(priceError) && errorID('price'))}
                                onChange={(e) => set({price: e.target.value})}
                            />
                            {props.krwValue !== null && priceNumber !== null && (
                                <p
                                    id={ids.priceHelp}
                                    className='RecognitionAdmin__help'
                                >
                                    <FormattedMessage
                                        id='rr.rewards.form.price_krw'
                                        defaultMessage='Worth ₩{krw}'
                                        values={{krw: intl.formatNumber(priceNumber * props.krwValue)}}
                                    />
                                </p>
                            )}
                            {priceError && <FieldError id={errorID('price')}>{priceError}</FieldError>}
                        </div>

                        <fieldset className='RecognitionAdmin__field'>
                            <legend className='RecognitionAdmin__label'>
                                <FormattedMessage
                                    id='rr.rewards.form.stock'
                                    defaultMessage='Stock'
                                />
                            </legend>
                            <div className='RecognitionAdmin__inlineFields'>
                                <label className='RecognitionAdmin__check'>
                                    <input
                                        id={ids.unlimited}
                                        type='checkbox'
                                        checked={draft.unlimited}
                                        onChange={(e) => set({unlimited: e.target.checked})}
                                    />
                                    <FormattedMessage
                                        id='rr.rewards.form.unlimited'
                                        defaultMessage='Unlimited'
                                    />
                                </label>
                                <input
                                    id={fieldID('stock')}
                                    name={fieldID('stock')}
                                    type='text'
                                    inputMode='numeric'
                                    className='form-control RecognitionAdmin__number'
                                    autoComplete='off'
                                    disabled={draft.unlimited}
                                    value={draft.stock}
                                    aria-label={intl.formatMessage({id: 'rr.rewards.form.stock_count', defaultMessage: 'Items in stock'})}
                                    aria-invalid={Boolean(stockError) || undefined}
                                    aria-describedby={describedBy(Boolean(stockError) && errorID('stock'))}
                                    onChange={(e) => set({stock: e.target.value})}
                                />
                            </div>
                            {stockError && <FieldError id={errorID('stock')}>{stockError}</FieldError>}
                        </fieldset>

                        <fieldset className='RecognitionAdmin__field'>
                            <legend className='RecognitionAdmin__label'>
                                <FormattedMessage
                                    id='rr.rewards.form.limit'
                                    defaultMessage='Per-person limit'
                                />
                            </legend>
                            <div className='RecognitionAdmin__inlineFields'>
                                <select
                                    id={ids.limitPeriod}
                                    className='form-control RecognitionAdmin__periodSelect'
                                    value={draft.limitPeriod}
                                    aria-label={intl.formatMessage({id: 'rr.rewards.form.limit_period', defaultMessage: 'Period'})}
                                    onChange={(e) => set({limitPeriod: e.target.value as RewardDraft['limitPeriod']})}
                                >
                                    <option value=''>{intl.formatMessage({id: 'rr.rewards.form.limit_none', defaultMessage: 'No limit'})}</option>
                                    {PERIODS.map((p) => (
                                        <option
                                            key={p}
                                            value={p}
                                        >{intl.formatMessage(PERIOD_LABELS[p])}</option>
                                    ))}
                                </select>
                                <input
                                    id={fieldID('limit_count')}
                                    name={fieldID('limit_count')}
                                    type='text'
                                    inputMode='numeric'
                                    className='form-control RecognitionAdmin__number'
                                    autoComplete='off'
                                    disabled={draft.limitPeriod === ''}
                                    value={draft.limitCount}
                                    aria-label={intl.formatMessage({id: 'rr.rewards.form.limit_count', defaultMessage: 'Times'})}
                                    aria-invalid={Boolean(limitError) || undefined}
                                    aria-describedby={describedBy(Boolean(limitError) && errorID('limit_count'))}
                                    onChange={(e) => set({limitCount: e.target.value})}
                                />
                            </div>
                            {limitError && <FieldError id={errorID('limit_count')}>{limitError}</FieldError>}
                        </fieldset>

                        {textField('fulfill_note', draft.fulfillNote, REWARD_NOTE_MAX, (
                            <FormattedMessage
                                id='rr.rewards.form.fulfill_note'
                                defaultMessage='How to get it (optional)'
                            />
                        ), noteError, (fulfillNote) => set({fulfillNote}), (
                            <FormattedMessage
                                id='rr.rewards.form.fulfill_note_help'
                                defaultMessage='Shown to members before and after they ask.'
                            />
                        ))}

                        {props.mode === 'edit' && (
                            <label className='RecognitionAdmin__check'>
                                <input
                                    type='checkbox'
                                    checked={draft.active}
                                    onChange={(e) => set({active: e.target.checked})}
                                />
                                <FormattedMessage
                                    id='rr.rewards.form.active'
                                    defaultMessage='Show to members'
                                />
                            </label>
                        )}

                        {props.formError && (
                            <p
                                className='RecognitionAdmin__saveError'
                                role='alert'
                            >
                                <Icon name='alert'/>
                                <span>{props.formError}</span>
                            </p>
                        )}
                    </div>
                </Modal.Body>
                <Modal.Footer>
                    <SubmitHint
                        form='reward'
                        show={invalid && !props.saving}
                    />
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={props.onCancel}
                    >
                        <FormattedMessage
                            id='rr.rewards.form.cancel'
                            defaultMessage='Cancel'
                        />
                    </button>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        disabled={invalid || props.saving}
                        aria-describedby={submitHintFor('reward', invalid && !props.saving)}
                    >
                        {props.saving && intl.formatMessage({id: 'rr.settings.saving', defaultMessage: 'Saving…'})}
                        {!props.saving && props.mode === 'add' && (
                            <FormattedMessage
                                id='rr.rewards.form.submit_add'
                                defaultMessage='Add'
                            />
                        )}
                        {!props.saving && props.mode === 'edit' && (
                            <FormattedMessage
                                id='rr.rewards.form.submit_edit'
                                defaultMessage='Save'
                            />
                        )}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
};

export default RewardModal;
