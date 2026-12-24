<script setup lang="ts">
import { computed, reactive, useTemplateRef } from 'vue';
import { useInView } from '../shared/composables/useInView';
import { useReducedMotion } from '../shared/composables/useReducedMotion';
import { useTimeline } from '../shared/composables/useTimeline';

const props = withDefaults(defineProps<{
  copy: { alt: string, name: string, identifier: string, checking: string, verified: string, allowedHosts: string, host: string },
  verified?: boolean,
}>(), { verified: undefined });

const final = () => ({ verified: true, host: true, live: false });
const state = reactive(props.verified === false ? { verified: false, host: false, live: false } : final());

const root = useTemplateRef<HTMLElement>('root');
const inView = useInView(root);

useTimeline({
  loop: [
    { at: 0, run: () => Object.assign(state, { verified: false, host: false, live: true }) },
    { at: 1500, run: () => (state.verified = true) },
    { at: 2200, run: () => (state.host = true) },
    { at: 5600, run: () => Object.assign(state, { verified: false, host: false }) },
  ],
  loopMs: 6000,
  inView: computed(() => inView.value && props.verified === undefined),
  reduced: useReducedMotion(),
  onReset: () => {
    if (props.verified === undefined) {
      Object.assign(state, final());
    }
  },
});
</script>

<template>
  <div ref="root" role="img" :aria-label="copy.alt" class="card w-full max-w-md min-w-0 rounded-box border border-base-300 bg-base-100 p-6 shadow-card">
    <div aria-hidden="true" class="flex min-w-0 flex-col gap-4 text-ui">
      <div class="flex flex-wrap items-start justify-between gap-2">
        <div class="flex min-w-0 flex-col gap-1">
          <p class="text-base font-semibold">
            {{ copy.name }}
          </p>
          <span class="font-mono break-all text-base-content/70">{{ copy.identifier }}</span>
        </div>
        <span v-if="state.verified" class="verified-badge badge badge-success shrink-0 gap-1" :class="{ 'is-shown': state.live }">
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="size-3.5"><path d="M20 6 9 17l-5-5" /></svg>
          {{ copy.verified }}
        </span>
        <span v-else class="badge shrink-0 gap-1.5 border-base-300">
          <span class="loading loading-spinner loading-xs" />
          {{ copy.checking }}
        </span>
      </div>
      <div class="flex flex-col gap-2 border-t border-base-300 pt-4">
        <span class="font-semibold">{{ copy.allowedHosts }}</span>
        <span class="input input-sm w-full items-center">
          <span class="host-chip badge badge-sm border-base-300 bg-base-200 font-mono" :class="{ invisible: !state.host }">{{ copy.host }}</span>
        </span>
      </div>
    </div>
  </div>
</template>
