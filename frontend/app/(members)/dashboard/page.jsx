import Link from 'next/link';
import { requireSession } from '../../../lib/session';
import { presidentialCandidates, voteShares, turnout } from '../sample-election';
import VoteChart from '../vote-chart';
import './dashboard.css';

export const metadata = { title: 'Member dashboard — AEVO' };

const ballots = [
  { office: 'President', status: 'Open', note: 'Choose one representative from the sample shortlist.', candidates: presidentialCandidates },
  { office: 'Treasurer', status: 'Upcoming', note: 'The shortlist will appear when nominations close.' },
  { office: 'Secretary', status: 'Closed', note: 'Voting has ended. Sample result: Sam Nguyen elected.' },
];

export default async function Dashboard() {
  await requireSession();
  return (
    <main className="dashboard">
      <div className="dashboard-masthead">
        <div>
          <p className="eyebrow">[ 03 ] &nbsp; MEMBER DASHBOARD</p>
          <h1>Your ballots<span>.</span></h1>
          <p className="dashboard-intro">Follow your committee elections and see who’s standing for office.</p>
          <Link className="dashboard-stats-link" href="/stats">View election statistics <span aria-hidden="true">↗</span></Link>
        </div>
        <aside className="ballot-tally" aria-label="Ballot overview">
          <strong>{String(ballots.filter(ballot => ballot.status === 'Open').length).padStart(2, '0')}</strong>
          <span>Open now</span>
          <small>{ballots.length} ballots on file</small>
        </aside>
      </div>
      <div className="ballot-register">
        <h2>Committee elections <small>Demo register</small></h2>
        {ballots.map(({ office, status, note, candidates }, index) => (
          <details key={office} open={index === 0}>
            <summary>
              <span className="ballot-id">0{index + 1}</span>
              <strong>{office}</strong>
              <span className={'ballot-status ' + (status === 'Open' ? 'open' : '')}>{status}</span>
              <span className="disclosure" aria-hidden="true" />
            </summary>
            <div className="ballot-info">
              <p>{note}</p>
              {candidates && <div className="ballot-shortlist">
                <h3>Candidate shortlist</h3>
                <ul>{candidates.map(name => <li key={name}>{name}</li>)}</ul>
              </div>}
              {status === 'Open' && <Link href="/vote">Open sample ballot <span aria-hidden="true">↗</span></Link>}
            </div>
          </details>
        ))}
      </div>
      <section className="vote-snapshot" aria-labelledby="current-vote">
        <h2 id="current-vote">Current vote: President</h2>
        <p>Sample snapshot · {turnout.count} ballots from {turnout.base} eligible members.</p>
        <div className="vote-chart-grid">
          <VoteChart title="Candidate share of ballots" rows={voteShares} />
          <VoteChart title="Member turnout" rows={[turnout]} />
        </div>
      </section>
      <p className="demo-note">Preview only. These elections and candidates are fictional; no votes are collected.</p>
    </main>
  );
}
