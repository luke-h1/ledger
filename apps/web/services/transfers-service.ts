import { ledgerPageQuery, ledgerRequest } from './api/ledger-request';
import {
  transferCreatedSchema,
  transferPageSchema,
  type TransferBody,
  type TransferCreated,
  type TransferPage,
  type TransfersQuery,
} from './schemas';

export type { Transfer, TransferBody } from './schemas';

export const transfersService = {
  list: (cursor: string | null): Promise<TransferPage> =>
    ledgerRequest(transferPageSchema, '/v1/transfers', {
      query: ledgerPageQuery(cursor, 20) satisfies TransfersQuery,
    }),

  create: (
    body: TransferBody,
    idempotencyKey: string,
  ): Promise<TransferCreated> =>
    ledgerRequest(transferCreatedSchema, '/v1/transfers', {
      method: 'POST',
      headers: { 'Idempotency-Key': idempotencyKey },
      body,
    }),
};
