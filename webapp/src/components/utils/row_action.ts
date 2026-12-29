import type {IntlShape, MessageDescriptor} from 'react-intl';

// rowAction names a button that repeats on every row of a list after its row: "Redeem: Coffee
// coupon". The words shown on the button stay at the front, so the name still holds them
// (specs/034-a11y-followup FR-007).
export function rowAction(intl: IntlShape, action: MessageDescriptor, row: string): string {
    return intl.formatMessage({id: 'rr.row_action', defaultMessage: '{action}: {row}'}, {action: intl.formatMessage(action), row});
}
