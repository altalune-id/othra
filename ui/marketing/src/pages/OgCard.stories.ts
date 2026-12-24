import type { Meta, StoryObj } from '@storybook/vue3-vite';
import type { Locale } from '../site';
import { copy } from '../content';
import SignInHero from '../mocks/SignInHero.vue';

function card(locale: Locale): StoryObj {
  const c = copy[locale];
  const hero = { tabs: c.mocks.tabs, card: c.mocks.card, portal: c.mocks.portal, alt: c.mocks.heroAlt };
  return {
    render: () => ({
      components: { SignInHero },
      setup: () => ({ c, hero, mark: 'othra-mark.svg' }),
      template: `
        <div class="grid h-[630px] w-[1200px] grid-cols-[1fr_520px] items-center gap-10 overflow-hidden bg-base-100 px-14">
          <div>
            <p class="flex items-center gap-3 text-3xl font-semibold"><img :src="mark" alt="" class="size-10">Othra</p>
            <h1 class="mt-8 text-[60px] leading-[1.02] font-semibold tracking-[-0.035em]">
              {{ c.hero.prefix }}<br><span class="phrase-highlight">{{ c.hero.phrases[0] }}</span>
            </h1>
          </div>
          <SignInHero :copy="hero" frame="consent" class="h-[540px]!" />
        </div>`,
    }),
  };
}

const meta: Meta = { title: 'Page/OgCard', parameters: { layout: 'fullscreen' } };
export default meta;

export const En = card('en');
export const Id = card('id');
