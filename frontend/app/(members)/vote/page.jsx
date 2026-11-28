import Link from 'next/link';
import { requireSession } from '../../../lib/session';
import Ballot from './ballot';
import './vote.css';

export const metadata = { title: 'Presidential ballot — AEVO' };

export default async function Vote() {
  await requireSession();
  return (
    <main>
      <section aria-labelledby="vote-title">
        <div>
          <p className="eyebrow">[ 04 ] &nbsp; COMMITTEE ELECTIONS</p>
          <h1 id="vote-title">Your vote<span>.</span></h1>
          <p className="intro">Choose who you’d like to represent AEVO as committee president. This is a practice ballot: nothing is sent or saved.</p>
          <Link href="/dashboard">← Back to ballots</Link>
        </div>
        <Ballot />
      </section>
    </main>
  );
}
