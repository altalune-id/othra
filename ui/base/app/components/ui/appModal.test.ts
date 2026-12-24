// @vitest-environment happy-dom
import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import AppModal from './AppModal.vue';

function render(props: Record<string, unknown>) {
  return mount(AppModal, { props, slots: { default: '<p>Body</p>', footer: '<button>Done</button>' }, attachTo: document.body });
}

describe('appModal', () => {
  it('opens as a native modal dialog named by its title', async () => {
    const w = render({ open: false, title: 'New organization' });
    const dialog = w.get('dialog');
    expect(dialog.element.open).toBe(false);
    await w.setProps({ open: true });
    expect(dialog.element.open).toBe(true);
    expect(dialog.classes()).not.toContain('modal-open');
    expect(document.getElementById(dialog.attributes('aria-labelledby')!)!.textContent!.trim()).toBe('New organization');
    const heading = document.getElementById(dialog.attributes('aria-labelledby')!)!;
    expect(heading.className).toBe('text-base font-semibold');
    expect(heading.tagName).toBe('H2');
    expect(w.find('.modal-action').classes()).toContain('[&_.btn]:text-ui');
    await w.setProps({ open: false });
    expect(dialog.element.open).toBe(false);
  });

  it('closes on Esc and on the backdrop while dismissible', async () => {
    const w = render({ open: true, title: 'Rotate' });
    await w.get('dialog').trigger('cancel');
    await w.get('form.modal-backdrop').trigger('submit');
    expect(w.emitted('close')).toHaveLength(2);
  });

  it('ignores Esc and has no backdrop until the footer action runs, when not dismissible', async () => {
    const w = render({ open: true, title: 'Save the client secret', dismissible: false });
    await w.get('dialog').trigger('cancel');
    expect(w.emitted('close')).toBeUndefined();
    expect(w.find('form.modal-backdrop').exists()).toBe(false);
  });

  it('asks the browser not to close it while not dismissible, since a repeated Esc skips the cancel event', async () => {
    const w = render({ open: true, title: 'Save the client secret', dismissible: false });
    expect(w.get('dialog').attributes('closedby')).toBe('none');
    await w.setProps({ dismissible: true });
    expect(w.get('dialog').attributes('closedby')).toBeUndefined();
  });

  it('has no name without a title', () => {
    expect(render({ open: true }).get('dialog').attributes('aria-labelledby')).toBeUndefined();
  });

  it('widens the box and keeps the footer in view only when asked', () => {
    const asked = mount(AppModal, { props: { open: true, wide: true, stickyFooter: true } });
    expect(asked.get('.modal-box').classes()).toContain('max-w-3xl');
    expect(asked.get('.modal-action').classes()).toEqual(expect.arrayContaining(['sticky', '-bottom-6', 'border-t', 'bg-base-100']));
    const plain = mount(AppModal, { props: { open: true } });
    expect(plain.get('.modal-box').classes()).not.toContain('max-w-3xl');
    expect(plain.get('.modal-action').classes()).not.toContain('sticky');
  });
});
