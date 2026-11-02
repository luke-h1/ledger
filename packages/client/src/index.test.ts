import { expect, test } from 'bun:test';
import { request } from './index';

test('a GET is retried after 503', async () => {
  let calls = 0;
  const res = await request(
    'http://ledger.test/v1/balances',
    {},
    {
      fetch: () => {
        calls += 1;
        if (calls === 1) {
          return new Response('busy', { status: 503 });
        }
        return new Response('ok', { status: 200 });
      },
      sleep: async () => {},
    },
  );
  expect(calls).toBe(2);
  expect(res.status).toBe(200);
});

test('a POST without Idempotency-Key is sent once', async () => {
  let calls = 0;
  const res = await request(
    'http://ledger.test/v1/auth/login',
    { method: 'POST', body: '{}' },
    {
      fetch: () => {
        calls += 1;
        return new Response('busy', { status: 503 });
      },
      sleep: async () => {},
    },
  );
  expect(calls).toBe(1);
  expect(res.status).toBe(503);
});
