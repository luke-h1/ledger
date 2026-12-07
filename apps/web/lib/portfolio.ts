'use client';

import { markToMarket } from '@ledger/money';
import { useQuery } from '@tanstack/react-query';
import { assetsService, type Asset } from '@/services/assets-service';
import { portfolioService } from '@/services/portfolio-service';
import { queryKeys } from './react-query/queryKeys';

export interface HeldAsset {
  id: string;
  symbol: string;
  name: string;
  confirmations?: number;
}

export interface Holding {
  asset: HeldAsset;
  amount: string;
  price: string;
  quote: string;
  value: string;
}

function heldAssets(assets: Asset[]): HeldAsset[] {
  return assets.flatMap(({ id, symbol, name, confirmations }) =>
    id
      ? [
          {
            id,
            symbol: symbol ?? id,
            name: name ?? symbol ?? id,
            confirmations,
          },
        ]
      : [],
  );
}

export function usePortfolio({ pollWhileEmpty = false } = {}) {
  const assets = useQuery({
    queryKey: queryKeys.assets,
    queryFn: ({ signal }) => assetsService.list(signal),
  });
  const prices = useQuery({
    queryKey: queryKeys.prices,
    queryFn: ({ signal }) => assetsService.prices(signal),
  });
  const balances = useQuery({
    queryKey: queryKeys.balances,
    queryFn: ({ signal }) => portfolioService.balances(signal),
    refetchInterval: query =>
      pollWhileEmpty &&
      query.state.data?.every(row => Number(row.amount ?? '0') === 0)
        ? 3000
        : false,
  });

  const error = assets.error ?? prices.error ?? balances.error;
  if (!assets.data || !prices.data || !balances.data) {
    return { holdings: undefined, total: 0, error };
  }

  const list = heldAssets(assets.data);
  const held = new Map(
    balances.data.map(row => [row.asset_id, row.amount ?? '0']),
  );
  const rows = list.map(asset => ({
    asset_id: asset.id,
    amount: held.get(asset.id) ?? '0',
  }));

  const holdings: Holding[] = markToMarket(rows, prices.data).map(
    (position, i) => ({
      asset: list[i],
      amount: position.amount,
      price: position.price,
      quote: position.quote || 'USD',
      value: position.value,
    }),
  );
  holdings.sort((a, b) => Number(b.value) - Number(a.value));

  const total = holdings.reduce((sum, row) => sum + Number(row.value), 0);
  return { holdings, total, error };
}
