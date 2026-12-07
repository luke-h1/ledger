'use client';

import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Suspense, useState, type FormEvent } from 'react';
import { Shell } from '@/components/shell';
import { Button, Field, Notice } from '@/components/ui';
import { errorMessage } from '@/services/api/ledger-request';
import {
  transfersService,
  type TransferBody,
} from '@/services/transfers-service';
import { formatAmount, ticker } from '@/lib/format';
import { usePortfolio } from '@/lib/portfolio';
import { queryKeys } from '@/lib/react-query/queryKeys';

const decimal = /^\d+(\.\d+)?$/;

function SendForm() {
  const params = useSearchParams();
  const { holdings } = usePortfolio();
  const [assetId, setAssetId] = useState(params.get('asset') ?? '');
  const [amount, setAmount] = useState('');
  const [recipient, setRecipient] = useState('');
  const [idempotencyKey, setIdempotencyKey] = useState(() =>
    crypto.randomUUID(),
  );
  const queryClient = useQueryClient();
  const create = useMutation({
    mutationFn: (body: TransferBody) =>
      transfersService.create(body, idempotencyKey),
    onSuccess: () => {
      setAmount('');
      setRecipient('');
      setIdempotencyKey(crypto.randomUUID());
      void queryClient.invalidateQueries({ queryKey: queryKeys.balances });
      void queryClient.invalidateQueries({ queryKey: queryKeys.transfers });
    },
  });
  const sent = create.isSuccess ? create.variables : undefined;

  const selected =
    holdings?.find(row => row.asset.id === assetId) ?? holdings?.[0];
  const valid =
    selected !== undefined &&
    decimal.test(amount) &&
    Number(amount) > 0 &&
    recipient.trim() !== '';

  function submit(event: FormEvent) {
    event.preventDefault();
    if (selected) {
      create.mutate({
        asset_id: selected.asset.id,
        amount,
        to_user_id: recipient.trim(),
      });
    }
  }

  if (sent) {
    return (
      <div className='pt-6'>
        <p className='text-4xl font-semibold tracking-tight'>
          {formatAmount(sent.amount)} {ticker(sent.asset_id)}
        </p>
        <Notice tone='success'>Sent</Notice>
        <div className='mt-8 flex gap-3'>
          <Button variant='secondary' onClick={() => create.reset()}>
            Send more
          </Button>
          <Link
            href='/activity'
            className='grid h-12 place-items-center rounded-full bg-accent px-6 text-[15px] font-semibold'
          >
            View activity
          </Link>
        </div>
      </div>
    );
  }

  return (
    <form onSubmit={submit} className='space-y-5'>
      <div>
        <span className='mb-2 block text-sm text-muted'>Asset</span>
        <div className='flex flex-wrap gap-2'>
          {holdings?.map(row => (
            <button
              key={row.asset.id}
              type='button'
              onClick={() => setAssetId(row.asset.id)}
              className={`h-10 rounded-full px-4 text-sm font-medium ${
                row.asset.id === selected?.asset.id
                  ? 'bg-accent text-white'
                  : 'bg-raised text-muted hover:text-white'
              }`}
            >
              {ticker(row.asset.symbol)}
            </button>
          ))}
        </div>
        {selected && (
          <p className='mt-2 text-sm text-muted'>
            Available {formatAmount(selected.amount)}{' '}
            {ticker(selected.asset.symbol)}
          </p>
        )}
      </div>
      <Field
        label='Amount'
        inputMode='decimal'
        placeholder='0.00'
        value={amount}
        onChange={e => setAmount(e.target.value)}
        className='text-2xl font-semibold'
      />
      <Field
        label='Recipient user ID'
        placeholder='00000000-0000-0000-0000-000000000000'
        value={recipient}
        onChange={e => setRecipient(e.target.value)}
        spellCheck={false}
        className='font-mono text-sm'
      />
      {create.error && (
        <Notice tone='error'>{errorMessage(create.error)}</Notice>
      )}
      <Button
        type='submit'
        disabled={!valid || create.isPending}
        className='w-full'
      >
        {create.isPending ? 'Sending' : 'Send'}
      </Button>
    </form>
  );
}

export default function SendPage() {
  return (
    <Shell back='/' title='Send'>
      <Suspense>
        <SendForm />
      </Suspense>
    </Shell>
  );
}
