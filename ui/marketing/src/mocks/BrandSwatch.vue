<script setup lang="ts">
defineProps<{ name: string, hex: string, active: boolean }>();
</script>

<template>
  <span class="brand-swatch flex items-center gap-2 rounded-field border border-base-300 bg-base-100 px-2 py-1.5 text-ui" :class="{ 'is-active': active }">
    <span class="size-4 shrink-0 rounded-full border border-base-300" :style="{ background: hex }" />
    <span class="font-medium">{{ name }}</span>
    <span class="font-mono text-base-content/70">{{ hex }}</span>
  </span>
</template>
