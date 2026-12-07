'use client';

import { useMutation } from '@tanstack/react-query';
import { useRouter } from 'next/navigation';
import { useEffect, useState, type FormEvent } from 'react';
import { Button, Field, Notice } from '@/components/ui';
import { errorMessage } from '@/services/api/ledger-request';
import { authService } from '@/services/auth-service';
import { useSession } from '@/lib/session';

export default function LoginPage() {
  const { user, signIn } = useSession();
  const router = useRouter();
  const [mode, setMode] = useState<'login' | 'signup'>('login');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [displayName, setDisplayName] = useState('');
  const authenticate = useMutation({
    mutationFn: () =>
      mode === 'login'
        ? authService.login({ email, password })
        : authService.signup({ email, password, display_name: displayName }),
    onSuccess: signIn,
  });

  useEffect(() => {
    if (user) {
      router.replace('/');
    }
  }, [user, router]);

  function submit(event: FormEvent) {
    event.preventDefault();
    authenticate.mutate();
  }

  const signingUp = mode === 'signup';

  return (
    <main className='mx-auto flex min-h-dvh max-w-sm flex-col justify-center px-5'>
      <h1 className='text-3xl font-semibold'>
        {signingUp ? 'Create account' : 'Welcome back'}
      </h1>
      <p className='mt-2 mb-8 text-muted'>
        {signingUp ? 'Open a ledger wallet.' : 'Sign in to your wallet.'}
      </p>
      <form onSubmit={submit} className='space-y-4'>
        {signingUp && (
          <Field
            label='Display name'
            value={displayName}
            onChange={e => setDisplayName(e.target.value)}
            autoComplete='nickname'
            required
          />
        )}
        <Field
          label='Email'
          type='email'
          value={email}
          onChange={e => setEmail(e.target.value)}
          autoComplete='email'
          required
        />
        <Field
          label='Password'
          type='password'
          value={password}
          onChange={e => setPassword(e.target.value)}
          autoComplete={signingUp ? 'new-password' : 'current-password'}
          required
        />
        {authenticate.error && (
          <Notice tone='error'>{errorMessage(authenticate.error)}</Notice>
        )}
        <Button
          type='submit'
          disabled={authenticate.isPending}
          className='mt-2 w-full'
        >
          {signingUp ? 'Sign up' : 'Sign in'}
        </Button>
      </form>
      <button
        onClick={() => {
          setMode(signingUp ? 'login' : 'signup');
          authenticate.reset();
        }}
        className='mt-6 text-sm text-muted hover:text-white'
      >
        {signingUp ? 'Have an account? Sign in' : 'New here? Create an account'}
      </button>
    </main>
  );
}
