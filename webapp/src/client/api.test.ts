import Client, {RecognitionApiError, newRequestKey} from './api';

jest.mock('mattermost-redux/client', () => ({Client4: {getOptions: (options: unknown) => options}}));

const base = '/plugins/com.okrbest.badges/api/v1';

function respond(status: number, body?: unknown) {
    const fetchMock = jest.fn().mockResolvedValue({
        ok: status >= 200 && status < 300,
        status,
        json: () => (body === undefined ? Promise.reject(new SyntaxError('no body')) : Promise.resolve(body)),
    });
    global.fetch = fetchMock as unknown as typeof fetch;
    return fetchMock;
}

describe('recognition card client', () => {
    const state = {id: 'rec1', cosign_count: 1};

    test.each([
        ['getRecognition', 'get', `${base}/recognitions/rec1`],
        ['cosignRecognition', 'post', `${base}/recognitions/rec1/cosign`],
        ['uncosignRecognition', 'delete', `${base}/recognitions/rec1/cosign`],
    ] as const)('%s calls %s %s and returns the state', async (method, httpMethod, url) => {
        const fetchMock = respond(200, state);
        await expect(new Client()[method]('rec1')).resolves.toEqual(state);
        expect(fetchMock).toHaveBeenCalledWith(url, expect.objectContaining({method: httpMethod}));
    });

    test('cancelRecognition calls DELETE and accepts an empty answer', async () => {
        const fetchMock = respond(204);
        await expect(new Client().cancelRecognition('rec1')).resolves.toBeUndefined();
        expect(fetchMock).toHaveBeenCalledWith(`${base}/recognitions/rec1`, expect.objectContaining({method: 'delete'}));
    });

    test('an error answer becomes RecognitionApiError', async () => {
        respond(404, {id: 'rr.recognitions.not_found', message: '칭찬을 찾을 수 없어요.', status_code: 404});
        const err = await new Client().getRecognition('rec1').catch((e) => e);
        expect(err).toBeInstanceOf(RecognitionApiError);
        expect(err.body.id).toBe('rr.recognitions.not_found');
    });

    test('the ID is escaped', async () => {
        const fetchMock = respond(200, state);
        await new Client().getRecognition('a/b');
        expect(fetchMock).toHaveBeenCalledWith(`${base}/recognitions/a%2Fb`, expect.anything());
    });
});

describe('recognition panel client', () => {
    const page = {items: [], next_cursor: ''};

    test('listRecognitions asks for the first page of a tab', async () => {
        const fetchMock = respond(200, page);
        await expect(new Client().listRecognitions('team1', 'received')).resolves.toEqual(page);
        expect(fetchMock).toHaveBeenCalledWith(`${base}/recognitions?team_id=team1&tab=received`, expect.objectContaining({method: 'get'}));
    });

    test('listRecognitions passes the cursor, escaped', async () => {
        const fetchMock = respond(200, page);
        await new Client().listRecognitions('team1', 'all', '1000_a b');
        expect(fetchMock).toHaveBeenCalledWith(`${base}/recognitions?team_id=team1&tab=all&cursor=1000_a%20b`, expect.anything());
    });

    test('listRecognitions asks for the department tab', async () => {
        const fetchMock = respond(200, page);
        await new Client().listRecognitions('team1', 'department');
        expect(fetchMock).toHaveBeenCalledWith(`${base}/recognitions?team_id=team1&tab=department`, expect.anything());
    });

    test('getOrgMe asks for the viewer unit in the team, escaped', async () => {
        const me = {available: true, unit: {id: 'u1', name: '개발팀', type: 'department'}};
        const fetchMock = respond(200, me);
        await expect(new Client().getOrgMe('team 1')).resolves.toEqual(me);
        expect(fetchMock).toHaveBeenCalledWith(`${base}/org/me?team_id=team%201`, expect.objectContaining({method: 'get'}));
    });

    test('listRecognitions turns an error answer into RecognitionApiError', async () => {
        respond(403, {id: 'rr.forbidden', message: '', status_code: 403});
        const err = await new Client().listRecognitions('team1', 'sent').catch((e) => e);
        expect(err).toBeInstanceOf(RecognitionApiError);
        expect(err.body.id).toBe('rr.forbidden');
    });
});

