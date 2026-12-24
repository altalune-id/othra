<script setup lang="ts">
defineProps<{ text: string, shown: boolean }>();
</script>

<template>
  <span class="token-pill badge badge-lg gap-2 border-0 bg-neutral font-mono text-neutral-content" :class="shown ? 'is-shown' : 'invisible'">
    <span class="relative inline-flex size-2">
      <span class="absolute inset-0 animate-live-dot rounded-full bg-success" />
      <span class="relative size-2 rounded-full bg-success" />
    </span>
    {{ text }}
  </span>
</template>
