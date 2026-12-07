import { ledgerRequest, ledgerSend } from './api/ledger-request';
import {
  sessionSchema,
  userSchema,
  type LoginBody,
  type Session,
  type SignupBody,
  type User,
} from './schemas';

export type { Session, User } from './schemas';

export const authService = {
  login: (body: LoginBody): Promise<Session> =>
    ledgerRequest(sessionSchema, '/v1/auth/login', {
      method: 'POST',
      auth: 'none',
      body,
    }),

  signup: (body: SignupBody): Promise<Session> =>
    ledgerRequest(sessionSchema, '/v1/auth/signup', {
      method: 'POST',
      auth: 'none',
      body,
    }),

  refresh: (): Promise<Session> =>
    ledgerRequest(sessionSchema, '/v1/auth/refresh', {
      method: 'POST',
      auth: 'none',
    }),

  logout: (): Promise<void> =>
    ledgerSend('/v1/auth/logout', { method: 'POST', auth: 'none' }),

  me: (): Promise<User> => ledgerRequest(userSchema, '/v1/me'),
};
