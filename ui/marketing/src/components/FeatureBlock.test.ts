import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vite-plus/test';
import FeatureBlock from './FeatureBlock.vue';

const props = {
  title: 'Title',
  body: 'Body',
  image: { src: '/shot.png', alt: 'A shot', width: 1200, height: 800 },
};

describe('FeatureBlock', () => {
  it('renders the image with alt, width and height', () => {
    const img = mount(FeatureBlock, { props }).find('img');
    expect(img.attributes()).toMatchObject({
      src: '/shot.png',
      alt: 'A shot',
      width: '1200',
      height: '800',
    });
  });

  it('replaces the image with the visual slot', () => {
    const wrapper = mount(FeatureBlock, { props, slots: { visual: '<b class="v">V</b>' } });
    expect(wrapper.find('.v').exists()).toBe(true);
    expect(wrapper.find('img').exists()).toBe(false);
  });

  it('swaps the order class with reverse', () => {
    const plain = mount(FeatureBlock, { props }).find('[data-visual]').classes();
    const reversed = mount(FeatureBlock, { props: { ...props, reverse: true } })
      .find('[data-visual]')
      .classes();
    expect(plain).not.toContain('lg:order-first');
    expect(reversed).toContain('lg:order-first');
  });

  it('keeps the browser bar on one line: host only below sm, full path with an ellipsis from sm', () => {
    const w = mount(FeatureBlock, { props: { ...props, url: 'othra.altalune.id/o/acme/projects/acme/resource-servers' } });
    const bar = w.find('.mockup-browser-toolbar');
    const field = bar.find('.input');
    expect(field.classes()).toEqual(expect.arrayContaining(['h-8', 'whitespace-nowrap', 'overflow-hidden']));
    expect(bar.html()).not.toMatch(/whitespace-normal|break-words|break-all|<wbr/);
    const host = bar.find('[data-host]');
    expect(host.text()).toBe('othra.altalune.id');
    expect(host.classes()).toContain('sm:hidden');
    const path = bar.find('[data-path]');
    expect(path.text()).toBe('othra.altalune.id/o/acme/projects/acme/resource-servers');
    expect(path.classes()).toEqual(expect.arrayContaining(['hidden', 'sm:block', 'truncate']));
  });

  it('puts stage controls above the frame, never inside the browser bar', () => {
    const w = mount(FeatureBlock, { props: { ...props, url: 'othra.altalune.id/x' }, slots: { controls: '<button class="ctl">p</button>' } });
    expect(w.find('.mockup-browser-toolbar .ctl').exists()).toBe(false);
    expect(w.find('[data-controls] .ctl').exists()).toBe(true);
  });

  it('keeps copy and visual at most 24px apart', () => {
    const gaps = mount(FeatureBlock, { props }).classes().filter(c => /gap-/.test(c));
    expect(gaps.length).toBeGreaterThan(0);
    for (const gap of gaps) {
      expect(Number(gap.split('gap-').pop()), gap).toBeLessThanOrEqual(6);
    }
  });
});
