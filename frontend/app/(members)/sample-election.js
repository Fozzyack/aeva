const results = [
  { label: 'Alex Chen', votes: 42 },
  { label: 'Robin Ellis', votes: 30 },
];
const eligible = 120;
const total = results.reduce((sum, row) => sum + row.votes, 0);

export const presidentialCandidates = results.map(row => row.label);
export const voteShares = results.map(({ label, votes }) => ({ label, count: votes, base: total }));
export const turnout = { label: 'President · open', count: total, base: eligible };
export const officeTurnout = [turnout, { label: 'Secretary · closed', count: 96, base: eligible }];
