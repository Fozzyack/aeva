import 'server-only';

export function getBackendURL() {
  const url = new URL(process.env.BACKEND_URL);
  if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password) {
    throw new Error('BACKEND_URL must be an HTTP(S) URL without credentials');
  }
  return url;
}
