import { getBackendURL } from '../../../lib/backend';

export async function POST(request) {
  const headers = new Headers({ 'Cache-Control': 'no-store' });
  try {
    const contentType = request.headers.get('content-type');
    const backend = await fetch(new URL('/api/login', getBackendURL()), {
      method: 'POST',
      headers: contentType ? { 'Content-Type': contentType } : {},
      body: request.body,
      duplex: 'half',
      cache: 'no-store',
      redirect: 'error',
      signal: AbortSignal.timeout(5000),
    });

    const responseType = backend.headers.get('content-type');
    if (responseType) headers.set('Content-Type', responseType);
    if (backend.ok) {
      for (const cookie of backend.headers.getSetCookie()) {
        headers.append('Set-Cookie', cookie);
      }
    }
    return new Response(backend.body, { status: backend.status, headers });
  } catch {
    return Response.json({ msg: 'Login is temporarily unavailable. Please try again.' }, { status: 502, headers });
  }
}
