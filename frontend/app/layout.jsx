import Link from 'next/link';
import { hasSession } from '../lib/session';
import './globals.css';
import './account.css';

export const metadata = { title: 'AEVO — Electric mobility in Australia' };
export const viewport = { themeColor: '#f4f3ec' };

export default async function RootLayout({ children }) {
  const signedIn = await hasSession();
  return (
    <html lang="en-AU">
      <body>
        <header>
          <Link href="/" className="brand" aria-label="AEVO home">
            <svg viewBox="0 0 40 30" aria-hidden="true"><path d="M0 28 13 2h8L8 28zm12 0L25 2h8L20 28zm12 0 10-20 6 20z" /></svg>AEVO
          </Link>
          <nav aria-label="Main navigation">
            <span className="tag"><i /> AUSTRALIA</span>
            {!signedIn && <Link href="/login" className="nav-link">Log in ↗</Link>}
          </nav>
        </header>
        {children}
      </body>
    </html>
  );
}
