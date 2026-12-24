import type { Meta, StoryObj } from '@storybook/vue3-vite';
import { copy } from '../content';
import AiSection from '../sections/AiSection.vue';
import AppsSection from '../sections/AppsSection.vue';
import BrandingSection from '../sections/BrandingSection.vue';
import FaqSection from '../sections/FaqSection.vue';
import FinalCtaSection from '../sections/FinalCtaSection.vue';
import HeroSection from '../sections/HeroSection.vue';
import OpenSourceSection from '../sections/OpenSourceSection.vue';
import PortalSection from '../sections/PortalSection.vue';
import PricingSection from '../sections/PricingSection.vue';
import StandardsSection from '../sections/StandardsSection.vue';
import HomePage from './HomePage.vue';

const c = copy.en;
const components = {
  AiSection,
  OpenSourceSection,
  AppsSection,
  BrandingSection,
  FaqSection,
  FinalCtaSection,
  HeroSection,
  PortalSection,
  PricingSection,
  StandardsSection,
  HomePage,
};

function story(template: string): StoryObj {
  return { render: () => ({ components, setup: () => ({ c, pause: { pauseLabel: c.nav.pauseLabel, playLabel: c.nav.playLabel } }), template }) };
}

const meta: Meta = { title: 'Page', parameters: { layout: 'fullscreen' } };
export default meta;

export const Hero = story(`<div class="pt-20"><HeroSection v-bind="pause" :copy="c.hero" :mocks="c.mocks" /></div>`);
export const Apps = story(`<AppsSection v-bind="pause" :copy="c.apps" :mocks="c.mocks" />`);
export const Branding = story(`<BrandingSection v-bind="pause" :copy="c.branding" :mocks="c.mocks" />`);
export const Portal = story(`<PortalSection v-bind="pause" :copy="c.portal" :mocks="c.mocks" />`);
export const Ai = story(`<AiSection v-bind="pause" :copy="c.ai" :copy-bar="c.copyBar" :mocks="c.mocks" />`);
export const Standards = story(`<StandardsSection :copy="c.standards" />`);
export const OpenSource = story(`<OpenSourceSection :copy="c.openSource" />`);
export const Pricing = story(`<PricingSection :copy="c.pricing" />`);
export const Faq = story(`<FaqSection :copy="c.faq" />`);
export const FinalCta = story(`<FinalCtaSection :copy="c.finalCta" />`);
export const Full = story(`<HomePage locale="en" />`);
export const FullId = story(`<HomePage locale="id" />`);
