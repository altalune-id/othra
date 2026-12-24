import { mount } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { createSSRApp, defineComponent, h, nextTick } from 'vue';
import { renderToString } from 'vue/server-renderer';
import { setReducedMotion } from '../shared/composables/useReducedMotion';
import { FakeIntersectionObserver, installIntersectionObserver } from '../shared/testing/fakes';
import { hydrationWarnings } from '../shared/testing/hydrate';
import AiNameRotator from './AiNameRotator.vue';

const names = ['Claude', 'Cursor', 'your AI'];
const shown = (w: ReturnType<typeof mount>) => w.find('[data-ai-name]').text();

describe('AiNameRotator', () => {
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

  it('renders the resting name on the server and hydrates cleanly', async () => {
    const html = await renderToString(createSSRApp({ render: () => h(AiNameRotator, { names }) }));
    expect(html).toContain('data-ai-name');
    expect(html).toMatch(/data-ai-name[^>]*>your AI</);
    vi.useRealTimers();
    expect(await hydrationWarnings(AiNameRotator, { names })).toEqual([]);
  });

  it('steps through each name about 2.8s apart and rests on the last', async () => {
    const w = mount(AiNameRotator, { props: { names } });
    await nextTick();
    FakeIntersectionObserver.trigger(true);
    await vi.advanceTimersByTimeAsync(0);
    expect(shown(w)).toBe('Claude');
    await vi.advanceTimersByTimeAsync(2800);
    expect(shown(w)).toBe('Cursor');
    await vi.advanceTimersByTimeAsync(2800);
    expect(shown(w)).toBe('your AI');
    await vi.advanceTimersByTimeAsync(30000);
    expect(shown(w)).toBe('your AI');
    w.unmount();
  });

  it('shows only the last name under reduced motion', async () => {
    setReducedMotion(true);
    const w = mount(AiNameRotator, { props: { names } });
    await nextTick();
    FakeIntersectionObserver.trigger(true);
    await vi.advanceTimersByTimeAsync(9000);
    expect(shown(w)).toBe('your AI');
    expect(vi.getTimerCount()).toBe(0);
    w.unmount();
  });

  it('lists every name for screen readers', () => {
    expect(mount(AiNameRotator, { props: { names } }).find('.sr-only').text()).toBe(names.join(', '));
  });
});
