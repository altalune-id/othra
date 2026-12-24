<script setup lang="ts">
import type { SiteCopy } from '../content';

defineProps<{ copy: SiteCopy['standards'] }>();
</script>

<template>
  <section id="standards" class="py-16 md:py-24">
    <div class="mx-auto flex max-w-6xl flex-col gap-6 px-4 sm:items-center sm:text-center md:px-6">
      <p class="badge badge-ghost hairline font-mono text-eyebrow">
        {{ copy.eyebrow }}
      </p>
      <h2 class="font-display text-display-2 font-semibold">
        {{ copy.title }}
      </h2>
      <ul class="flex flex-wrap gap-2 sm:justify-center">
        <li v-for="badge in copy.badges" :key="badge" class="badge badge-lg hairline h-auto min-h-(--size) bg-base-100 py-1 font-mono leading-snug">
          {{ badge }}
        </li>
      </ul>
    </div>
  </section>
</template>
