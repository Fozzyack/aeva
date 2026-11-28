'use client';

import { useState } from 'react';
import { presidentialCandidates } from '../sample-election';

export default function Ballot() {
  const [choice, setChoice] = useState('');
  const [finished, setFinished] = useState(false);

  return (
    <div className="practice-ballot">
      <div className="ballot-strip">BALLOT 01 <span>PRACTICE ONLY</span></div>
      <form onSubmit={event => { event.preventDefault(); if (choice) setFinished(true); }}>
        <fieldset disabled={finished}>
          <legend>President</legend>
          <p>Select one candidate.</p>
          {presidentialCandidates.map(name => (
            <label key={name}>
              <input type="radio" name="president" value={name} checked={choice === name} required onChange={() => setChoice(name)} />
              {name}
            </label>
          ))}
        </fieldset>
        <p role="status">{finished ? `Practice ballot complete. You selected ${choice}. No vote was recorded.` : ''}</p>
        {finished ? <button type="button" onClick={() => { setChoice(''); setFinished(false); }}>Start again</button> : <button type="submit">Confirm sample vote →</button>}
      </form>
    </div>
  );
}
