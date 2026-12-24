<script setup lang="ts">
import { computed, reactive, useTemplateRef } from 'vue';
import { useInView } from '../shared/composables/useInView';
import { useReducedMotion } from '../shared/composables/useReducedMotion';
import { useTimeline } from '../shared/composables/useTimeline';

const props = withDefaults(defineProps<{
  copy: { alt: string, title: string, tiles: [string, string, string], clientId: string },
  chosen?: boolean,
}>(), { chosen: undefined });

const final = () => ({ chosen: true, chip: true, live: false });
const state = reactive(props.chosen === false ? { chosen: false, chip: false, live: false } : final());

const root = useTemplateRef<HTMLElement>('root');
const inView = useInView(root);

useTimeline({
  loop: [
    { at: 0, run: () => Object.assign(state, { chosen: false, chip: false, live: true }) },
    { at: 600, run: () => (state.chosen = true) },
    { at: 1400, run: () => (state.chip = true) },
    { at: 5600, run: () => Object.assign(state, { chosen: false, chip: false }) },
  ],
  loopMs: 6000,
  inView: computed(() => inView.value && props.chosen === undefined),
  reduced: useReducedMotion(),
  onReset: () => {
    if (props.chosen === undefined) {
      Object.assign(state, final());
    }
  },
});

const icons = [
  'M2 12h20M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z',
  'M7 2h10a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2zM12 18h.01',
  'M12 22v-5M15 8V2M17 8a1 1 0 0 1 1 1v4a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V9a1 1 0 0 1 1-1zM9 8V2',
];
</script>

<template>
  <div ref="root" role="img" :aria-label="copy.alt" class="card w-full max-w-md rounded-box border border-base-300 bg-base-100 p-6 shadow-card">
    <div aria-hidden="true" class="flex flex-col gap-4 text-ui">
      <p class="text-base font-semibold">
        {{ copy.title }}
      </p>
      <div class="grid grid-cols-3 gap-3">
        <div
          v-for="(tile, i) in copy.tiles"
          :key="tile"
          class="picker-tile flex flex-col items-center gap-2 rounded-box border border-base-300 bg-base-100 px-2 py-4"
          :class="{ 'is-chosen': i === 0 && state.chosen }"
        >
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" class="size-6 text-primary">
            <circle v-if="i === 0" cx="12" cy="12" r="10" />
            <path :d="icons[i]" />
          </svg>
          <span class="font-medium">{{ tile }}</span>
        </div>
      </div>
      <span
        class="client-id-chip badge badge-lg self-start border-base-300 bg-base-200 font-mono"
        :class="state.chip ? { 'is-shown': state.live } : 'invisible'"
      >{{ copy.clientId }}</span>
    </div>
  </div>
</template>
