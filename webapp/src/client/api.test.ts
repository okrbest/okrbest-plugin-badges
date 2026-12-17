import Client, {RecognitionApiError} from './api';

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
