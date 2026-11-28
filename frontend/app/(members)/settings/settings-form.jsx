'use client';

import { useActionState } from 'react';
import { saveSettings } from './actions';

export default function SettingsForm({ name, email }) {
  const [state, action, pending] = useActionState(saveSettings, { name, email });

  return (
    <form action={action} className="settings-form">
      <fieldset disabled={pending}>
        <legend>Profile</legend>
        <label htmlFor="settings-name">Full name</label>
        <input disabled id="settings-name" name="name" autoComplete="name" defaultValue={state.name} required />
        <label disabled htmlFor="settings-email">Email address</label>
        <input id="settings-email" name="email" type="email" autoComplete="username" defaultValue={state.email} required />
      </fieldset>
      <fieldset disabled={pending}>
        <legend>Password</legend>
        <label htmlFor="settings-current-password">Current password</label>
        <input id="settings-current-password" name="current_password" type="password" autoComplete="current-password" aria-describedby="current-password-help" required />
        <p id="current-password-help" className="settings-help">Required to save any changes.</p>
        <label htmlFor="settings-password">New password (optional)</label>
        <input id="settings-password" name="password" type="password" autoComplete="new-password" aria-describedby="new-password-help" />
        <p id="new-password-help" className="settings-help">Use at least 12 characters, or leave blank to keep your current password.</p>
      </fieldset>
      <button type="submit" disabled={pending}>{pending ? 'Saving…' : 'Save changes'}</button>
      <div role="alert">{!pending && state.error}</div>
      <div role="status">{!pending && state.saved && 'Settings saved.'}</div>
    </form>
  );
}
