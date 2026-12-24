import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vite-plus/test';
import { copy } from '../content';
import StandardsSection from './StandardsSection.vue';

describe('standards section', () => {
  it('lets a long badge grow instead of overlapping when it wraps', () => {
    const items = mount(StandardsSection, { props: { copy: copy.en.standards } }).findAll('li');
    expect(items).toHaveLength(copy.en.standards.badges.length);
    for (const item of items) {
      expect(item.classes()).toContain('h-auto');
    }
  });
});
