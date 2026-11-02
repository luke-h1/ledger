export type RequestDeps = {
  fetch?: (input: string, init: RequestInit) => Response | Promise<Response>;
  sleep?: (ms: number) => Promise<void>;
};

/**
 * Whether this status is worth another attempt.
 * True for 408, 429, and any 5xx response.
 */
function retryable(status: number) {
  return (
    status === 408 ||
    status === 429 ||
    status === 502 ||
    status === 503 ||
    status === 504 ||
    status >= 500
  );
}

/**
 * Full-jitter wait before the next attempt, in milliseconds.
 * The ceiling doubles from 25ms per attempt and never exceeds 400ms.
 * A `Retry-After` of 1 or 2 seconds replaces that ceiling.
 *
 * @param attempt Zero-based count of attempts already made.
 * @param retryAfter `Retry-After` header value, or null when there is none.
 */
function backoffMs(attempt: number, retryAfter: string | null) {
  let cap = Math.min(400, 25 * 2 ** attempt);
  const hinted = Number(retryAfter);
  if (Number.isInteger(hinted) && hinted > 0 && hinted <= 2) {
    cap = hinted * 1000;
  }
  return Math.floor(Math.random() * cap);
}

/**
 * Resolves after `ms` milliseconds.
 *
 * @param ms Delay before the promise resolves.
 */
function defaultSleep(ms: number) {
  return new Promise(resolve => setTimeout(resolve, ms));
}

// request sends one call, then retries transient failures with full jitter.
// GET and HEAD are retried. Other methods are retried only with Idempotency-Key,
// so a lost response cannot apply a transfer twice.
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

  let lastError: unknown;
  for (let attempt = 0; attempt < attempts; attempt++) {
    try {
      const res = await fetchImpl(input, { ...init, method, headers });
      if (!replayable || !retryable(res.status) || attempt === attempts - 1) {
        return res;
      }
      await sleep(backoffMs(attempt, res.headers.get('Retry-After')));
    } catch (err) {
      lastError = err;
      if (!replayable || attempt === attempts - 1) {
        throw err;
      }
      await sleep(backoffMs(attempt, null));
    }
  }
  throw lastError;
}
