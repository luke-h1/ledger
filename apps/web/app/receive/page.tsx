'use client';

import { useState } from 'react';
import { Shell } from '@/components/shell';
import { Button, Notice } from '@/components/ui';
import { useSession } from '@/lib/session';

export default function ReceivePage() {
  const { user } = useSession();
  const [copied, setCopied] = useState(false);

  function copy(id: string) {
    void navigator.clipboard.writeText(id).then(() => setCopied(true));
  }

  return (
    <Shell back='/' title='Receive'>
      <p className='mb-6 text-muted'>
        Share your user ID. Others use it to send you any asset on the ledger.
      </p>
      {user && (
        <>
          <div className='mb-6 rounded-2xl bg-surface p-5'>
            <p className='mb-2 text-sm text-muted'>Your user ID</p>
            <p className='font-mono text-[15px] break-all'>{user.id}</p>
          </div>
          <Button onClick={() => copy(user.id)} className='w-full'>
            {copied ? 'Copied' : 'Copy user ID'}
          </Button>
          <div className='mt-4'>
            <Notice>Signed in as {user.email}</Notice>
          </div>
        </>
      )}
    </Shell>
  );
}
