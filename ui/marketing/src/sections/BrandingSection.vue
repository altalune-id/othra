<script setup lang="ts">
import type { SiteCopy } from '../content';
import { keepWhole } from '../components/keepWhole';
import BrandSwap from '../mocks/BrandSwap.vue';
import StagePauseButton from '../shared/components/StagePauseButton.vue';

const props = defineProps<{ copy: SiteCopy['branding'], mocks: SiteCopy['mocks'], pauseLabel: string, playLabel: string }>();

const brand = { ...props.mocks.brand, card: props.mocks.card };
</script>

<template>
  <section id="branding" class="bg-base-200 py-16 md:py-24">
    <div class="mx-auto grid max-w-6xl grid-cols-1 items-center gap-6 px-4 md:px-6 lg:grid-cols-12">
      <div class="lg:col-span-5">
        <p class="badge badge-ghost hairline font-mono text-eyebrow">
          {{ copy.eyebrow }}
        </p>
        <h2 class="mt-4 font-display text-display-2 font-semibold">
          <template v-for="(part, i) in keepWhole(copy.title)" :key="i">
            <span v-if="part.whole" class="whitespace-nowrap">{{ part.text }}</span><template v-else>
              {{ part.text }}
            </template>
          </template>
        </h2>
        <p class="mt-4 text-lead text-base-content/70">
          {{ copy.body }}
        </p>
      </div>
      <div class="relative lg:col-span-7">
        <BrandSwap :copy="brand" />
        <div data-stage-pause class="absolute end-3 top-3 z-10">
          <StagePauseButton :pause-label="pauseLabel" :play-label="playLabel" />
        </div>
      </div>
    </div>
  </section>
</template>
