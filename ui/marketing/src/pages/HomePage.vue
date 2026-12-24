<script setup lang="ts">
import type { Locale } from '../site';
import { useHead } from '@unhead/vue';
import { computed } from 'vue';
import { copy as allCopy } from '../content';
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
import { pageHead } from '../seo';
import SiteFooter from '../shared/components/SiteFooter.vue';
import SiteNav from '../shared/components/SiteNav.vue';
import { site } from '../site';

const props = defineProps<{ locale: Locale }>();

const c = computed(() => allCopy[props.locale]);
const other = computed(() => site.pages.find(page => page.locale !== props.locale)!);
const localeHref = computed(() => site.base + other.value.path.slice(1));
const localeNames = { en: 'English', id: 'Bahasa Indonesia' } as const;
const locales = computed(() =>
  site.pages.map(page => ({
    code: page.locale.toUpperCase(),
    href: site.base + page.path.slice(1),
    hreflang: page.hreflang,
    name: localeNames[page.locale],
    current: page.locale === props.locale,
  })),
);
const github = computed(() => ({ href: site.githubUrl, label: c.value.nav.githubLabel, stars: __GITHUB_STARS__ }));
const pause = computed(() => ({ pauseLabel: c.value.nav.pauseLabel, playLabel: c.value.nav.playLabel }));
const mark = `${import.meta.env.BASE_URL}othra-mark.svg`;
const copyright = computed(() => c.value.footer.copyright.replace('{year}', String(__BUILD_YEAR__)));

useHead(pageHead(props.locale, __SITE_NOINDEX__));
</script>

<template>
  <a
    href="#main"
    class="btn btn-sm sr-only z-[60] focus:not-sr-only focus:min-h-8 focus:px-4 focus:fixed focus:top-4 focus:left-4"
  >{{ c.nav.skipLabel }}</a>
  <SiteNav
    app-name="Othra"
    :logo-src="mark"
    :links="c.nav.links"
    :cta-label="c.nav.cta"
    :cta-href="site.loginUrl"
    cta-class="btn btn-primary"
    :locales="locales"
    :locale-label="c.nav.languageLabel"
    :theme-label="c.nav.themeLabel"
    :menu-label="c.nav.menuLabel"
    :github="github"
  />
  <main id="main" tabindex="-1" class="outline-none">
    <HeroSection :copy="c.hero" :mocks="c.mocks" v-bind="pause" />
    <AppsSection :copy="c.apps" :mocks="c.mocks" v-bind="pause" />
    <BrandingSection :copy="c.branding" :mocks="c.mocks" v-bind="pause" />
    <PortalSection :copy="c.portal" :mocks="c.mocks" v-bind="pause" />
    <AiSection :copy="c.ai" :copy-bar="c.copyBar" :mocks="c.mocks" v-bind="pause" />
    <StandardsSection :copy="c.standards" />
    <OpenSourceSection :copy="c.openSource" />
    <PricingSection :copy="c.pricing" />
    <FaqSection :copy="c.faq" />
    <FinalCtaSection :copy="c.finalCta" />
  </main>
  <SiteFooter
    :apps="[...site.apps]"
    :legal="[
      { label: c.footer.terms, href: site.termsUrl },
      { label: c.footer.privacy, href: site.privacyUrl },
    ]"
    :resources="[{ label: c.footer.github, href: site.githubUrl }]"
    :tagline="c.footer.tagline"
    :copyright="copyright"
    :note="c.footer.trademarks"
    :locale-href="localeHref"
    :locale-label="c.nav.localeLabel"
    :column-titles="c.footer.columnTitles"
  >
    <template #brand>
      <p class="mb-2 flex items-center gap-2 font-display text-lg font-semibold">
        <img :src="mark" alt="" width="28" height="28" class="size-7">Othra
      </p>
    </template>
  </SiteFooter>
</template>
