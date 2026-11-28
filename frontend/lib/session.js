import 'server-only';
import { cache } from 'react';
import { cookies } from 'next/headers';
import { redirect } from 'next/navigation';
import { getBackendURL } from './backend';

export async function fetchWithSession(path, { method = 'GET', body } = {}) {
  const token = (await cookies()).get('__Host-session')?.value;
  if (!token) return new Response(null, { status: 401 });

  const headers = { Cookie: `__Host-session=${encodeURIComponent(token)}` };
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  return fetch(new URL(path, getBackendURL()), {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: 'no-store',
    redirect: 'error',
    signal: AbortSignal.timeout(5000),
  });
}

const sessionStatus = cache(async () => (await fetchWithSession('/api/session')).status);

export async function hasSession() {
  return (await sessionStatus().catch(() => null)) === 204;
}

export async function requireSession() {
  const status = await sessionStatus();
  if (status === 401) redirect('/login');
  if (status !== 204) throw new Error('Unable to verify member session');
}
