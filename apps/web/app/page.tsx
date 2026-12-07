'use client';

import Link from 'next/link';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Shell } from '@/components/shell';
import {
  Action,
  ArrowDown,
  ArrowUp,
  AssetIcon,
  Button,
  Notice,
} from '@/components/ui';
import { errorMessage } from '@/services/api/ledger-request';
import { portfolioService } from '@/services/portfolio-service';
import { formatAmount, formatMoney, ticker } from '@/lib/format';
import { usePortfolio, type HeldAsset } from '@/lib/portfolio';
import { queryKeys } from '@/lib/react-query/queryKeys';

const faucetAmounts: Record<string, string> = {
  FAKEBTC: '0.25',
  FAKEETH: '4',
  FAKEUSD: '2500',
};

function fund(assets: HeldAsset[]) {
  return Promise.all(
    assets.map(asset =>
      portfolioService.faucet({
        asset_id: asset.id,
        amount: faucetAmounts[asset.id] ?? '1',
      }),
    ),
  );
}

export default function PortfolioPage() {
  const queryClient = useQueryClient();
  const faucet = useMutation({
    mutationFn: fund,
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.balances }),
  });
  const { holdings, total, error } = usePortfolio({
    pollWhileEmpty: faucet.isSuccess,
  });
  const empty = holdings?.every(row => Number(row.amount) === 0) ?? false;
  const funding = faucet.isPending || faucet.isSuccess;

  return (
    <Shell>
      <section className='pt-6 pb-8'>
        <p className='text-sm text-muted'>Total balance</p>
        <p className='mt-1 text-5xl font-semibold tracking-tight'>
          {holdings ? formatMoney(total) : '-'}
        </p>
      </section>

      <div className='mb-10 flex gap-8'>
        <Action href='/send' label='Send' icon={ArrowUp} />
        <Action href='/receive' label='Receive' icon={ArrowDown} />
      </div>

      {error && <Notice tone='error'>{errorMessage(error)}</Notice>}

      {empty && (
        <div className='mb-8 rounded-2xl bg-surface p-5'>
          <p className='font-semibold'>Your wallet is empty</p>
          <p className='mt-1 mb-4 text-sm text-muted'>
            {funding
              ? 'Deposits are on the way. They show here after the chain confirms them.'
              : 'Get test funds from the faucet to try sends.'}
          </p>
          {faucet.error && (
            <Notice tone='error'>{errorMessage(faucet.error)}</Notice>
          )}
          <Button
            onClick={() => faucet.mutate(holdings?.map(row => row.asset) ?? [])}
            disabled={funding}
            className='w-full'
          >
            {funding ? 'Waiting for deposits' : 'Fund with faucet'}
          </Button>
        </div>
      )}

      <h2 className='mb-2 text-sm text-muted'>Assets</h2>
      <ul>
        {holdings?.map(row => (
          <li key={row.asset.id}>
            <Link
              href={`/assets/${row.asset.id}`}
              className='-mx-3 flex items-center gap-3 rounded-xl px-3 py-3 hover:bg-surface'
            >
              <AssetIcon symbol={row.asset.symbol} />
              <span className='min-w-0 flex-1'>
                <span className='block font-medium'>{row.asset.name}</span>
                <span className='block text-sm text-muted'>
                  {formatMoney(row.price, row.quote)}
                </span>
              </span>
              <span className='text-right'>
                <span className='block font-medium'>
                  {formatMoney(row.value, row.quote)}
                </span>
                <span className='block text-sm text-muted'>
                  {formatAmount(row.amount)} {ticker(row.asset.symbol)}
                </span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </Shell>
  );
}
