import type { CardFrame } from '../content/types';
import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vite-plus/test';
import { card, portal, tabs } from './fixtures';
import SignInCard from './SignInCard.vue';

function render(frame: CardFrame, extra: Record<string, unknown> = {}) {
  return mount(SignInCard, { props: { frame, tab: tabs[0]!, copy: card, portal, ...extra } });
}

describe('SignInCard', () => {
  it('renders the sign-in frame strings, with the new-here line', () => {
    const text = render('signin').text();
    for (const s of [card.welcome, card.continueTo, card.emailLabel, card.email, card.submit, card.or, card.google, card.newHere, card.legal]) {
      expect(text).toContain(s);
    }
  });

  it('renders the consent frame strings', () => {
    const text = render('consent').text();
    for (const s of [tabs[0]!.consent!.title, tabs[0]!.consent!.willBeAble, ...tabs[0]!.consent!.scopes, card.signedInAs, card.email, card.cancel, card.allow]) {
      expect(text).toContain(s);
    }
  });

  it('renders the issued frame', () => {
    const w = render('issued');
    expect(w.text()).toContain(card.returning);
    expect(w.find('.issued-check').exists()).toBe(true);
  });

  it('labels the portal button Disconnect, as the real portal does', () => {
    const w = render('portal');
    expect(w.text()).toContain(portal.nav[3]);
    for (const app of portal.apps) {
      expect(w.text()).toContain(app);
    }
    expect(w.find('[data-disconnect]').text()).toBe(portal.disconnect);
    expect(w.text()).not.toContain('Revoke');
  });

  it('marks the pressed control', () => {
    expect(render('signin', { pressing: 'google' }).find('[data-google]').classes()).toContain('is-pressing');
    expect(render('consent', { pressing: 'allow' }).find('[data-allow]').classes()).toContain('is-pressing');
    expect(render('portal', { pressing: 'disconnect' }).find('[data-disconnect]').classes()).toContain('is-pressing');
    expect(render('signin').find('.is-pressing').exists()).toBe(false);
  });

  it('sets the two primary variables from a brand', () => {
    const style = render('signin', { brand: { name: 'Lumen', primary: '#4338ca', onPrimary: '#ffffff' } }).attributes('style');
    expect(style).toContain('--color-primary: #4338ca');
    expect(style).toContain('--color-primary-content: #ffffff');
  });

  it('keeps the Google button colors and font from google.templ', () => {
    const google = render('signin').find('[data-google]');
    expect(google.classes()).toContain('[--btn-color:#f2f2f2]');
    expect(google.classes()).toContain('[--btn-fg:#1f1f1f]');
    expect(google.classes()).toContain('font-[\'Google_Sans_Flex\',Roboto,Arial,sans-serif]');
  });
});
