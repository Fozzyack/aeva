import 'server-only';
import { cookies } from 'next/headers';
import { redirect } from 'next/navigation';
import { getBackendURL } from './backend';

export async function requireSession() {
  const token = (await cookies()).get('__Host-session')?.value;
  if (!token) redirect('/login');

  const response = await fetch(new URL('/api/session', getBackendURL()), {
    headers: { Cookie: `__Host-session=${encodeURIComponent(token)}` },
    cache: 'no-store',
    redirect: 'error',
    signal: AbortSignal.timeout(5000),
  });
  if (response.status === 401) redirect('/login');
  if (response.status !== 204) throw new Error('Unable to verify member session');
}
