'use client';

import { useQuery } from '@tanstack/react-query';
import { useParams } from 'next/navigation';
import { Shell } from '@/components/shell';
import { Action, ArrowDown, ArrowUp, AssetIcon, Notice } from '@/components/ui';
import { formatAmount, formatDate, formatMoney, ticker } from '@/lib/format';
import { usePortfolio } from '@/lib/portfolio';
import { assetsService } from '@/services/assets-service';
import { queryKeys } from '@/lib/react-query/queryKeys';
import { errorMessage } from '@/services/api/ledger-request';

export default function AssetPage() {
  const { id } = useParams<{ id: string }>();
  const { holdings, error } = usePortfolio();
  const price = useQuery({
    queryKey: queryKeys.price(id),
    queryFn: ({ signal }) => assetsService.price(id, signal),
  });
  const holding = holdings?.find(row => row.asset.id === id);

  return (
    <Shell back='/'>
      {error && <Notice tone='error'>{errorMessage(error)}</Notice>}
      {holdings && !holding && <Notice>Unknown asset.</Notice>}
      {holding && (
        <>
          <div className='flex items-center gap-3 pt-2'>
            <AssetIcon symbol={holding.asset.symbol} />
            <div>
              <p className='font-medium'>{holding.asset.name}</p>
              <p className='text-sm text-muted'>
                {ticker(holding.asset.symbol)}
              </p>
            </div>
          </div>

          <section className='pt-8 pb-8'>
            <p className='text-5xl font-semibold tracking-tight'>
              {formatMoney(price.data?.price ?? holding.price, holding.quote)}
            </p>
            {price.data && (
              <p className='mt-2 text-sm text-muted'>
                As of {formatDate(price.data.as_of)}
              </p>
            )}
          </section>

          <div className='mb-10 flex gap-8'>
            <Action
              href={`/send?asset=${encodeURIComponent(id)}`}
              label='Send'
              icon={ArrowUp}
            />
            <Action href='/receive' label='Receive' icon={ArrowDown} />
          </div>

          <h2 className='mb-2 text-sm text-muted'>Your balance</h2>
          <div className='flex items-center justify-between border-t border-line py-4'>
            <span>
              {formatAmount(holding.amount)} {ticker(holding.asset.symbol)}
            </span>
            <span className='font-medium'>
              {formatMoney(holding.value, holding.quote)}
            </span>
          </div>
          {holding.asset.confirmations !== undefined && (
            <div className='flex items-center justify-between border-t border-line py-4 text-sm'>
              <span className='text-muted'>Deposit confirmations</span>
              <span>{holding.asset.confirmations}</span>
            </div>
          )}
        </>
      )}
    </Shell>
  );
}
