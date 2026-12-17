import {RecognitionApiError, newRequestKey} from 'client/api';
import React, {useRef, useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {useIntl} from 'react-intl';

import type {RedemptionRequest, RedemptionResult, Reward} from 'types/recognition';

import {objectParticle} from '../recognition_admin/values_tab';

export type RedeemClient = {
    requestRedemption: (teamId: string, request: RedemptionRequest) => Promise<RedemptionResult>;
};

type Props = {
    client: RedeemClient;
    teamId: string;
    reward: Reward;

    // redeemable is what the viewer can spend now.
    redeemable: number;
    onClose: (priceChanged: boolean) => void;
    onDone: () => void;
};

// RedeemDialog confirms one request (specs/018-reward-redemption/contracts/ui.md §1). The key is
// made when the dialog opens, so a retry asks for the same request.
export function RedeemDialog({client, teamId, reward, redeemable, onClose, onDone}: Props) {
    const intl = useIntl();
    const [key] = useState(newRequestKey);
    const [price, setPrice] = useState(reward.price);
    const [sending, setSending] = useState(false);
    const [error, setError] = useState('');
    const title = useRef<HTMLHeadingElement>(null);
    const titleId = `rr-redeem-title-${reward.id}`;
    const points = (n: number) => intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(n)});

    const send = async () => {
        if (sending) {
            return;
        }
        setSending(true);
        setError('');
        try {
            await client.requestRedemption(teamId, {reward_id: reward.id, expected_price: price, request_key: key});
            onDone();
        } catch (err) {
            setSending(false);
            if (err instanceof RecognitionApiError && err.body.id !== 'rr.internal') {
                if (err.body.id === 'rr.redemptions.price_changed' && typeof err.body.existing_value === 'number') {
                    setPrice(err.body.existing_value);
                }
                setError(err.body.message);
                return;
            }
            setError(intl.formatMessage({id: 'rr.redeem.failed', defaultMessage: 'The request could not be sent. Try again.'}));
        }
    };

    return (
        <Modal
            show={true}
            onHide={() => onClose(price !== reward.price)}
            onEntered={() => title.current?.focus()}
            restoreFocus={false}
            aria-labelledby={titleId}
            className='RedeemDialog'
        >
            <Modal.Header closeButton={true}>
                <Modal.Title id={titleId}>
                    <span
                        ref={title}
                        tabIndex={-1}
                    >
                        {intl.formatMessage(
                            {id: 'rr.redeem.title', defaultMessage: 'Redeem {name}?'},
                            {name: reward.name, eul: objectParticle(reward.name)},
                        )}
                    </span>
                </Modal.Title>
            </Modal.Header>
            <Modal.Body>
                <dl className='RedeemDialog__facts'>
                    <div>
                        <dt>{intl.formatMessage({id: 'rr.redeem.price', defaultMessage: 'Price'})}</dt>
                        <dd>{points(price)}</dd>
                    </div>
                    <div>
                        <dt>{intl.formatMessage({id: 'rr.redeem.after', defaultMessage: 'Points left after'})}</dt>
                        <dd>{points(redeemable - price)}</dd>
                    </div>
                </dl>
                {reward.fulfill_note && (
                    <p className='RedeemDialog__note'>
                        {intl.formatMessage({id: 'rr.redeem.fulfill_note', defaultMessage: 'How to get it: {note}'}, {note: reward.fulfill_note})}
                    </p>
                )}
                <p className='RedeemDialog__hint'>
                    {intl.formatMessage({id: 'rr.redeem.dm_hint', defaultMessage: "We'll send you a DM when it's reviewed."})}
                </p>
                {error && (
                    <p
                        className='RedeemDialog__error'
                        role='alert'
                    >
                        {error}
                    </p>
                )}
            </Modal.Body>
            <Modal.Footer>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    onClick={() => onClose(price !== reward.price)}
                >
                    {intl.formatMessage({id: 'rr.redeem.cancel', defaultMessage: 'Cancel'})}
                </button>
                <button
                    type='button'
                    className='btn btn-primary'
                    disabled={sending}
                    onClick={send}
                >
                    {intl.formatMessage({id: 'rr.redeem.request', defaultMessage: 'Redeem'})}
                </button>
            </Modal.Footer>
        </Modal>
    );
}
