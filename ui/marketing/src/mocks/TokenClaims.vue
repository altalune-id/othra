<script setup lang="ts">
defineProps<{ claims: { k: string, v: string }[], shown: boolean }>();
</script>

<template>
  <div class="token-claims w-65 rounded-box bg-neutral p-4 font-mono text-xs leading-5 text-neutral-content shadow-card" :class="{ invisible: !shown }">
    <p
      v-for="(claim, i) in claims"
      :key="claim.k"
      class="claim-line truncate"
      :class="shown ? 'is-shown' : 'invisible'"
      :style="{ '--i': i }"
    >
      <span class="text-(--teal-soft)">{{ claim.k }}</span> {{ claim.v }}
    </p>
  </div>
</template>
