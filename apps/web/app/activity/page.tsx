'use client';

import { useInfiniteQuery } from '@tanstack/react-query';
import { Shell } from '@/components/shell';
import { AssetIcon, Button, Notice } from '@/components/ui';
import { errorMessage } from '@/services/api/ledger-request';
import { transfersService } from '@/services/transfers-service';
import { queryKeys } from '@/lib/react-query/queryKeys';
import { formatAmount, formatDate, ticker } from '@/lib/format';

const incoming = new Set(['mint', 'deposit']);

const labels: Record<string, string> = {
  transfer: 'Sent',
  mint: 'Minted',
  deposit: 'Deposit',
  reversal: 'Reversal',
};

function label(kind: string) {
  return labels[kind] ?? kind.charAt(0).toUpperCase() + kind.slice(1);
}

export default function ActivityPage() {
  const transfers = useInfiniteQuery({
    queryKey: queryKeys.transfers,
    queryFn: ({ pageParam }) => transfersService.list(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: page =>
      page.pagination.has_more ? page.pagination.next_cursor : null,
  });
  const rows = transfers.data?.pages.flatMap(page => page.data) ?? [];

  return (
    <Shell title='Activity'>
      {transfers.error && (
        <Notice tone='error'>{errorMessage(transfers.error)}</Notice>
      )}
      {transfers.isSuccess && rows.length === 0 && (
        <Notice>No activity yet.</Notice>
      )}
      <ul>
        {rows.map((row, index) => {
          const kind = row.kind ?? 'transfer';
          const symbol = row.asset_id ?? '';
          const credit = incoming.has(kind);
          return (
            <li key={row.id ?? index} className='flex items-center gap-3 py-3'>
              <AssetIcon symbol={symbol} />
              <span className='min-w-0 flex-1'>
                <span className='block font-medium'>{label(kind)}</span>
                {row.created_at && (
                  <span className='block text-sm text-muted'>
                    {formatDate(row.created_at)}
                  </span>
                )}
              </span>
              <span
                className={`font-medium ${credit ? 'text-up' : 'text-down'}`}
              >
                {credit ? '+' : '-'}
                {formatAmount(row.amount ?? '0')} {ticker(symbol)}
              </span>
            </li>
          );
        })}
      </ul>
      {transfers.hasNextPage && (
        <Button
          variant='secondary'
          disabled={transfers.isFetchingNextPage}
          onClick={() => void transfers.fetchNextPage()}
          className='mt-4 w-full'
        >
          {transfers.isFetchingNextPage ? 'Loading' : 'Load more'}
        </Button>
      )}
    </Shell>
  );
}