describe('points client', () => {
    test('getMyPoints asks for the first page, escaped', async () => {
        const fetchMock = respond(200, {enabled: false});
        await expect(new Client().getMyPoints('team 1')).resolves.toEqual({enabled: false});
        expect(fetchMock).toHaveBeenCalledWith(`${base}/points/me?team_id=team%201`, expect.objectContaining({method: 'get'}));
    });

    test('getMyPoints passes the cursor, escaped', async () => {
        const fetchMock = respond(200, {enabled: false});
        await new Client().getMyPoints('team1', '1002_l/2');
        expect(fetchMock).toHaveBeenCalledWith(`${base}/points/me?team_id=team1&cursor=1002_l%2F2`, expect.anything());
    });
});

describe('points admin client', () => {
    test('getPersonPoints reads one person, then from the cursor, escaped', async () => {
        const page = {user_id: 'u 1', balance: 0, redeemable: 0, pending_recent: 0, entries: [], next_cursor: ''};
        const fetchMock = respond(200, page);
        await expect(new Client().getPersonPoints('team 1', 'u/1')).resolves.toEqual(page);
        expect(fetchMock).toHaveBeenCalledWith(`${base}/points/people/u%2F1?team_id=team%201`, expect.objectContaining({method: 'get'}));

        await new Client().getPersonPoints('team1', 'u1', '1002_l/2');
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/points/people/u1?team_id=team1&cursor=1002_l%2F2`, expect.anything());
    });

    test('adjustPoints posts the person, the amount, the reason and the key', async () => {
        const result = {user_id: 'u1', balance: 70, redeemable: 70, entry: {id: 'l1'}};
        const fetchMock = respond(200, result);
        await expect(new Client().adjustPoints('team 1', {user_id: 'u1', delta: 10, reason: '누락', request_key: 'k1'})).
            resolves.toEqual(result);
        expect(fetchMock).toHaveBeenCalledWith(`${base}/points/adjustments?team_id=team%201`,
            expect.objectContaining({method: 'post', body: '{"user_id":"u1","delta":10,"reason":"누락","request_key":"k1"}'}));
    });

    test('getAuditLines passes only the filters that are set', async () => {
        const page = {items: [], next_cursor: ''};
        const fetchMock = respond(200, page);
        await expect(new Client().getAuditLines('team 1')).resolves.toEqual(page);
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/audit?team_id=team%201`, expect.objectContaining({method: 'get'}));

        await new Client().getAuditLines('team1', {category: 'redemption', userID: 'u/1'}, '1002_l/2');
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/audit?team_id=team1&category=redemption&user_id=u%2F1&cursor=1002_l%2F2`, expect.anything());
    });

    test('a new request key fits an adjustment key (26 to 64 characters)', () => {
        expect(newRequestKey()).toMatch(/^[A-Za-z0-9_-]{26,64}$/);
    });
});

describe('review list client', () => {
    test('getMutualPairs reads on from a cursor', async () => {
        const page = {items: [], next_cursor: ''};
        const fetchMock = respond(200, page);
        await expect(new Client().getMutualPairs('team 1')).resolves.toEqual(page);
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/points/reviews?team_id=team%201`, expect.objectContaining({method: 'get'}));
        await new Client().getMutualPairs('team1', '5_a/b');
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/points/reviews?team_id=team1&cursor=5_a%2Fb`, expect.anything());
    });

    test('getMutualRecognitions asks for what the row counted', async () => {
        const fetchMock = respond(200, {items: [], next_cursor: ''});
        const pair = {user_a: 'u1', user_b: 'u2', last_at: 900};
        await new Client().getMutualRecognitions('team1', pair);
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/points/reviews/recognitions?team_id=team1&user_a=u1&user_b=u2&through_at=900`, expect.objectContaining({method: 'get'}));
        await new Client().getMutualRecognitions('team1', pair, '5_r');
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/points/reviews/recognitions?team_id=team1&user_a=u1&user_b=u2&through_at=900&cursor=5_r`, expect.anything());
    });

    test('reviewMutualPair posts the pair, what was seen and the note', async () => {
        const fetchMock = respond(204, undefined);
        await expect(new Client().reviewMutualPair('team 1', {user_a: 'u1', user_b: 'u2', through_at: 900, note: ''})).resolves.toBeUndefined();
        expect(fetchMock).toHaveBeenCalledWith(`${base}/points/reviews?team_id=team%201`,
            expect.objectContaining({method: 'post', body: '{"user_a":"u1","user_b":"u2","through_at":900,"note":""}'}));
    });
});

describe('departed members client', () => {
    test('getDeparted reads on from a cursor', async () => {
        const page = {krw_value: null, items: [], next_cursor: ''};
        const fetchMock = respond(200, page);
        await expect(new Client().getDeparted('team 1')).resolves.toEqual(page);
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/points/departed?team_id=team%201`, expect.objectContaining({method: 'get'}));
        await new Client().getDeparted('team1', '5_a/b');
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/points/departed?team_id=team1&cursor=5_a%2Fb`, expect.anything());
    });

    test('getDepartedPoints reads the history of one person', async () => {
        const fetchMock = respond(200, {entries: []});
        await expect(new Client().getDepartedPoints('team 1', 'u1')).resolves.toEqual({entries: []});
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/points/departed/u1?team_id=team%201`, expect.objectContaining({method: 'get'}));
        await new Client().getDepartedPoints('team1', 'u1', '5_l');
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/points/departed/u1?team_id=team1&cursor=5_l`, expect.anything());
    });

    test('settleDeparted posts the outcome, the balance that was seen and the note', async () => {
        const fetchMock = respond(204, undefined);
        await expect(new Client().settleDeparted('team 1', 'u1', {outcome: 'paid', points: 80, note: ''})).resolves.toBeUndefined();
        expect(fetchMock).toHaveBeenCalledWith(`${base}/points/departed/u1?team_id=team%201`,
            expect.objectContaining({method: 'post', body: '{"outcome":"paid","points":80,"note":""}'}));
    });
});

describe('settlement client', () => {
    test('getSettlement asks for this month unless one is given', async () => {
        const fetchMock = respond(200, {month: '2026-12'});
        await expect(new Client().getSettlement('team 1')).resolves.toEqual({month: '2026-12'});
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/settlement?team_id=team%201`, expect.objectContaining({method: 'get'}));
        await new Client().getSettlement('team1', '2026-11');
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/settlement?team_id=team1&month=2026-11`, expect.anything());
    });

    test('getSettlementPayouts reads on from a cursor', async () => {
        const fetchMock = respond(200, {items: [], next_cursor: ''});
        await expect(new Client().getSettlementPayouts('team1', '2026-11', '1_a/b')).resolves.toEqual({items: [], next_cursor: ''});
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/settlement/payouts?team_id=team1&month=2026-11&cursor=1_a%2Fb`, expect.objectContaining({method: 'get'}));
    });
});

