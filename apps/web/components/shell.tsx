'use client';

import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { useEffect, type ReactNode } from 'react';
import { useSession } from '@/lib/session';

const tabs = [
  { href: '/', label: 'Home' },
  { href: '/activity', label: 'Activity' },
];

export function Shell({
  title,
  back,
  children,
}: {
  title?: string;
  back?: string;
  children: ReactNode;
}) {
  const { user, ready, signOut } = useSession();
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    if (ready && !user) {
      router.replace('/login');
    }
  }, [ready, user, router]);

  if (!user) {
    return null;
  }

  return (
    <div className='mx-auto flex min-h-dvh max-w-md flex-col px-5 pb-10'>
      <header className='flex h-16 items-center justify-between'>
        {back ? (
          <Link href={back} className='text-sm text-muted hover:text-white'>
            Back
          </Link>
        ) : (
          <nav className='flex gap-5 text-sm'>
            {tabs.map(tab => (
              <Link
                key={tab.href}
                href={tab.href}
                className={
                  pathname === tab.href
                    ? 'font-semibold text-white'
                    : 'text-muted hover:text-white'
                }
              >
                {tab.label}
              </Link>
            ))}
          </nav>
        )}
        <button
          onClick={signOut}
          className='text-sm text-muted hover:text-white'
        >
          Sign out
        </button>
      </header>
      {title && <h1 className='mb-6 text-2xl font-semibold'>{title}</h1>}
      {children}
    </div>
  );
}
