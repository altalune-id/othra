import type { VueWrapper } from '@vue/test-utils';
import type { Component } from 'vue';
import { mount } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { createSSRApp, defineComponent, h, nextTick } from 'vue';
import { renderToString } from 'vue/server-renderer';
import { setReducedMotion } from '../shared/composables/useReducedMotion';
import { FakeIntersectionObserver, installIntersectionObserver } from '../shared/testing/fakes';
import { hydrationWarnings } from '../shared/testing/hydrate';
import BrandSwap from './BrandSwap.vue';
import ClientPickerMock from './ClientPickerMock.vue';
import { brand, picker, portalMock, resourceServer } from './fixtures';
import PortalMock from './PortalMock.vue';
import ResourceServerMock from './ResourceServerMock.vue';

interface Case {
  name: string;
  component: Component;
  copy: object;
  isFinal: (w: VueWrapper) => boolean;
  serverFinal: (html: string) => void;
  cues: { at: number, check: (w: VueWrapper) => void }[];
}

const activeTenant = (w: VueWrapper) => w.findAll('.brand-swatch').findIndex(s => s.classes().includes('is-active'));

const cases: Case[] = [
  {
    name: 'ClientPickerMock',
    component: ClientPickerMock,
    copy: picker,
    isFinal: w => w.find('.picker-tile.is-chosen').text() === picker.tiles[0] && !w.find('.client-id-chip').classes().includes('invisible'),
    serverFinal: (html) => {
      expect(html).toMatch(/picker-tile[^"]*is-chosen/);
      expect(html).toContain(picker.clientId);
      expect(html).not.toMatch(/client-id-chip[^"]*invisible/);
    },
    cues: [
      { at: 0, check: w => expect(w.find('.picker-tile.is-chosen').exists()).toBe(false) },
      { at: 600, check: w => expect(w.find('.picker-tile.is-chosen').text()).toBe(picker.tiles[0]) },
      { at: 1400, check: w => expect(w.find('.client-id-chip').classes()).toContain('is-shown') },
      { at: 5600, check: w => expect(w.find('.picker-tile.is-chosen').exists()).toBe(false) },
    ],
  },
  {
    name: 'ResourceServerMock',
    component: ResourceServerMock,
    copy: resourceServer,
    isFinal: w => w.text().includes(resourceServer.verified) && !w.text().includes(resourceServer.checking) && !w.find('.host-chip').classes().includes('invisible'),
    serverFinal: (html) => {
      expect(html).toContain(resourceServer.verified);
      expect(html).not.toContain(resourceServer.checking);
      expect(html).not.toContain('loading-spinner');
    },
    cues: [
      { at: 0, check: (w) => {
        expect(w.text()).toContain(resourceServer.checking);
        expect(w.find('.loading-spinner').exists()).toBe(true);
      } },
      { at: 1500, check: w => expect(w.find('.verified-badge').classes()).toContain('is-shown') },
      { at: 2200, check: w => expect(w.find('.host-chip').classes()).not.toContain('invisible') },
      { at: 5600, check: w => expect(w.text()).toContain(resourceServer.checking) },
    ],
  },
  {
    name: 'BrandSwap',
    component: BrandSwap,
    copy: brand,
    isFinal: w => activeTenant(w) === 0,
    serverFinal: html => expect(html).toMatch(/brand-swatch[^"]*is-active[^>]*>[\s\S]*?Acme/),
    cues: [
      { at: 0, check: w => expect(activeTenant(w)).toBe(0) },
      { at: 3500, check: (w) => {
        expect(activeTenant(w)).toBe(1);
        expect(w.find('.signin-card').attributes('style')).toContain(brand.tenants[1]!.primary);
      } },
      { at: 7000, check: w => expect(activeTenant(w)).toBe(2) },
    ],
  },
  {
    name: 'PortalMock',
    component: PortalMock,
    copy: portalMock,
    isFinal: w => !w.find('.is-removing').exists() && w.findAll('.portal-row').length === portalMock.sessions.length,
    serverFinal: (html) => {
      for (const s of portalMock.sessions) {
        expect(html).toContain(s.device);
      }
      expect(html).not.toContain('is-removing');
    },
    cues: [
      { at: 1200, check: w => expect(w.findAll('.portal-row')[1]!.classes()).toContain('is-removing') },
      { at: 5600, check: w => expect(w.find('.is-removing').exists()).toBe(false) },
    ],
  },
];

describe.each(cases)('$name', ({ component, copy, isFinal, serverFinal, cues }) => {
  let restore: () => void;

  beforeEach(async () => {
    vi.useFakeTimers();
    mount(defineComponent({ setup: () => () => h('div') })).unmount();
    await vi.runAllTimersAsync();
    restore = installIntersectionObserver();
  });

  afterEach(() => {
    restore();
    setReducedMotion(false);
    localStorage.clear();
    delete document.documentElement.dataset.motion;
    vi.useRealTimers();
  });

  async function start() {
    const w = mount(component, { props: { copy } });
    await nextTick();
    FakeIntersectionObserver.trigger(true);
    await nextTick();
    return w;
  }

  it('hydrates without a mismatch', async () => {
    vi.useRealTimers();
    expect(await hydrationWarnings(component, { copy })).toEqual([]);
  });

  it('renders the final state on the server', async () => {
    serverFinal(await renderToString(createSSRApp({ render: () => h(component, { copy }) })));
  });

  it('reaches each cue in one loop', async () => {
    const w = await start();
    expect(isFinal(w)).toBe(true);
    let now = 0;
    for (const cue of cues) {
      await vi.advanceTimersByTimeAsync(cue.at - now);
      now = cue.at;
      cue.check(w);
    }
    w.unmount();
  });

  it('keeps the final state with no timer under reduced motion', async () => {
    setReducedMotion(true);
    const w = await start();
    await vi.advanceTimersByTimeAsync(2000);
    expect(isFinal(w)).toBe(true);
    expect(vi.getTimerCount()).toBe(0);
    w.unmount();
  });
});
