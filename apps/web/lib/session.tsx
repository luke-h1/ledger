'use client';

import {
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';
import { createContext, use, type ReactNode } from 'react';
import { authService, type Session, type User } from '@/services/auth-service';
import { queryKeys } from './react-query/queryKeys';
import {
  renewSessionToken,
  setSessionRenewer,
  setSessionToken,
} from './session-token';

interface SessionState {
  user: User | null;
  ready: boolean;
  signIn: (session: Session) => void;
  signOut: () => void;
}

const SessionContext = createContext<SessionState | null>(null);

setSessionRenewer(() =>
  authService.refresh().then(
    session => session.access_token,
    () => null,
  ),
);

async function restore() {
  await renewSessionToken();
  return authService.me().catch(() => null);
}

function dropUserData(queryClient: QueryClient) {
  queryClient.removeQueries({
    predicate: query => query.queryKey[0] !== queryKeys.me[0],
  });
}

export function SessionProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const me = useQuery({
    queryKey: queryKeys.me,
    queryFn: restore,
    retry: false,
  });

  const signOut = useMutation({
    mutationFn: authService.logout,
    onSuccess: () => {
      setSessionToken(null);
      dropUserData(queryClient);
      queryClient.setQueryData(queryKeys.me, null);
    },
  });

  const value: SessionState = {
    user: me.data ?? null,
    ready: !me.isPending,
    signIn: session => {
      setSessionToken(session.access_token);
      dropUserData(queryClient);
      queryClient.setQueryData(queryKeys.me, session.user);
    },
    signOut: () => signOut.mutate(),
  };

  return <SessionContext value={value}>{children}</SessionContext>;
}

export function useSession() {
  const state = use(SessionContext);
  if (!state) {
    throw new Error('useSession needs a SessionProvider');
  }
  return state;
}
