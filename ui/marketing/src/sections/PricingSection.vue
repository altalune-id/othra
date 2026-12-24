<script setup lang="ts">
import type { SiteCopy } from '../content';

defineProps<{ copy: SiteCopy['pricing'] }>();
</script>

<template>
  <section id="pricing" class="border-y border-base-300 bg-base-200 py-8">
    <p class="mx-auto max-w-3xl px-4 text-lead font-semibold sm:text-center md:px-6">
      {{ copy.body }}
    </p>
  </section>
</template>
