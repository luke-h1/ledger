import { request } from '@ledger/client';
import type { z } from 'zod';
import {
  getSessionToken,
  renewSessionToken,
  setSessionToken,
} from '@/lib/session-token';
import { problemSchema } from '@/services/schemas';

const baseUrl = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

export class LedgerError extends Error {
  readonly code: string;
  readonly status: number;
  readonly detail: string | null;

  constructor(code: string, status: number, detail: string | null = null) {
    super(detail ?? code);
    this.code = code;
    this.status = status;
    this.detail = detail;
  }
}

type LedgerAuth = 'required' | 'optional' | 'none';

type LedgerMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

type LedgerQuery = Record<string, string | number | null | undefined>;

export interface LedgerRequestOptions {
  auth?: LedgerAuth;
  method?: LedgerMethod;
  headers?: Record<string, string>;
  params?: Record<string, string>;
  query?: LedgerQuery;
  body?: unknown;
  signal?: AbortSignal;
  acceptStatus?: (status: number) => boolean;
}

const PATH_PARAM = /:(\w+)/g;

function resolvePath(template: string, params: Record<string, string> = {}) {
  return template.replace(PATH_PARAM, (_match, name: string) => {
    const value = params[name];
    if (value === undefined) {
      throw new TypeError(`missing path param ${name} for ${template}`);
    }
    return encodeURIComponent(value);
  });
}

function withQuery(path: string, query: LedgerQuery = {}) {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    if (value != null) {
      search.set(key, String(value));
    }
  }
  const text = search.toString();
  return text ? `${path}?${text}` : path;
}

async function bearerFor(auth: LedgerAuth) {
  if (auth === 'none') {
    return null;
  }
  const token = (await getSessionToken()) ?? (await renewSessionToken());
  if (!token && auth === 'required') {
    throw new LedgerError('unauthorized', 401);
  }
  return token;
}

async function dispatch(
  path: string,
  options: LedgerRequestOptions,
  bearer: string | null,
) {
  const headers = new Headers(options.headers);
  if (bearer) {
    headers.set('Authorization', `Bearer ${bearer}`);
  }
  if (options.body !== undefined) {
    headers.set('Content-Type', 'application/json');
  }
  const url =
    baseUrl + withQuery(resolvePath(path, options.params), options.query);
  try {
    return await request(url, {
      method: options.method ?? 'GET',
      headers,
      body:
        options.body === undefined ? undefined : JSON.stringify(options.body),
      signal: options.signal,
      credentials: 'include',
    });
  } catch (cause) {
    if (options.signal?.aborted) {
      throw cause;
    }
    throw new LedgerError(
      'network',
      0,
      cause instanceof Error ? cause.message : null,
    );
  }
}

async function failure(res: Response) {
  const parsed = problemSchema.safeParse(await res.json().catch(() => null));
  if (!parsed.success) {
    return new LedgerError('error', res.status, res.statusText || null);
  }
  const code = parsed.data.type.split('/').pop() || 'error';
  return new LedgerError(
    code,
    res.status,
    parsed.data.detail ?? parsed.data.title,
  );
}

async function send(path: string, options: LedgerRequestOptions) {
  const auth = options.auth ?? 'required';
  let res = await dispatch(path, options, await bearerFor(auth));
  if (res.status === 401 && auth !== 'none') {
    const renewed = await renewSessionToken();
    if (renewed) {
      res = await dispatch(path, options, renewed);
    }
  }
  if (res.ok || options.acceptStatus?.(res.status)) {
    return res;
  }
  if (res.status === 401 && auth !== 'none') {
    setSessionToken(null);
  }
  throw await failure(res);
}

export async function ledgerRequest<Schema extends z.ZodType>(
  schema: Schema,
  path: string,
  options: LedgerRequestOptions = {},
): Promise<z.output<Schema>> {
  const res = await send(path, options);
  const text = await res.text();
  const parsed = schema.safeParse(
    text === '' ? undefined : (JSON.parse(text) as unknown),
  );
  if (!parsed.success) {
    throw new LedgerError('invalid_response', res.status, parsed.error.message);
  }
  return parsed.data;
}

export async function ledgerSend(
  path: string,
  options: LedgerRequestOptions = {},
): Promise<void> {
  await send(path, options);
}

export function ledgerPageQuery(
  cursor: string | null | undefined,
  limit: number,
) {
  return cursor ? { limit, cursor } : { limit };
}

export function errorMessage(cause: unknown) {
  return cause instanceof Error ? cause.message : 'Something went wrong';
}
