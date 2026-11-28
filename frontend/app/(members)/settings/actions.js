'use server';

import { redirect } from 'next/navigation';
import { fetchWithSession } from '../../../lib/session';

export async function saveSettings(_previous, formData) {
  const name = formData.get('name');
  const email = formData.get('email');
  const currentPassword = formData.get('current_password');
  const password = formData.get('password');
  const fields = {
    name: typeof name === 'string' ? name : '',
    email: typeof email === 'string' ? email : '',
  };
  if (![name, email, currentPassword, password].every(value => typeof value === 'string')) {
    return { ...fields, error: 'Enter your account details and current password.' };
  }

  const unavailable = { ...fields, error: 'Unable to save your settings. Please try again.' };
  let response;
  try {
    response = await fetchWithSession('/api/users/me', {
      method: 'PUT',
      body: { name, email, current_password: currentPassword, password },
    });
  } catch {
    return unavailable;
  }

  if (response.status === 401) redirect('/login');
  const data = await response.json().catch(() => null);
  if (response.ok && data) {
    return { name: data.name, email: data.email, saved: true };
  }
  if ([400, 403, 409].includes(response.status) && typeof data?.msg === 'string') {
    return { ...fields, error: data.msg };
  }
  return unavailable;
}
