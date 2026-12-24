import type { VueWrapper } from '@vue/test-utils';
import { mount } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { createSSRApp, defineComponent, h, nextTick } from 'vue';
import { renderToString } from 'vue/server-renderer';
import { setReducedMotion } from '../shared/composables/useReducedMotion';
import { FakeIntersectionObserver, installIntersectionObserver } from '../shared/testing/fakes';
import { hydrationWarnings } from '../shared/testing/hydrate';
import { hero as copy } from './fixtures';
import SignInHero from './SignInHero.vue';

const INTRO = 600;

const frame = (w: VueWrapper) => w.find('[data-frame]').attributes('data-frame');
const activeTab = (w: VueWrapper) => w.findAll('.hero-tab').findIndex(t => t.classes().includes('tab-active'));
const pill = (w: VueWrapper) => w.find('.token-pill');

function isFinal(w: VueWrapper) {
  return activeTab(w) === 0
    && frame(w) === 'issued'
    && pill(w).classes().includes('is-shown')
    && pill(w).text() === copy.tabs[0]!.pill
    && w.findAll('.claim-line.is-shown').length === copy.tabs[0]!.claims.length
    && !w.find('.is-pressing').exists()
    && !w.find('.motion-cursor').exists()
    && !w.classes().includes('is-running');
}

async function start(props: Record<string, unknown> = {}) {
  const w = mount(SignInHero, { props: { copy, ...props }, attachTo: document.body });
  await nextTick();
  FakeIntersectionObserver.trigger(true);
  await nextTick();
  return w;
}

describe('SignInHero', () => {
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

  it('hydrates without a mismatch', async () => {
    vi.useRealTimers();
    expect(await hydrationWarnings(SignInHero, { copy })).toEqual([]);
  });

  it('renders the static final frame on the server', async () => {
    const html = await renderToString(createSSRApp({ render: () => h(SignInHero, { copy }) }));
    expect(html).toContain('data-frame="issued"');
    expect(html).toContain(copy.card.returning);
    expect(html).toContain(copy.tabs[0]!.pill);
    expect(html.match(/claim-line[^"]*is-shown/g)?.length).toBe(copy.tabs[0]!.claims.length);
    expect(html).toMatch(/hero-tab[^"]*tab-active[^>]*>[\s\S]*?Apps/);
    expect(html).toContain(`aria-label="${copy.alt}"`);
    expect(html).not.toContain('is-running');
    expect(html).not.toContain('is-pressing');
    expect(html).not.toContain('motion-cursor');
  });

  it('adds is-running once it starts in view, and changes nothing before the intro cue', async () => {
    const w = await start();
    expect(w.classes()).toContain('is-running');
    expect(frame(w)).toBe('issued');
    await vi.advanceTimersByTimeAsync(0);
    expect(frame(w)).toBe('signin');
    expect(pill(w).classes()).not.toContain('is-shown');
    w.unmount();
  });

  it('presses Google, then shows consent at 1900 and the issued token at 5700', async () => {
    const w = await start();
    await vi.advanceTimersByTimeAsync(INTRO + 1400);
    expect(w.find('[data-google]').classes()).toContain('is-pressing');
    expect(w.find('.motion-cursor').exists()).toBe(true);
    await vi.advanceTimersByTimeAsync(500);
    expect(frame(w)).toBe('consent');
    expect(w.text()).toContain(copy.tabs[0]!.consent!.title);
    await vi.advanceTimersByTimeAsync(5300 - 1900);
    expect(frame(w)).toBe('issued');
    expect(pill(w).classes()).not.toContain('is-shown');
    await vi.advanceTimersByTimeAsync(400);
    expect(pill(w).classes()).toContain('is-shown');
    w.unmount();
  });

  it('advances to End users at 9000, Disconnect pressing and Access revoked', async () => {
    const w = await start();
    await vi.advanceTimersByTimeAsync(INTRO);
    expect(activeTab(w)).toBe(0);
    await vi.advanceTimersByTimeAsync(9000);
    expect(activeTab(w)).toBe(1);
    expect(frame(w)).toBe('portal');
    await vi.advanceTimersByTimeAsync(1400);
    expect(w.find('[data-disconnect]').classes()).toContain('is-pressing');
    expect(w.find('[data-disconnect]').text()).toBe(copy.portal.disconnect);
    await vi.advanceTimersByTimeAsync(300);
    expect(w.find('.portal-row.is-removing').exists()).toBe(true);
    await vi.advanceTimersByTimeAsync(700);
    expect(pill(w).classes()).toContain('is-shown');
    expect(pill(w).text()).toBe(copy.tabs[1]!.pill);
    w.unmount();
  });

  it('loops back to Apps after 18000', async () => {
    const w = await start();
    await vi.advanceTimersByTimeAsync(INTRO + 18000);
    expect(activeTab(w)).toBe(0);
    expect(frame(w)).toBe('signin');
    w.unmount();
  });

  it('draws no decorative pattern or ghost row', () => {
    const w = mount(SignInHero, { props: { copy } });
    expect(w.find('.dot-fade').exists()).toBe(false);
    expect(w.findAll('.token-claims')).toHaveLength(1);
    w.unmount();
  });

  it('restores the final frame when it leaves view mid-loop', async () => {
    const w = await start();
    await vi.advanceTimersByTimeAsync(INTRO + 2000);
    expect(isFinal(w)).toBe(false);
    FakeIntersectionObserver.trigger(false);
    await nextTick();
    expect(isFinal(w)).toBe(true);
    w.unmount();
  });

  it('restores the final frame and leaves no timer when reduced motion turns on mid-loop', async () => {
    const w = await start();
    await vi.advanceTimersByTimeAsync(INTRO + 2000);
    setReducedMotion(true);
    await nextTick();
    expect(isFinal(w)).toBe(true);
    expect(vi.getTimerCount()).toBe(0);
    w.unmount();
  });

  it('starts no timer under reduced motion at mount', async () => {
    setReducedMotion(true);
    const w = await start();
    expect(vi.getTimerCount()).toBe(0);
    expect(isFinal(w)).toBe(true);
    w.unmount();
  });

  it('pins a frame and starts no timer', async () => {
    const w = await start({ frame: 'consent' });
    expect(vi.getTimerCount()).toBe(0);
    expect(frame(w)).toBe('consent');
    expect(w.classes()).not.toContain('is-running');
    w.unmount();
  });
  it('hides the claims card while its claims are hidden, so no empty box shows', async () => {
    const w = await start();
    await vi.advanceTimersByTimeAsync(0);
    expect(w.find('.token-claims').classes()).toContain('invisible');
    w.unmount();
    const final = mount(SignInHero, { props: { copy } });
    expect(final.find('.token-claims').classes()).not.toContain('invisible');
    final.unmount();
  });
});