describe('settlement file client', () => {
    const file = (headers: Record<string, string>) => {
        const blob = new Blob([new Uint8Array([0xef, 0xbb, 0xbf, 0x61])]);
        const fetchMock = jest.fn().mockResolvedValue({
            ok: true,
            status: 200,
            headers: {get: (name: string) => headers[name] ?? null},
            blob: () => Promise.resolve(blob),

            // Reading the body as text would drop the byte order mark.
            text: () => Promise.reject(new Error('read as text')),
        });
        global.fetch = fetchMock as unknown as typeof fetch;
        return {blob, fetchMock};
    };

    test('getSettlementFile keeps the bytes as they came, with the name the server gave', async () => {
        const {blob, fetchMock} = file({'Content-Disposition': 'attachment; filename="rewards-payouts-dev-2026-11.csv"'});
        const got = await new Client().getSettlementFile('team 1', '2026-11');
        expect(fetchMock).toHaveBeenCalledWith(`${base}/settlement/payouts.csv?team_id=team%201&month=2026-11`, expect.objectContaining({method: 'get'}));
        expect(got.blob).toBe(blob);
        expect(got.blob.size).toBe(4);
        expect(got.filename).toBe('rewards-payouts-dev-2026-11.csv');
    });

    test('getSettlementFile names the file itself when the server did not', async () => {
        file({});
        expect((await new Client().getSettlementFile('team1', '2026-11')).filename).toBe('rewards-payouts-2026-11.csv');
    });

    test('getSettlementFile fails with the server message', async () => {
        respond(404, {id: 'rr.settlement.empty', message: '없어요', status_code: 404});
        const err = await new Client().getSettlementFile('team1', '2026-11').catch((e) => e);
        expect(err).toBeInstanceOf(RecognitionApiError);
        expect(err.body.message).toBe('없어요');
    });
});

