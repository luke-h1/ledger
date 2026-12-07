export const queryKeys = {
  me: ['me'] as const,
  assets: ['assets'] as const,
  prices: ['prices'] as const,
  price: (assetId: string) => ['prices', assetId] as const,
  balances: ['balances'] as const,
  transfers: ['transfers'] as const,
};
