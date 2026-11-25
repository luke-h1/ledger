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

test('a POST with Idempotency-Key is retried after a network error', async () => {
  let calls = 0;
  const res = await request(
    'http://ledger.test/v1/transfers',
    { method: 'POST', body: '{}', headers: { 'Idempotency-Key': 'k1' } },
    {
      fetch: () => {
        calls += 1;
        if (calls === 1) {
          throw new TypeError('network down');
        }
        return new Response('created', { status: 201 });
      },
      sleep: async () => {},
    },
  );
  expect(calls).toBe(2);
  expect(res.status).toBe(201);
});

test('the last failure is returned after three attempts', async () => {
  let calls = 0;
  const res = await request(
    'http://ledger.test/v1/balances',
    {},
    {
      fetch: () => {
        calls += 1;
        return new Response('busy', { status: 503 });
      },
      sleep: async () => {},
    },
  );
  expect(calls).toBe(3);
  expect(res.status).toBe(503);
});
