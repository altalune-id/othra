import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vite-plus/test';
import BrandSwap from './BrandSwap.vue';
import { brand } from './fixtures';

function luminance(hex: string): number {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = Number.parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
}

function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi! + 0.05) / (lo! + 0.05);
}

describe('BrandSwap', () => {
  it('gives every tenant button text with 4.5:1 contrast', () => {
    for (const tenant of brand.tenants) {
      expect(contrast(tenant.onPrimary, tenant.primary), tenant.name).toBeGreaterThanOrEqual(4.5);
    }
  });

  it('stays on the light theme, since brand colors are light-only', () => {
    expect(mount(BrandSwap, { props: { copy: brand } }).attributes('data-theme')).toBe('site-light');
  });
});
