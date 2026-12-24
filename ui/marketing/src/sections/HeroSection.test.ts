import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vite-plus/test';
import { en } from '../content/en';
import HeroSection from './HeroSection.vue';

describe('HeroSection', () => {
  const w = mount(HeroSection, { props: { copy: en.hero, mocks: en.mocks, pauseLabel: en.nav.pauseLabel, playLabel: en.nav.playLabel } });

  it('keeps the prefix and the first phrase in the h1, the rest outside it', () => {
    const h1 = w.find('h1');
    expect(h1.text()).toContain(en.hero.prefix);
    expect(h1.find('.sr-only').text()).toBe(en.hero.phrases[0]);
    const outside = w.findAll('.sr-only').filter(el => !h1.element.contains(el.element)).map(el => el.text()).join(' ');
    for (const phrase of en.hero.phrases.slice(1)) {
      expect(outside).toContain(phrase);
    }
  });

  it('keeps the copy bar out of the hero', () => {
    expect(w.find('#connect').exists()).toBe(false);
  });
  it('puts the Altalune proof line right under the CTAs', () => {
    const proof = w.find('[data-proof]');
    expect(proof.text()).toBe(en.hero.proof);
    const ctas = w.findAll('a.btn');
    expect(ctas[ctas.length - 1]!.element.parentElement!.nextElementSibling).toBe(proof.element);
  });
});
