<script setup lang="ts">
import type { SiteCopy } from '../content';
import PhraseRotator from '../components/PhraseRotator.vue';
import SignInHero from '../mocks/SignInHero.vue';
import StagePauseButton from '../shared/components/StagePauseButton.vue';
import { site } from '../site';

const props = defineProps<{ copy: SiteCopy['hero'], mocks: SiteCopy['mocks'], pauseLabel: string, playLabel: string }>();

const hero = {
  tabs: props.mocks.tabs,
  card: props.mocks.card,
  portal: props.mocks.portal,
  alt: props.mocks.heroAlt,
};
</script>

<template>
  <section id="top" class="-mt-20 pt-36 pb-16 md:pb-24">
    <div class="mx-auto max-w-6xl px-4 md:px-6">
      <div class="max-w-4xl">
        <p class="badge badge-ghost hairline font-mono text-eyebrow uppercase">
          {{ copy.eyebrow }}
        </p>
        <h1 class="mt-6 font-display text-display-1 font-semibold text-balance">
          {{ copy.prefix }}<br>
          <PhraseRotator :phrases="copy.phrases" />
        </h1>
        <span class="sr-only">{{ copy.phrases.slice(1).join(', ') }}</span>
        <p class="mt-6 text-lead text-base-content/70">
          {{ copy.sub }}
        </p>
        <div class="mt-8 flex flex-col gap-3 sm:flex-row sm:gap-4">
          <a class="btn btn-primary" :href="site.loginUrl">{{ copy.primaryCta }}</a>
          <a class="btn btn-ghost hairline" :href="site.githubUrl">{{ copy.secondaryCta }}</a>
        </div>
        <p data-proof class="mt-4 text-ui text-base-content/70">
          {{ copy.proof }}
        </p>
      </div>
      <div class="relative mt-6">
        <SignInHero :copy="hero" />
        <div data-stage-pause class="absolute end-4 top-4 z-10">
          <StagePauseButton :pause-label="pauseLabel" :play-label="playLabel" />
        </div>
      </div>
    </div>
  </section>
</template>
