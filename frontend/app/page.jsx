import Link from 'next/link';
import { hasSession } from '../lib/session';

export const metadata = {
  title: 'AEVO — Member elections',
  description: 'The voting platform for AEVO members to elect their president and committee.',
};

function BallotIllustration() {
  return (
    <figure>
      <div className="plate">
        <div className="plate-label">FIG. 01 <b>/</b> MEMBER BALLOT</div>
        <svg className="drawing" viewBox="0 0 480 440" role="img" aria-labelledby="ballot-title">
          <title id="ballot-title">A marked ballot paper entering a ballot box</title>
          <defs>
            <pattern id="hatch" width="7" height="7" patternUnits="userSpaceOnUse" patternTransform="rotate(35)">
              <path d="M0 0V7" stroke="currentColor" strokeWidth="2" />
            </pattern>
          </defs>
          <g stroke="currentColor" strokeWidth="3" strokeLinejoin="round">
            <path d="m82 249 97-53 219 43-100 57z" fill="var(--lime)" />
            <path d="m82 249 216 47v102L82 346z" fill="var(--lime)" />
            <path d="m298 296 100-57v101l-100 58z" fill="url(#hatch)" />
            <path d="m162 238 12-7 149 31-12 7z" fill="currentColor" />
            <path d="m175 235-25-142 133 27 25 143z" fill="var(--paper)" />
            <path d="m173 123 21 4 4 22-21-4z" fill="none" />
            <path d="m178 132 7 9 13-20" fill="none" strokeWidth="4" />
            <path d="m205 134 56 12m-54-3 36 8m-66 12 86 18m-84-7 67 14" fill="none" />
          </g>
        </svg>
        <div className="scale" aria-hidden="true" />
      </div>
      <figcaption><strong>AEVO</strong><span>COMMITTEE ELECTIONS</span></figcaption>
    </figure>
  );
}

export default async function Home() {
  const signedIn = await hasSession();
  return (
    <main>
      <section aria-labelledby="title">
        <div className="copy">
          <p className="eyebrow">[ 01 ] &nbsp; MEMBER ELECTIONS</p>
          <h1 id="title">Members<br />decide<span>.</span></h1>
          <p className="intro">Who represents you at AEVO? Vote for your president and the other members of your committee.</p>
          <Link href={signedIn ? '/dashboard' : '/login'}>
            {signedIn ? 'Member dashboard' : 'Member login'} <span aria-hidden="true">↗</span>
          </Link>
        </div>
        <BallotIllustration />
      </section>
    </main>
  );
}
