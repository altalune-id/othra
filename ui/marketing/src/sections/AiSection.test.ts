import { flushPromises, mount } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { en } from '../content/en';
import AiSection from './AiSection.vue';

describe('AiSection', () => {
  beforeEach(() => {
    Element.prototype.scrollIntoView = vi.fn();
  });
  afterEach(() => {
    document.body.innerHTML = '';
  });

  it('Add to your AI selects Chat app, focuses Copy link and keeps the page from jumping', async () => {
    const w = mount(AiSection, {
      props: { copy: en.ai, copyBar: en.copyBar, mocks: en.mocks, pauseLabel: 'Pause', playLabel: 'Play' },
      attachTo: document.body,
    });
    await w.findAll('[role=tab]')[1]!.trigger('click');
    const cta = w.find('a[href="#connect"]');
    const event = new MouseEvent('click', { bubbles: true, cancelable: true });
    cta.element.dispatchEvent(event);
    await flushPromises();
    expect(event.defaultPrevented).toBe(true);
    expect(w.findAll('[role=tab]')[0]!.attributes('aria-selected')).toBe('true');
    const button = w.find('#connect [role=tabpanel] button');
    expect(button.text()).toBe(en.copyBar.copyLink);
    expect(document.activeElement).toBe(button.element);
    expect(Element.prototype.scrollIntoView).toHaveBeenCalled();
    expect(location.hash).toBe('#connect');
    w.unmount();
  });
});
