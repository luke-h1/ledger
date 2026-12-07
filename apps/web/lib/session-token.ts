const storageKey = 'ledger.access_token';

type Renewer = () => Promise<string | null>;

let token: string | null | undefined;
let renewer: Renewer = () => Promise.resolve(null);
let renewing: Promise<string | null> | null = null;

function stored() {
  if (token === undefined) {
    token =
      typeof window === 'undefined' ? null : sessionStorage.getItem(storageKey);
  }
  return token;
}

export function setSessionToken(next: string | null) {
  token = next;
  if (next === null) {
    sessionStorage.removeItem(storageKey);
  } else {
    sessionStorage.setItem(storageKey, next);
  }
}

export function setSessionRenewer(next: Renewer) {
  renewer = next;
}

export function renewSessionToken() {
  renewing ??= renewer()
    .then(next => {
      if (next) {
        setSessionToken(next);
      }
      return next;
    })
    .finally(() => {
      renewing = null;
    });
  return renewing;
}

export async function getSessionToken() {
  await renewing;
  return stored();
}