describe('reward catalog client', () => {
    const reward = {id: 'w1', name: '커피', price: 50};

    test('getRewards asks for the active items, escaped', async () => {
        const fetchMock = respond(200, {krw_value: null, items: []});
        await expect(new Client().getRewards('team 1', false)).resolves.toEqual({krw_value: null, items: []});
        expect(fetchMock).toHaveBeenCalledWith(`${base}/rewards?team_id=team%201`, expect.objectContaining({method: 'get'}));
    });

    test('getRewards asks for hidden items too', async () => {
        const fetchMock = respond(200, {krw_value: 100, items: []});
        await new Client().getRewards('team1', true);
        expect(fetchMock).toHaveBeenCalledWith(`${base}/rewards?team_id=team1&include_inactive=1`, expect.anything());
    });

    test('createReward posts the item as JSON', async () => {
        const fetchMock = respond(201, reward);
        const input = {name: '커피', description: '', emoji: null, price: 50, stock: null, limit_count: null, limit_period: null, fulfill_note: '', active: true};
        await expect(new Client().createReward('team1', input)).resolves.toEqual(reward);
        expect(fetchMock).toHaveBeenCalledWith(`${base}/rewards?team_id=team1`, expect.objectContaining({method: 'post', body: JSON.stringify(input)}));
    });

    test('updateReward sends only the patch, and null clears a field', async () => {
        const fetchMock = respond(200, reward);
        await new Client().updateReward('team1', 'w/1', {stock: null, price: 70});
        expect(fetchMock).toHaveBeenCalledWith(`${base}/rewards/w%2F1?team_id=team1`,
            expect.objectContaining({method: 'PATCH', body: '{"stock":null,"price":70}'}));
    });

    test('uploadRewardImage sends the file as multipart without a JSON content type', async () => {
        const fetchMock = respond(200, {image_url: '/plugins/x/api/v1/rewards/w1/image?team_id=team1&v=1'});
        const file = new Blob(['png'], {type: 'image/png'});
        await expect(new Client().uploadRewardImage('team1', 'w1', file)).resolves.toEqual({image_url: '/plugins/x/api/v1/rewards/w1/image?team_id=team1&v=1'});
        const [url, options] = fetchMock.mock.calls[0];
        expect(url).toBe(`${base}/rewards/w1/image?team_id=team1`);
        expect(options.method).toBe('put');
        expect(options.body).toBeInstanceOf(FormData);
        expect((options.body as FormData).get('image')).toBeInstanceOf(Blob);
        expect(options.headers['Content-Type']).toBeUndefined();
    });

    test('uploadRewardImage turns a refusal into RecognitionApiError', async () => {
        respond(413, {id: 'rr.rewards.image_too_large', message: '', status_code: 413, field: 'image'});
        const err = await new Client().uploadRewardImage('team1', 'w1', new Blob(['x'])).catch((e) => e);
        expect(err).toBeInstanceOf(RecognitionApiError);
        expect(err.body.id).toBe('rr.rewards.image_too_large');
    });

    test('deleteRewardImage calls DELETE', async () => {
        const fetchMock = respond(200, {image_url: null});
        await expect(new Client().deleteRewardImage('team1', 'w1')).resolves.toEqual({image_url: null});
        expect(fetchMock).toHaveBeenCalledWith(`${base}/rewards/w1/image?team_id=team1`, expect.objectContaining({method: 'delete'}));
    });
});

