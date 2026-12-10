import type {RecognitionCardState} from 'types/recognition';

// cardState is a public recognition from 지훈 to 민지 and 준호, as 소라 sees it.
export function cardState(edit: Partial<RecognitionCardState> = {}): RecognitionCardState {
    return {
        id: 'rec1',
        visibility: 'public',
        team_id: 'team1',
        channel_id: 'ch1',
        post_id: 'post1',
        sender: {id: 'jihoon', username: 'jihoon', display_name: '지훈'},
        recipients: [
            {id: 'minji', username: 'minji', display_name: '민지'},
            {id: 'junho', username: 'junho', display_name: '준호'},
        ],
        message: '배포 장애를 밤새 막아 줘서 고마워요\n롤백까지 **마무리** 해 줬어요 https://example.com',
        values: [{id: 'v1', name: '주도성', emoji: 'fire'}],
        badge: {id: 'b1', name: '위기 해결사', image: 'rescue', image_type: 'emoji'},
        source_post_link: 'http://localhost/dev/pl/src1',
        created_at: Date.UTC(2026, 11, 10, 12, 14),
        cosign_count: 3,
        viewer: {cosigned: false, can_cosign: true, editable_until: 0},
        ...edit,
    };
}
