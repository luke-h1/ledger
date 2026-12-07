import Link from 'next/link';
import type {
  ButtonHTMLAttributes,
  InputHTMLAttributes,
  ReactNode,
} from 'react';
import { ticker } from '@/lib/format';

const buttonStyles = {
  primary: 'bg-accent text-white hover:bg-accent/90',
  secondary: 'bg-raised text-white hover:bg-line',
};

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: keyof typeof buttonStyles;
}

export function Button({
  variant = 'primary',
  className = '',
  ...props
}: ButtonProps) {
  return (
    <button
      className={`h-12 rounded-full px-6 text-[15px] font-semibold transition-colors disabled:opacity-40 ${buttonStyles[variant]} ${className}`}
      {...props}
    />
  );
}

interface FieldProps extends InputHTMLAttributes<HTMLInputElement> {
  label: string;
}

export function Field({ label, className = '', ...props }: FieldProps) {
  return (
    <label className='block'>
      <span className='mb-2 block text-sm text-muted'>{label}</span>
      <input
        className={`h-12 w-full rounded-xl border border-line bg-surface px-4 text-[15px] outline-none placeholder:text-muted/60 focus:border-accent ${className}`}
        {...props}
      />
    </label>
  );
}

export function AssetIcon({ symbol }: { symbol: string }) {
  return (
    <span className='grid size-10 shrink-0 place-items-center rounded-full bg-raised text-xs font-semibold'>
      {ticker(symbol).slice(0, 3)}
    </span>
  );
}

export function Action({
  href,
  label,
  icon,
}: {
  href: string;
  label: string;
  icon: ReactNode;
}) {
  return (
    <Link href={href} className='flex flex-col items-center gap-2'>
      <span className='grid size-12 place-items-center rounded-full bg-accent text-white'>
        {icon}
      </span>
      <span className='text-xs text-muted'>{label}</span>
    </Link>
  );
}

export function Notice({
  tone = 'muted',
  children,
}: {
  tone?: 'muted' | 'error' | 'success';
  children: ReactNode;
}) {
  const color = { muted: 'text-muted', error: 'text-down', success: 'text-up' };
  return <p className={`text-sm ${color[tone]}`}>{children}</p>;
}

export const ArrowUp = (
  <svg
    viewBox='0 0 24 24'
    className='size-5'
    fill='none'
    stroke='currentColor'
    strokeWidth='2.2'
    strokeLinecap='round'
    strokeLinejoin='round'
  >
    <path d='M12 19V5M5 12l7-7 7 7' />
  </svg>
);

export const ArrowDown = (
  <svg
    viewBox='0 0 24 24'
    className='size-5'
    fill='none'
    stroke='currentColor'
    strokeWidth='2.2'
    strokeLinecap='round'
    strokeLinejoin='round'
  >
    <path d='M12 5v14M19 12l-7 7-7-7' />
  </svg>
);
