export interface RequestDeps {
  fetch?: (input: string, init: RequestInit) => Response | Promise<Response>;
  sleep?: (ms: number) => Promise<void>;
}

function retryable(status: number) {
  return status === 408 || status === 429 || status >= 500;
}

function backoffMs(attempt: number, retryAfter: string | null) {
  let cap = Math.min(400, 25 * 2 ** attempt);
  const hinted = Number(retryAfter);
  if (Number.isInteger(hinted) && hinted > 0 && hinted <= 2) {
    cap = hinted * 1000;
  }
  return Math.floor(Math.random() * cap);
}

function defaultSleep(ms: number) {
  return new Promise(resolve => setTimeout(resolve, ms));
}

/**
 * Sends a request to the ledger API and retries transient failures.
 * A method other than GET or HEAD is retried only when it has an
 * `Idempotency-Key` header, so a lost response cannot apply a transfer twice.
 */
export async function request(
  input: string,
  init: RequestInit = {},
  deps: RequestDeps = {},
): Promise<Response> {
  const fetchImpl = deps.fetch ?? fetch;
  const sleep = deps.sleep ?? defaultSleep;
  const headers = new Headers(init.headers);
  const method = (init.method ?? 'GET').toUpperCase();
  const replayable =
    method === 'GET' || method === 'HEAD' || headers.has('Idempotency-Key');
  const attempts = replayable ? 3 : 1;

  for (let attempt = 0; ; attempt++) {
    const last = attempt === attempts - 1;
    try {
      const res = await fetchImpl(input, { ...init, method, headers });
      if (last || !retryable(res.status)) {
        return res;
      }
      await sleep(backoffMs(attempt, res.headers.get('Retry-After')));
    } catch (err) {
      if (last) {
        throw err;
      }
      await sleep(backoffMs(attempt, null));
    }
  }
}

export type { components, paths } from './schema';
