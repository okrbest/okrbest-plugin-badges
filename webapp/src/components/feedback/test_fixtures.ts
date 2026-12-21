import type {FeedbackItem, FeedbackPerson, FeedbackRequestView, FeedbackTab} from 'types/recognition';

// Shared by the feedback tests.
export const fperson = (id: string, name: string): FeedbackPerson => ({id, username: id, display_name: name, active: true});

export const feedbackTab = (patch: Partial<FeedbackTab> = {}): FeedbackTab => ({
    today: '2027-01-01',
    due: {default: '2027-01-08', min: '2027-01-02', max: '2027-01-31'},
    can_publish: true,
    to_answer: [],
    my_requests: [],
    received: [],
    sent: [],
    ...patch,
});

export const feedbackItem = (patch: Partial<FeedbackItem> = {}): FeedbackItem => ({
    id: 'f1',
    request_id: 'q1',
    topic: '출시 발표 어땠나요',
    giver: fperson('u2', '소라'),
    receiver: fperson('me', '나'),
    strengths: '흐름이 분명해서 따라가기 쉬웠어요',
    suggestions: '예시가 하나 더 있으면 좋겠어요',
    publish: 'none',
    recognition_post_id: null,
    created_at: Date.UTC(2027, 0, 1, 3),
    ...patch,
});

export const requestView = (patch: Partial<FeedbackRequestView> = {}): FeedbackRequestView => ({
    id: 'q1',
    requester: fperson('u9', '준호'),
    topic: '출시 발표 어땠나요',
    due_on: '2027-01-08',
    status: 'open',
    source_post_id: null,
    open: true,
    is_requester: false,
    answered: false,
    ...patch,
});
