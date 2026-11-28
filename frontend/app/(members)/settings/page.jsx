import { redirect } from 'next/navigation';
import { fetchWithSession } from '../../../lib/session';
import SettingsForm from './settings-form';
import './settings.css';

export const metadata = { title: 'Account settings — AEVO' };

const memberDate = new Intl.DateTimeFormat('en', { dateStyle: 'long', timeZone: 'UTC' });

export default async function Settings() {
  const response = await fetchWithSession('/api/users/me');
  if (response.status === 401) redirect('/login');
  if (!response.ok) throw new Error('Unable to load account settings');
  const { id, name, email, role, created_at } = await response.json();

  return (
    <main className="settings">
      <p className="eyebrow">MEMBER ACCOUNT</p>
      <h1>Account settings<span>.</span></h1>
      <p className="settings-intro">Update your name, email address, or password.</p>
      <div className="settings-grid">
        <SettingsForm name={name} email={email} />
        <aside className="settings-details" aria-labelledby="account-details">
          <h2 id="account-details">Account details</h2>
          <dl>
            <dt>Member ID</dt>
            <dd>{id}</dd>
            <dt>Member since</dt>
            <dd><time dateTime={created_at}>{memberDate.format(new Date(created_at))}</time></dd>
            {role && <><dt>Role</dt><dd>{role}</dd></>}
          </dl>
        </aside>
      </div>
    </main>
  );
}
