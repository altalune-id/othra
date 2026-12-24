import { flushPromises, mount } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import CopyPromptBar from './CopyPromptBar.vue';

const props = {
  prompt: 'Connect to Othra at https://example.test/mcp, sign me in.',
  copyLabel: 'Copy prompt',
  copiedLabel: 'Copied ✓',
  manualLabel: 'Press Ctrl/⌘+C to copy',
  hint: 'Paste into your AI.',
  successHint: 'Now paste it in your coding tool.',
};

function visibleText(el: Element): string {
  return [...el.childNodes].map((n) => {
    if (n.nodeType === Node.TEXT_NODE) {
      return n.textContent ?? '';
    }
    const child = n as Element;
    return child.classList?.contains('sr-only') ? '' : visibleText(child);
  }).join('');
}

describe('CopyPromptBar', () => {
  let writeText: ReturnType<typeof vi.fn>;
  const original = Object.getOwnPropertyDescriptor(navigator, 'clipboard');

  beforeEach(() => {
    vi.useFakeTimers();
    writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
  });
  afterEach(() => {
    vi.useRealTimers();
    if (original) {
      Object.defineProperty(navigator, 'clipboard', original);
    } else {
      delete (navigator as { clipboard?: unknown }).clipboard;
    }
  });

  it('shows one button and the caption, never the prompt text', () => {
    const w = mount(CopyPromptBar, { props });
    expect(w.findAll('button')).toHaveLength(1);
    expect(w.find('button').text()).toBe(props.copyLabel);
    expect(w.find('button').classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost', 'hairline']));
    expect(w.find('button svg').exists()).toBe(true);
    expect(visibleText(w.element)).not.toContain(props.prompt);
    expect(visibleText(w.element)).toContain(props.hint);
  });

  it('describes the button with the prompt and puts it in the title', () => {
    const w = mount(CopyPromptBar, { props });
    const button = w.find('button');
    expect(button.attributes('title')).toBe(props.prompt);
    const ids = button.attributes('aria-describedby')!.split(' ');
    const described = ids.map(id => w.find(`#${CSS.escape(id)}`).text()).join(' ');
    expect(described).toContain(props.prompt);
    expect(described).toContain(props.hint);
  });

  it('copies the exact prompt, shows Copied ✓, announces, and resets after 2000ms', async () => {
    const w = mount(CopyPromptBar, { props });
    await w.find('button').trigger('click');
    await flushPromises();
    expect(writeText).toHaveBeenCalledWith(props.prompt);
    expect(w.find('button').text()).toBe('Copied ✓');
    expect(w.find('[aria-live="polite"]').text()).toBe('Copied ✓');
    expect(w.emitted('copied')).toHaveLength(1);
    expect(w.find('[data-hint]').text()).toBe(props.successHint);
    vi.advanceTimersByTime(2000);
    await flushPromises();
    expect(w.find('button').text()).toBe(props.copyLabel);
    expect(w.find('[data-hint]').text()).toBe(props.successHint);
  });

  it('falls back to execCommand when the clipboard API throws, and shows Copied only on success', async () => {
    writeText.mockRejectedValue(new Error('denied'));
    let copiedText = '';
    const exec = vi.fn(() => {
      copiedText = (document.activeElement as HTMLTextAreaElement).value;
      return true;
    });
    Object.defineProperty(document, 'execCommand', { value: exec, configurable: true });
    const w = mount(CopyPromptBar, { props, attachTo: document.body });
    await w.find('button').trigger('click');
    await flushPromises();
    expect(exec).toHaveBeenCalledWith('copy');
    expect(copiedText).toBe(props.prompt);
    expect(w.find('button').text()).toBe('Copied ✓');
    expect(document.querySelectorAll('textarea')).toHaveLength(0);
    w.unmount();
  });

  it('falls back when navigator.clipboard is missing', async () => {
    Object.defineProperty(navigator, 'clipboard', { value: undefined, configurable: true });
    const exec = vi.fn(() => true);
    Object.defineProperty(document, 'execCommand', { value: exec, configurable: true });
    const w = mount(CopyPromptBar, { props, attachTo: document.body });
    await w.find('button').trigger('click');
    await flushPromises();
    expect(exec).toHaveBeenCalledWith('copy');
    expect(w.find('button').text()).toBe('Copied ✓');
    w.unmount();
  });

  it('shows the prompt pre-selected with a manual hint when both ways fail', async () => {
    writeText.mockRejectedValue(new Error('denied'));
    Object.defineProperty(document, 'execCommand', { value: vi.fn(() => false), configurable: true });
    const w = mount(CopyPromptBar, { props, attachTo: document.body });
    await w.find('button').trigger('click');
    await flushPromises();
    expect(w.find('button').text()).toBe(props.copyLabel);
    expect(w.find('[aria-live="polite"]').text()).toBe(props.manualLabel);
    const box = w.find('[data-manual] textarea');
    expect((box.element as HTMLTextAreaElement).value).toBe(props.prompt);
    expect(box.attributes('readonly')).toBeDefined();
    expect(document.activeElement).toBe(box.element);
    const el = box.element as HTMLTextAreaElement;
    expect(el.value.slice(el.selectionStart, el.selectionEnd)).toBe(props.prompt);
    expect(w.find('[data-manual]').text()).toContain(props.manualLabel);
    expect(w.emitted('copied')).toBeUndefined();
    w.unmount();
  });
});
