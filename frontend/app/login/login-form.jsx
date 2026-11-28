'use client';

import { useState } from 'react';

export default function LoginForm() {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState('');

  async function handleSubmit(event) {
    event.preventDefault();
    if (pending) return;

    const form = event.currentTarget;
    const { email, password } = Object.fromEntries(new FormData(form));
    setError('');
    setPending(true);

    try {
      const response = await fetch('/api/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password }),
      });
      if (!response.ok) {
        const body = await response.json().catch(() => null);
        setError(body?.msg || 'Unable to log in. Please try again.');
        setPending(false);
        return;
      }

      form.reset();
      // Reload the shared layout with the newly set session cookie.
      window.location.replace('/dashboard');
    } catch {
      setError('Unable to log in. Please try again.');
      setPending(false);
    }
  }

  return (
    <form method="post" onSubmit={handleSubmit}>
      <fieldset className="login-panel" disabled={pending}>
        <legend>Log in</legend>
        <label htmlFor="email">Email address</label>
        <input type="email" id="email" name="email" autoComplete="username" placeholder="you@example.com" required />
        <label htmlFor="password">Password</label>
        <input type="password" id="password" name="password" autoComplete="current-password" required />
        <button type="submit">{pending ? 'Logging in…' : 'Log in'} <span aria-hidden="true">↗</span></button>
        <div role="alert">{error}</div>
      </fieldset>
    </form>
  );
}
