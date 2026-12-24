import type { VueWrapper } from '@vue/test-utils';
import type { CardFrame } from '../content/types';
import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vite-plus/test';
import BrandSwap from './BrandSwap.vue';
import BrandSwatch from './BrandSwatch.vue';
import ClientPickerMock from './ClientPickerMock.vue';
import { brand, card, hero, picker, portal, portalMock, resourceServer, tabs } from './fixtures';
import HeroTabs from './HeroTabs.vue';
import PortalMock from './PortalMock.vue';
import ResourceServerMock from './ResourceServerMock.vue';
import SignInCard from './SignInCard.vue';
import SignInHero from './SignInHero.vue';
import TokenClaims from './TokenClaims.vue';
import TokenPill from './TokenPill.vue';

const forbidden = 'button, a, input, select, textarea, details, summary, h1, h2, h3, h4, h5, h6, [tabindex]';
const frames: CardFrame[] = ['signin', 'consent', 'issued', 'portal'];

function parts(): VueWrapper[] {
  return [
    ...frames.flatMap(frame => tabs.map(tab => mount(SignInCard, { props: { frame, tab, copy: card, portal } }))),
    mount(HeroTabs, { props: { tabs: tabs.map(t => t.label), active: 0 } }),
    mount(TokenPill, { props: { text: tabs[0]!.pill, shown: true } }),
    mount(TokenClaims, { props: { claims: tabs[0]!.claims, shown: true } }),
    mount(BrandSwatch, { props: { name: 'Acme', hex: '#9a3412', active: true } }),
  ];
}

function pictures(): [VueWrapper, string][] {
  return [
    [mount(SignInHero, { props: { copy: hero } }), hero.alt],
    ...frames.map(frame => [mount(SignInHero, { props: { copy: hero, frame } }), hero.alt] as [VueWrapper, string]),
    [mount(ClientPickerMock, { props: { copy: picker } }), picker.alt],
    [mount(ResourceServerMock, { props: { copy: resourceServer } }), resourceServer.alt],
    [mount(ResourceServerMock, { props: { copy: resourceServer, verified: false } }), resourceServer.alt],
    [mount(BrandSwap, { props: { copy: brand } }), brand.alt],
    [mount(PortalMock, { props: { copy: portalMock } }), portalMock.alt],
  ];
}

describe('mocks', () => {
  it('hold no interactive element or heading', () => {
    for (const w of [...parts(), ...pictures().map(([w]) => w)]) {
      expect(w.findAll(forbidden).map(el => el.element.tagName), w.html().slice(0, 80)).toEqual([]);
    }
  });

  it('label each picture and hide its insides', () => {
    for (const [w, alt] of pictures()) {
      expect(w.attributes('role')).toBe('img');
      expect(alt).not.toBe('');
      expect(w.attributes('aria-label')).toBe(alt);
      for (const child of w.element.children) {
        expect(child.getAttribute('aria-hidden'), child.outerHTML.slice(0, 60)).toBe('true');
      }
    }
  });
});
