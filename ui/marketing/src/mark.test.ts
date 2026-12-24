import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vite-plus/test';

const read = (path: string) => readFileSync(resolve(import.meta.dirname, path), 'utf8');

describe('othra mark', () => {
  it('is the same file the console and hosted pages serve, one color in both themes', () => {
    const site = read('../public/othra-mark.svg');
    expect(site).toBe(read('../../../internal/web/static/othra-mark.svg'));
    expect(site).toContain('stroke="#ffbb00"');
    expect(site).not.toContain('currentColor');
  });
});
