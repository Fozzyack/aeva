import { redirect } from 'next/navigation';
import { hasSession } from '../../lib/session';
import LoginForm from './login-form';

export const metadata = { title: 'Log in — AEVO' };

export default async function Login() {
  if (await hasSession()) redirect('/dashboard');
  return (
    <main>
      <section className="login-page" aria-labelledby="login-title">
        <div>
          <p className="eyebrow">[ 02 ] &nbsp; MEMBER ACCESS</p>
          <h1 id="login-title">Welcome back<span>.</span></h1>
          <p className="intro">Log in with your member email address and password.</p>
        </div>
        <LoginForm />
      </section>
    </main>
  );
}
