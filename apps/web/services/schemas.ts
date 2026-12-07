import type { components, paths } from '@ledger/client';
import { z } from 'zod';

type Schemas = components['schemas'];

type PostBody<Path extends keyof paths> = paths[Path] extends {
  post: {
    requestBody?: { content: { 'application/json': infer Body } };
  };
}
  ? Body
  : never;

type GetQuery<Path extends keyof paths> = paths[Path] extends {
  get: { parameters: { query?: infer Query } };
}
  ? NonNullable<Query>
  : never;

export type User = Schemas['UserBody'];
export type Session = Schemas['SessionBody'];
export type Asset = Schemas['Asset'];
export type AssetsPage = Schemas['AssetsPage'];
export type Price = Schemas['Price'];
export type PriceList = Schemas['PriceList'];
export type Balance = Schemas['Balance'];
export type BalanceList = Schemas['BalanceList'];
export type Transfer = Schemas['Transfer'];
export type TransferPage = Schemas['TransferPage'];
export type TransferCreated = Schemas['TransferCreated'];
export type FaucetResult = Schemas['FaucetResult'];
export type Problem = Schemas['Problem'];

export type LoginBody = PostBody<'/v1/auth/login'>;
export type SignupBody = PostBody<'/v1/auth/signup'>;
export type FaucetBody = PostBody<'/v1/faucet'>;
export type TransferBody = PostBody<'/v1/transfers'>;
export type AssetsQuery = GetQuery<'/v1/assets'>;
export type TransfersQuery = GetQuery<'/v1/transfers'>;

export const userSchema = z.object({
  id: z.string(),
  email: z.string(),
  display_name: z.string(),
  scope: z.string(),
}) satisfies z.ZodType<User>;

export const sessionSchema = z.object({
  access_token: z.string(),
  token_type: z.string(),
  expires_in: z.int(),
  user: userSchema,
}) satisfies z.ZodType<Session>;

const assetSchema = z.object({
  id: z.string().optional(),
  symbol: z.string().optional(),
  name: z.string().optional(),
  decimals: z.int().optional(),
  model: z.string().optional(),
  supply_cap: z.string().optional(),
  confirmations: z.int().optional(),
  minted_total: z.string().optional(),
}) satisfies z.ZodType<Asset>;

export const priceSchema = z.object({
  asset_id: z.string(),
  quote: z.string(),
  price: z.string(),
  as_of: z.string(),
}) satisfies z.ZodType<Price>;

const balanceSchema = z.object({
  account_id: z.string().optional(),
  asset_id: z.string().optional(),
  amount: z.string().optional(),
  sequence: z.int().optional(),
  user_id: z.string().optional(),
}) satisfies z.ZodType<Balance>;

const transferSchema = z.object({
  id: z.string().optional(),
  user_id: z.string().optional(),
  asset_id: z.string().optional(),
  amount: z.string().optional(),
  kind: z.string().optional(),
  sequence: z.int().optional(),
  created_at: z.string().optional(),
  from_account_id: z.string().optional(),
  to_account_id: z.string().optional(),
  idempotency_key: z.string().optional(),
}) satisfies z.ZodType<Transfer>;

const paginationSchema = z.object({
  style: z.string(),
  limit: z.int(),
  next_cursor: z.string().nullable(),
  has_more: z.boolean().nullable().optional(),
  page: z.int().optional(),
  total_count: z.int().nullable().optional(),
  total_pages: z.int().nullable().optional(),
}) satisfies z.ZodType<Schemas['Pagination']>;

function listSchema<Item extends z.ZodType>(item: Item) {
  return z.object({ data: z.array(item) });
}

function pageSchema<Item extends z.ZodType>(item: Item) {
  return listSchema(item).extend({ pagination: paginationSchema });
}

export const assetsPageSchema = pageSchema(
  assetSchema,
) satisfies z.ZodType<AssetsPage>;

export const priceListSchema = listSchema(
  priceSchema,
) satisfies z.ZodType<PriceList>;

export const balanceListSchema = listSchema(
  balanceSchema,
) satisfies z.ZodType<BalanceList>;

export const transferPageSchema = pageSchema(
  transferSchema,
) satisfies z.ZodType<TransferPage>;

export const transferCreatedSchema = z.object({
  transfer: transferSchema,
  replayed: z.boolean(),
}) satisfies z.ZodType<TransferCreated>;

export const faucetResultSchema = z.object({
  tx_id: z.string(),
  address: z.string(),
}) satisfies z.ZodType<FaucetResult>;

export const problemSchema = z.object({
  type: z.string(),
  title: z.string(),
  status: z.number(),
  detail: z.string().optional(),
}) satisfies z.ZodType<Problem>;
