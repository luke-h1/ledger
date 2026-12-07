import { ledgerRequest } from './api/ledger-request';
import {
  assetsPageSchema,
  priceListSchema,
  priceSchema,
  type Asset,
  type AssetsQuery,
  type Price,
} from './schemas';

export type { Asset, Price } from './schemas';

export const assetsService = {
  list: (signal?: AbortSignal): Promise<Asset[]> =>
    ledgerRequest(assetsPageSchema, '/v1/assets', {
      auth: 'none',
      query: { limit: 100 } satisfies AssetsQuery,
      signal,
    }).then(response => response.data),

  prices: (signal?: AbortSignal): Promise<Price[]> =>
    ledgerRequest(priceListSchema, '/v1/prices', {
      auth: 'none',
      signal,
    }).then(response => response.data),

  price: (asset: string, signal?: AbortSignal): Promise<Price> =>
    ledgerRequest(priceSchema, '/v1/prices/:asset', {
      auth: 'none',
      params: { asset },
      signal,
    }),
};
