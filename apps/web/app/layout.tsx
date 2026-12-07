import type { Metadata } from 'next';
import type { ReactNode } from 'react';
import { Providers } from './providers';
import './globals.css';

export const metadata: Metadata = {
  title: 'Ledger',
  description: 'A wallet for the ledger API',
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang='en'>
      <body className='min-h-dvh font-sans'>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
