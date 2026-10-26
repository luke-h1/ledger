import { createServer, IncomingMessage, ServerResponse } from 'node:http';

const problems = new Map<number, { slug: string; title: string }>([
  [400, { slug: 'bad-request', title: 'Bad Request' }],
  [401, { slug: 'unauthorized', title: 'Unauthorized' }],
  [502, { slug: 'bad-gateway', title: 'Bad Gateway' }],
]);

export function sendJSON(res: ServerResponse, status: number, body: unknown) {
  if (res.headersSent) {
    return;
  }

  res.writeHead(status, { 'content-type': 'application/json' });
  res.end(JSON.stringify(body));
}

export async function readJSON<T>(req: IncomingMessage): Promise<T> {
  const chunks: Buffer[] = [];
  for await (const chunk of req) {
    // oxlint-disable-next-line typescript/no-unsafe-argument
    chunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk));
  }
  return JSON.parse(Buffer.concat(chunks).toString('utf-8')) as T;
}

export function sendProblem(
  res: ServerResponse,
  status: number,
  detail: string,
) {
  if (res.headersSent) {
    return;
  }

  const problem = problems.get(status) ?? { slug: 'error', title: 'Error' };
  res.writeHead(status, { 'content-type': 'application/problem+json' });
  res.end(
    JSON.stringify({
      type: `https://ledger.dev/problems/${problem.slug}`,
      title: problem.title,
      status,
      detail,
    }),
  );
}

interface ServeOptions {
  name: string;
  port: number;
  handle: (
    req: IncomingMessage,
    res: ServerResponse,
    url: URL,
  ) => Promise<void>;
}

export function serve(options: ServeOptions) {
  const origin = process.env.CORS_ORIGIN ?? 'http://localhost:3000';
  const server = createServer((req, res) => {
    void handleRequest(req, res, origin, options);
  });
  server.listen(options.port, '0.0.0.0');
}

async function handleRequest(
  req: IncomingMessage,
  res: ServerResponse,
  origin: string,
  options: ServeOptions,
) {
  const url = new URL(
    req.url ?? '/',
    `http://${req.headers.host ?? 'localhost'}`,
  );
  res.setHeader('Access-Control-Allow-Origin', origin);
  res.setHeader('Access-Control-Allow-Credentials', 'true');
  res.setHeader(
    'Access-Control-Allow-Headers',
    'Accept, Authorization, Content-Type, Idempotency-Key',
  );
  res.setHeader('Access-Control-Allow-Methods', 'GET, POST, OPTIONS');
  res.setHeader('Vary', 'Origin');

  if (req.method === 'OPTIONS') {
    res.writeHead(204);
    res.end();
    return;
  }

  if (req.method === 'GET' && url.pathname === '/healthz') {
    sendJSON(res, 200, { status: 'ok', service: options.name });
    return;
  }

  try {
    await options.handle(req, res, url);
  } catch {
    sendProblem(res, 500, 'internal error');
  }

  if (!res.headersSent) {
    sendProblem(res, 404, 'not found');
  }
}
