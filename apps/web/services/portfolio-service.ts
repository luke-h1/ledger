import { ledgerRequest } from './api/ledger-request';
import {
  balanceListSchema,
  faucetResultSchema,
  type Balance,
  type FaucetBody,
  type FaucetResult,
} from './schemas';

export type { Balance } from './schemas';

export const portfolioService = {
  balances: (signal?: AbortSignal): Promise<Balance[]> =>
    ledgerRequest(balanceListSchema, '/v1/balances', { signal }).then(
      response => response.data,
    ),

  faucet: (body: FaucetBody): Promise<FaucetResult> =>
    ledgerRequest(faucetResultSchema, '/v1/faucet', {
      method: 'POST',
      body,
    }),
};
