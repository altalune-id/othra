import { describe, expect, it } from 'vite-plus/test';
import { keepWhole } from './keepWhole';

describe('keepWhole', () => {
  it('marks words with a hyphen or slash so they never split', () => {
    expect(keepWhole('Docker image ghcr.io/altalune-id/othra')).toEqual([
      { text: 'Docker image ', whole: false },
      { text: 'ghcr.io/altalune-id/othra', whole: true },
    ]);
    expect(keepWhole('open source under Apache-2.0: ')).toEqual([
      { text: 'open source under ', whole: false },
      { text: 'Apache-2.0:', whole: true },
      { text: ' ', whole: false },
    ]);
  });

  it('keeps plain text as one part', () => {
    expect(keepWhole('Postgres for storage')).toEqual([{ text: 'Postgres for storage', whole: false }]);
  });
});
