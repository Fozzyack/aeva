import { requireSession } from '../../../lib/session';
import { officeTurnout, voteShares } from '../sample-election';
import VoteChart from '../vote-chart';
import '../dashboard/dashboard.css';

export const metadata = { title: 'Election statistics — AEVO' };

export default async function Statistics() {
  await requireSession();
  return (
    <main className="dashboard">
      <p className="eyebrow">MEMBER AREA / SAMPLE REPORT</p>
      <h1>Election stats<span>.</span></h1>
      <p className="dashboard-intro">Compare participation across committee ballots. All figures are fictional; practice votes do not change this report.</p>
      <section className="vote-snapshot" aria-labelledby="report-title">
        <h2 id="report-title">Committee ballot report</h2>
        <p>{officeTurnout.reduce((sum, row) => sum + row.count, 0)} sample ballots across {officeTurnout.length} elections. A member can vote in more than one election.</p>
        <div className="vote-chart-grid">
          <VoteChart title="Turnout by office" rows={officeTurnout} />
          <VoteChart title="President · share of ballots" rows={voteShares} />
        </div>
        <p className="demo-note">Treasurer voting has not opened, so it is excluded from the turnout comparison.</p>
      </section>
    </main>
  );
}
