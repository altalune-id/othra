<script setup lang="ts">
import type { SiteCopy } from '../content';
import { site } from '../site';

defineProps<{ copy: SiteCopy['finalCta'] }>();
</script>

<template>
  <section id="get-started" class="px-4 pb-16 md:px-6 md:pb-24">
    <div class="stage mx-auto max-w-6xl px-4 py-20 text-center md:px-6">
      <div class="mx-auto max-w-2xl">
        <h2 class="font-display text-display-2 font-semibold">
          {{ copy.title }}
        </h2>
        <div class="mt-8 flex flex-col justify-center gap-3 sm:flex-row sm:gap-4">
          <a class="btn btn-primary btn-lg" :href="site.loginUrl">{{ copy.cta }}</a>
          <a class="btn btn-lg btn-ghost hairline" :href="site.githubUrl">{{ copy.github }}</a>
        </div>
      </div>
    </div>
  </section>
</template>
