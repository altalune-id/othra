import { flushPromises, mount } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { en } from '../content/en';
import { site } from '../site';
import AiSetupSwitch from './AiSetupSwitch.vue';

const c = en.copyBar;

describe('AiSetupSwitch', () => {
  let writeText: ReturnType<typeof vi.fn>;
  const original = Object.getOwnPropertyDescriptor(navigator, 'clipboard');
  beforeEach(() => {
    writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
  });
  afterEach(() => {
    if (original) {
      Object.defineProperty(navigator, 'clipboard', original);
    } else {
      delete (navigator as { clipboard?: unknown }).clipboard;
    }
  });

  const mountIt = () => mount(AiSetupSwitch, { props: { copy: c, url: site.mcpUrl }, attachTo: document.body });
  const tabs = (w: ReturnType<typeof mountIt>) => w.findAll('[role=tab]');

  it('is a labelled tablist with Chat app selected by default', () => {
    const w = mountIt();
    expect(w.find('[role=tablist]').attributes('aria-label')).toBe(c.tabsLabel);
    expect(tabs(w).map(t => t.text())).toEqual(c.tabs);
    expect(tabs(w).map(t => t.attributes('aria-selected'))).toEqual(['true', 'false']);
    expect(tabs(w).map(t => t.attributes('tabindex'))).toEqual(['0', '-1']);
    const panel = w.find('[role=tabpanel]');
    expect(panel.attributes('aria-labelledby')).toBe(tabs(w)[0]!.attributes('id'));
    expect(panel.text()).toContain(c.chatBody);
    expect(panel.find('code').text()).toBe(site.mcpUrl);
    expect(panel.findAll('button')).toHaveLength(1);
    expect(panel.find('button').text()).toBe(c.copyLink);
    expect(panel.text()).toContain(c.chatIdle);
    w.unmount();
  });

  it('moves with the arrow keys and shows one button at a time', async () => {
    const w = mountIt();
    await tabs(w)[0]!.trigger('keydown', { key: 'ArrowRight' });
    expect(tabs(w).map(t => t.attributes('aria-selected'))).toEqual(['false', 'true']);
    expect(document.activeElement).toBe(tabs(w)[1]!.element);
    const panel = w.find('[role=tabpanel]');
    expect(panel.text()).toContain(c.codingBody);
    expect(panel.findAll('button')).toHaveLength(1);
    expect(panel.find('button').text()).toBe(c.copy);
    await tabs(w)[1]!.trigger('keydown', { key: 'ArrowLeft' });
    expect(tabs(w).map(t => t.attributes('aria-selected'))).toEqual(['true', 'false']);
    w.unmount();
  });

  it('copies only the MCP URL in Chat app and says to paste it in Connectors', async () => {
    const w = mountIt();
    await w.find('[role=tabpanel] button').trigger('click');
    await flushPromises();
    expect(writeText).toHaveBeenCalledWith(site.mcpUrl);
    expect(w.find('[role=tabpanel]').text()).toContain(c.chatDone);
    w.unmount();
  });

  it('copies the prompt in Coding tool and says to paste it in the coding tool', async () => {
    const w = mountIt();
    await tabs(w)[1]!.trigger('click');
    const panel = w.find('[role=tabpanel]');
    expect(panel.find('code').text()).toBe(c.value);
    expect(panel.find('code').classes()).toContain('truncate');
    await panel.find('button').trigger('click');
    await flushPromises();
    expect(writeText).toHaveBeenCalledWith(c.value);
    expect(c.value).toContain(site.mcpUrl);
    expect(w.find('[role=tabpanel]').text()).toContain(c.codingDone);
    w.unmount();
  });

  it('falls back to a pre-selected manual box when copying fails', async () => {
    writeText.mockRejectedValue(new Error('denied'));
    Object.defineProperty(document, 'execCommand', { value: vi.fn(() => false), configurable: true });
    const w = mountIt();
    await w.find('[role=tabpanel] button').trigger('click');
    await flushPromises();
    expect((w.find('[data-manual] textarea').element as HTMLTextAreaElement).value).toBe(site.mcpUrl);
    expect(w.find('[data-manual]').text()).toContain(c.manual);
    w.unmount();
  });

  it('the CTA selects Chat app first, then focuses Copy link', async () => {
    const w = mountIt();
    await tabs(w)[1]!.trigger('click');
    await (w.vm as unknown as { focus: () => Promise<void> }).focus();
    expect(tabs(w).map(t => t.attributes('aria-selected'))).toEqual(['true', 'false']);
    const button = w.find('[role=tabpanel] button');
    expect(button.text()).toBe(c.copyLink);
    expect(document.activeElement).toBe(button.element);
    w.unmount();
  });

  it('labels a successful copy with a check', async () => {
    const w = mountIt();
    await w.find('[role=tabpanel] button').trigger('click');
    await flushPromises();
    expect(w.find('[role=tabpanel] button').text()).toBe('Copied ✓');
    w.unmount();
  });
  it('pushes click events to dataLayer when present, and nothing breaks without it', async () => {
    const push = vi.fn();
    (window as { dataLayer?: unknown }).dataLayer = { push };
    const w = mountIt();
    await w.find('[role=tabpanel] button').trigger('click');
    await flushPromises();
    await tabs(w)[1]!.trigger('click');
    await w.find('[role=tabpanel] button').trigger('click');
    await flushPromises();
    expect(push.mock.calls.map(([e]) => e.event)).toEqual(['copy_link_click', 'tab_coding_select', 'copy_prompt_click']);
    w.unmount();
    delete (window as { dataLayer?: unknown }).dataLayer;
    const plain = mountIt();
    await tabs(plain)[1]!.trigger('click');
    await plain.find('[role=tabpanel] button').trigger('click');
    await flushPromises();
    expect(writeText).toHaveBeenCalledWith(c.value);
    plain.unmount();
  });
});
