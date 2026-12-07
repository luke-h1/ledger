import { isServer, QueryClient } from '@tanstack/react-query';
import { LedgerError } from '@/services/api/ledger-request';

function retryTransient(failureCount: number, error: Error) {
  const rejected =
    error instanceof LedgerError && error.status >= 400 && error.status < 500;
  return !rejected && failureCount < 2;
}

function createQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        refetchOnWindowFocus: false,
        refetchOnReconnect: true,
        retry: retryTransient,
      },
      mutations: { retry: false },
    },
  });
}

let browserClient: QueryClient | undefined;

export function getQueryClient() {
  if (isServer) {
    return createQueryClient();
  }
  browserClient ??= createQueryClient();
  return browserClient;
}
