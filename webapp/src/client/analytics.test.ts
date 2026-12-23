import Client from './api';

jest.mock('mattermost-redux/client', () => ({Client4: {getOptions: (options: unknown) => options}}));

const base = '/plugins/com.okrbest.badges/api/v1';

describe('analytics client', () => {
    test('asks for the summary of a range and a unit', async () => {
        const fetchMock = jest.fn().mockResolvedValue({ok: true, status: 200, json: () => Promise.resolve({members: 4})});
        global.fetch = fetchMock as unknown as typeof fetch;
        const client = new Client();

        await expect(client.getAnalyticsSummary('t1', {days: 7})).resolves.toEqual({members: 4});
        await client.getAnalyticsSummary('t1', {from: '2026-12-01', to: '2026-12-10'}, 'u1');

        expect(fetchMock.mock.calls.map((c) => c[0])).toEqual([
            `${base}/analytics/summary?team_id=t1&days=7`,
            `${base}/analytics/summary?team_id=t1&from=2026-12-01&to=2026-12-10&org_unit_id=u1`,
        ]);
        expect(fetchMock.mock.calls[0][1]).toEqual(expect.objectContaining({method: 'get'}));
    });
});
