import './vote-chart.css';

export default function VoteChart({ title, rows }) {
  return (
    <figure className="vote-chart">
      <figcaption>{title}</figcaption>
      <ul>{rows.map(({ label, count, base }) => {
        const percent = Math.round(count / base * 100);
        return <li key={label}>
          <div className="vote-chart-label"><strong>{label}</strong><span>{count} of {base} · {percent}%</span></div>
          <div className="vote-chart-track" aria-hidden="true"><i style={{ width: `${percent}%` }} /></div>
        </li>;
      })}</ul>
    </figure>
  );
}