describe('redemption client', () => {
    const redemption = {id: 'd1', reward_id: 'w1', reward_name: '커피', price: 50, status: 'requested', requested_at: 1, mine: true};

    test('requestRedemption posts the item, the price seen and the key', async () => {
        const fetchMock = respond(201, {redemption, redeemable: 70});
        await expect(new Client().requestRedemption('team 1', {reward_id: 'w1', expected_price: 50, request_key: 'k1'})).
            resolves.toEqual({redemption, redeemable: 70});
        expect(fetchMock).toHaveBeenCalledWith(`${base}/redemptions?team_id=team%201`,
            expect.objectContaining({method: 'post', body: '{"reward_id":"w1","expected_price":50,"request_key":"k1"}'}));
    });

    test('requestRedemption gives the current price of a changed item', async () => {
        respond(409, {id: 'rr.redemptions.price_changed', message: '', status_code: 409, existing_value: 70});
        const err = await new Client().requestRedemption('team1', {reward_id: 'w1', expected_price: 50, request_key: 'k1'}).catch((e) => e);
        expect(err).toBeInstanceOf(RecognitionApiError);
        expect(err.body.existing_value).toBe(70);
    });

    test('getMyRedemptions reads the first page, then from the cursor', async () => {
        const fetchMock = respond(200, {items: [redemption], next_cursor: ''});
        await expect(new Client().getMyRedemptions('team 1')).resolves.toEqual({items: [redemption], next_cursor: ''});
        expect(fetchMock).toHaveBeenCalledWith(`${base}/redemptions?team_id=team%201&mine=1`, expect.objectContaining({method: 'get'}));
        await new Client().getMyRedemptions('team1', '5_d/1');
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/redemptions?team_id=team1&mine=1&cursor=5_d%2F1`, expect.anything());
    });

    test('getTeamRedemptions reads a view for handlers, then from the cursor', async () => {
        const fetchMock = respond(200, {items: [], next_cursor: ''});
        await new Client().getTeamRedemptions('team 1', 'open');
        expect(fetchMock).toHaveBeenCalledWith(`${base}/redemptions?team_id=team%201&status=open`, expect.objectContaining({method: 'get'}));
        await new Client().getTeamRedemptions('team1', 'closed', '5_d/1');
        expect(fetchMock).toHaveBeenLastCalledWith(`${base}/redemptions?team_id=team1&status=closed&cursor=5_d%2F1`, expect.anything());
    });

    test('handleRedemption posts the action with its note or reason', async () => {
        const fetchMock = respond(200, {redemption});
        await expect(new Client().handleRedemption('team 1', 'd/1', 'reject', {reason: '품절'})).resolves.toEqual(redemption);
        expect(fetchMock).toHaveBeenCalledWith(`${base}/redemptions/d%2F1/reject?team_id=team%201`,
            expect.objectContaining({method: 'post', body: '{"reason":"품절"}'}));
    });

    test('cancelRedemption posts to the request', async () => {
        const fetchMock = respond(200, {redemption});
        await expect(new Client().cancelRedemption('team 1', 'd/1')).resolves.toEqual(redemption);
        expect(fetchMock).toHaveBeenCalledWith(`${base}/redemptions/d%2F1/cancel?team_id=team%201`,
            expect.objectContaining({method: 'post', body: '{}'}));
    });

    test.each([
        ['getAwardPrograms', ['team 1'], 'get', '/award_programs?team_id=team%201', undefined],
        ['createAwardProgram', ['team 1', {name: 'a'}], 'post', '/award_programs?team_id=team%201', '{"name":"a"}'],
        ['updateAwardProgram', ['team 1', 'p/1', {name: 'a'}], 'put', '/award_programs/p%2F1?team_id=team%201', '{"name":"a"}'],
        ['endAwardProgram', ['team 1', 'p/1'], 'post', '/award_programs/p%2F1/end?team_id=team%201', undefined],
        ['getAwards', ['team 1'], 'get', '/awards?team_id=team%201', undefined],
        ['getAwardCycle', ['c/1'], 'get', '/awards/cycles/c%2F1', undefined],
        ['nominate', ['c/1', 'u1', '이유'], 'put', '/awards/cycles/c%2F1/nomination', '{"nominee_id":"u1","reason":"이유"}'],
        ['withdrawNomination', ['c/1'], 'delete', '/awards/cycles/c%2F1/nomination', undefined],
        ['getAwardNominations', ['c/1'], 'get', '/awards/cycles/c%2F1/nominations', undefined],
        ['decideAward', ['c/1', ['u1']], 'post', '/awards/cycles/c%2F1/decision', '{"winner_ids":["u1"]}'],
        ['getAwardCandidates', ['c/1'], 'get', '/awards/cycles/c%2F1/candidates', undefined],
        ['vote', ['c/1', 'u1'], 'put', '/awards/cycles/c%2F1/vote', '{"nominee_id":"u1"}'],
        ['withdrawVote', ['c/1'], 'delete', '/awards/cycles/c%2F1/vote', undefined],
    ] as const)('%s calls the award API', async (method, args, httpMethod, path, body) => {
        const fetchMock = respond(200, {id: 'x'});
        const call = new Client()[method] as unknown as (...a: readonly unknown[]) => Promise<unknown>;
        await expect(call.apply(new Client(), args as unknown as unknown[])).resolves.toEqual({id: 'x'});
        expect(fetchMock).toHaveBeenCalledWith(base + path, expect.objectContaining({method: httpMethod}));
        expect(fetchMock.mock.calls[0][1].body).toBe(body);
    });

    test.each([
        ['getFeedback', ['team 1'], 'get', '/feedback?team_id=team%201', undefined],
        ['requestFeedback', ['team 1', {topic: '발표'}], 'post', '/feedback/requests?team_id=team%201', '{"topic":"발표"}'],
        ['getFeedbackRequest', ['team 1', 'q/1'], 'get', '/feedback/requests/q%2F1?team_id=team%201', undefined],
        ['answerFeedback', ['team 1', 'q/1', {strengths: '좋아요'}], 'post', '/feedback/requests/q%2F1/answer?team_id=team%201', '{"strengths":"좋아요"}'],
        ['giveFeedback', ['team 1', {receiver_id: 'u1'}], 'post', '/feedback?team_id=team%201', '{"receiver_id":"u1"}'],
        ['getOneFeedback', ['team 1', 'f/1'], 'get', '/feedback/f%2F1?team_id=team%201', undefined],
        ['askToPublishFeedback', ['team 1', 'f/1'], 'post', '/feedback/f%2F1/publish_request?team_id=team%201', '{}'],
        ['decideFeedbackPublish', ['team 1', 'f/1', false], 'post', '/feedback/f%2F1/publish?team_id=team%201', '{"agree":false}'],
    ] as const)('%s calls the feedback API', async (method, args, httpMethod, path, body) => {
        const fetchMock = respond(200, {id: 'x'});
        const call = new Client()[method] as unknown as (...a: readonly unknown[]) => Promise<unknown>;
        await expect(call.apply(new Client(), args as unknown as unknown[])).resolves.toEqual({id: 'x'});
        expect(fetchMock).toHaveBeenCalledWith(base + path, expect.objectContaining({method: httpMethod}));
        expect(fetchMock.mock.calls[0][1].body).toBe(body);
    });

    test('newRequestKey makes a key the server takes, different each time', () => {
        const a = newRequestKey();
        const b = newRequestKey();
        expect(a).toMatch(/^[A-Za-z0-9_-]{1,64}$/);
        expect(a).not.toBe(b);
    });
});
