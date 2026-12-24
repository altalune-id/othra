import { describe, expect, it } from 'vite-plus/test';
import { isNoindex, pageUrl, site } from './site';

describe('site', () => {
  it('builds absolute page urls under the base', () => {
    expect(site.pages.map(pageUrl)).toEqual([
      'https://altalune.id/othra/',
      'https://altalune.id/othra/id/',
    ]);
  });

  it('keeps noindex on unless the value is exactly false', () => {
    expect(isNoindex(undefined)).toBe(true);
    expect(isNoindex('1')).toBe(true);
    expect(isNoindex('')).toBe(true);
    expect(isNoindex('false')).toBe(false);
  });

  it('points at the othra hosts and repo', () => {
    expect(site.loginUrl).toBe('https://othra.altalune.id/login');
    expect(site.mcpUrl).toBe('https://othra.altalune.id/mcp');
    expect(site.githubUrl).toBe('https://github.com/altalune-id/othra');
    expect(site.githubRepo).toBe('altalune-id/othra');
    expect(site.selfHostUrl).toBe('https://github.com/altalune-id/othra#run-with-docker');
    expect(site.docsUrl).toBe('https://github.com/altalune-id/othra/tree/main/docs');
    expect(site.termsUrl).toBe('https://othra.altalune.id/terms');
    expect(site.privacyUrl).toBe('https://othra.altalune.id/privacy');
  });

  it('links every family app absolutely from the origin', () => {
    expect(site.apps.length).toBe(5);
    for (const app of site.apps) {
      expect(app.href.startsWith(`${site.origin}/`)).toBe(true);
      expect(app.href.endsWith('/')).toBe(true);
    }
  });
});
