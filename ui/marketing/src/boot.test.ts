import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { runInNewContext } from 'node:vm';
import { describe, expect, it } from 'vite-plus/test';

const html = readFileSync(resolve(import.meta.dirname, '../index.html'), 'utf8');
const script = html.split('<script>')[1]!.split('</script>')[0]!;

function boot(stored: string | null, osReduce: boolean): string | undefined {
  const dataset: Record<string, string> = {};
  runInNewContext(script, {
    document: { documentElement: { dataset } },
    localStorage: { getItem: (key: string) => (key === 'altalune-motion' ? stored : null) },
    window: { matchMedia: (q: string) => ({ matches: osReduce && q.includes('reduce') }) },
  });
  return dataset.motion;
}

describe('index.html boot script', () => {
  it('lets OS reduced motion win over a stored choice', () => {
    expect(boot('full', true)).toBe('reduce');
  });

  it('uses the stored choice when the OS has no preference', () => {
    expect(boot('reduce', false)).toBe('reduce');
    expect(boot('full', false)).toBe('full');
    expect(boot(null, false)).toBeUndefined();
  });
});
