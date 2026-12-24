import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vite-plus/test';
import HeroTabs from './HeroTabs.vue';

describe('HeroTabs', () => {
  it('draws inactive labels in solid base-content/70, not faded', () => {
    const tabs = mount(HeroTabs, { props: { tabs: ['A', 'B', 'C'], active: 0 } }).findAll('.hero-tab');
    expect(tabs[0]!.classes()).not.toContain('text-base-content/70');
    for (const tab of tabs.slice(1)) {
      expect(tab.classes()).toContain('text-base-content/70');
    }
    const css = readFileSync(resolve(import.meta.dirname, '../styles/site-motion.css'), 'utf8');
    const rules = [...css.matchAll(/\.hero-tab(?:\.tab-active)?\s*\{([^}]*)\}/g)].map(m => m[1]!);
    expect(rules.length).toBeGreaterThan(0);
    for (const body of rules) {
      expect(body).not.toMatch(/opacity/);
    }
  });
});
