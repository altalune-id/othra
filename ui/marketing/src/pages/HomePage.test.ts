import { createHead } from '@unhead/vue/client';
import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vite-plus/test';
import { copy } from '../content';
import { site } from '../site';
import HomePage from './HomePage.vue';

const order = ['top', 'apps', 'branding', 'portal', 'ai', 'standards', 'open-source', 'pricing', 'faq', 'get-started'];

function pageStrings(locale: 'en' | 'id'): string[] {
  const c = copy[locale];
  return [
    c.nav.cta,
    c.hero.eyebrow,
    c.hero.prefix,
    ...c.hero.phrases,
    c.hero.sub,
    c.hero.primaryCta,
    c.hero.secondaryCta,
    c.hero.proof,
    ...[c.apps, c.branding, c.portal, c.ai].flatMap(s => [s.eyebrow, s.title, s.body]),
    c.standards.eyebrow,
    c.standards.title,
    ...c.standards.badges,
    c.openSource.eyebrow,
    c.openSource.title,
    c.openSource.body,
    c.openSource.license,
    c.openSource.github,
    ...[c.openSource.cloud, c.openSource.selfHost].flatMap(card => [card.title, card.body, ...card.items]),
    c.openSource.cloud.cta,
    c.openSource.selfHost.guide,
    c.openSource.selfHost.docs,
    c.pricing.body,
    c.faq.title,
    ...c.faq.items.flatMap(item => [item.q, item.a]),
    c.finalCta.title,
    c.finalCta.cta,
    c.finalCta.github,
    ...c.copyBar.tabs,
    c.copyBar.chatBody,
    c.copyBar.copyLink,
    c.copyBar.chatIdle,
    c.footer.tagline,
  ];
}

describe.each(['en', 'id'] as const)('HomePage %s', (locale) => {
  const w = mount(HomePage, { props: { locale }, global: { plugins: [createHead()] } });
  const c = copy[locale];

  it('starts with a skip link to a focusable main', () => {
    const first = w.find('a');
    expect(first.attributes('href')).toBe('#main');
    expect(first.text()).toBe(c.nav.skipLabel);
    expect(w.find('main').attributes('tabindex')).toBe('-1');
  });

  it('has exactly one h1', () => {
    expect(w.findAll('h1')).toHaveLength(1);
  });

  it('orders the sections as planned', () => {
    expect(w.findAll('main > section[id]').map(s => s.attributes('id'))).toEqual(order);
  });

  it('links the CTAs', () => {
    const primary = w.findAll('a').filter(a => a.text() === c.hero.primaryCta);
    expect(primary.length).toBeGreaterThan(1);
    for (const a of primary) {
      expect(a.attributes('href')).toBe(site.loginUrl);
    }
    for (const a of w.findAll('a').filter(a => a.text() === c.hero.secondaryCta)) {
      expect(a.attributes('href')).toBe(site.githubUrl);
    }
    const href = (text: string) => w.findAll('a').find(a => a.text() === text)!.attributes('href');
    expect(href(c.openSource.cloud.cta)).toBe(site.loginUrl);
    expect(href(c.openSource.selfHost.guide)).toBe(site.selfHostUrl);
    expect(href(c.openSource.selfHost.docs)).toBe(site.docsUrl);
    expect(w.find('#faq a[href]').attributes('href')).toBe(site.githubUrl);
  });

  it('puts the MCP URL copy bar in the AI section only', () => {
    expect(w.find('#ai #connect [role=tablist]').exists()).toBe(true);
    const button = w.find('#ai #connect [role=tabpanel] button');
    expect(button.text()).toBe(c.copyBar.copyLink);
    expect(button.attributes('title')).toBe(site.mcpUrl);
    expect(c.copyBar.value).toContain(site.mcpUrl);
    expect(w.find('#ai #connect code').text()).toBe(site.mcpUrl);
    expect(w.findAll('#connect')).toHaveLength(1);
  });

  it('credits altalune.id with the build year and notes the trademarks', () => {
    expect(w.find('footer').text()).toContain(`© ${__BUILD_YEAR__} altalune.id`);
    expect(w.find('footer [data-note]').text()).toBe(c.footer.trademarks);
  });

  it('shows the page address on every browser frame', () => {
    for (const bar of w.findAll('.mockup-browser-toolbar')) {
      expect(bar.find('[data-path]').text()).toMatch(/^othra\.altalune\.id\//);
      expect(bar.find('[data-host]').text()).toBe('othra.altalune.id');
    }
  });

  it('renders every page string verbatim', () => {
    const text = w.text().replace(/\s+/g, ' ');
    for (const s of pageStrings(locale)) {
      expect(text, s).toContain(s);
    }
  });

  it('gives the nav and hero Get started the same classes', () => {
    const [nav, hero] = ['nav', '#top'].map(scope => w.find(scope).findAll('a').find(a => a.text() === c.nav.cta)!.classes().filter(k => k.startsWith('btn')).sort());
    expect(nav).toEqual(hero);
  });

  it('puts a pause control in the corner of every looping stage', () => {
    for (const id of ['top', 'apps', 'branding', 'portal', 'ai']) {
      expect(w.find(`#${id} [data-stage-pause]`).exists(), id).toBe(true);
    }
  });

  it('rests the AI rotator on the last name and keeps MCP in a collapsed detail', () => {
    expect(w.find('#ai [data-ai-name]').text()).toBe(c.ai.names.at(-1));
    expect(w.find('#ai details').exists()).toBe(false);
    expect(w.find('#ai a[href="#connect"]').text()).toBe(c.ai.cta);
  });

  it('links the footer apps to site.apps', () => {
    const hrefs = w.find('footer').findAll('a').map(a => a.attributes('href'));
    for (const app of site.apps) {
      expect(hrefs).toContain(app.href);
    }
  });
});
