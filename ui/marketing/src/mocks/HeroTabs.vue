<script setup lang="ts">
defineProps<{ tabs: string[], active: number }>();
</script>

<template>
  <div class="tabs tabs-box w-full flex-nowrap justify-center text-ui sm:w-auto">
    <span
      v-for="(label, i) in tabs"
      :key="label"
      class="hero-tab tab relative flex-1 overflow-hidden whitespace-nowrap sm:flex-none"
      :class="i === active ? 'tab-active' : 'text-base-content/70'"
    >
      {{ label }}
      <span class="hero-tab-bar absolute inset-x-0 bottom-0 h-0.5 bg-primary" />
    </span>
  </div>
</template>
