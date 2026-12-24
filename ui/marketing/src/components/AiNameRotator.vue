<script setup lang="ts">
import { computed, shallowRef, useTemplateRef } from 'vue';
import { useInView } from '../shared/composables/useInView';
import { useReducedMotion } from '../shared/composables/useReducedMotion';
import { useTimeline } from '../shared/composables/useTimeline';

const props = defineProps<{ names: string[] }>();

const STEP_MS = 2800;
const rest = computed(() => props.names.length - 1);
const index = shallowRef(rest.value);
const root = useTemplateRef<HTMLElement>('root');

useTimeline({
  intro: props.names.map((_, i) => ({ at: i * STEP_MS, run: () => (index.value = i) })),
  introMs: rest.value * STEP_MS,
  loop: [],
  loopMs: 60000,
  inView: useInView(root),
  reduced: useReducedMotion(),
  onReset: () => (index.value = rest.value),
});
</script>

<template>
  <span ref="root">
    <span class="sr-only">{{ names.join(', ') }}</span>
    <span aria-hidden="true" data-ai-name class="font-semibold text-primary">{{ names[index] }}</span>
  </span>
</template>
