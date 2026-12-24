<script setup lang="ts">
import { keepWhole } from './keepWhole';

defineProps<{
  eyebrow?: string,
  title: string,
  body: string,
  bullets?: string[],
  image?: { src: string, alt: string, width: number, height: number },
  reverse?: boolean,
  url?: string,
}>();

defineSlots<{ default?: () => unknown, visual?: () => unknown, controls?: () => unknown }>();
</script>

<template>
  <div class="grid grid-cols-1 items-center gap-6 lg:grid-cols-12">
    <div class="lg:col-span-5">
      <p
        v-if="eyebrow"
        class="badge badge-ghost hairline mb-4 font-mono text-eyebrow uppercase"
      >
        {{ eyebrow }}
      </p>
      <h2 class="font-display text-display-2 font-semibold">
        <template v-for="(part, i) in keepWhole(title)" :key="i">
          <span v-if="part.whole" class="whitespace-nowrap">{{ part.text }}</span><template v-else>
            {{ part.text }}
          </template>
        </template>
      </h2>
      <p class="mt-4 text-lead text-base-content/70">
        {{ body }}
      </p>
      <slot />
      <ul v-if="bullets?.length" class="mt-6 space-y-2">
        <li v-for="bullet in bullets" :key="bullet" class="flex gap-2">
          <svg
            class="mt-1 size-4 shrink-0 text-primary"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="3"
            aria-hidden="true"
          >
            <path d="M5 12l5 5L20 7" />
          </svg>
          {{ bullet }}
        </li>
      </ul>
    </div>
    <div data-visual class="lg:col-span-7" :class="reverse && 'lg:order-first'">
      <div v-if="$slots.controls" data-controls class="mb-2 flex justify-end">
        <slot name="controls" />
      </div>
      <div class="mockup-browser border border-base-300 bg-base-200 shadow-card">
        <div class="mockup-browser-toolbar max-sm:before:hidden">
          <div v-if="url" class="input h-8 min-w-0 overflow-hidden font-mono text-ui whitespace-nowrap">
            <span data-host class="truncate sm:hidden">{{ url.split('/')[0] }}</span>
            <span data-path class="hidden truncate sm:block">{{ url }}</span>
          </div>
        </div>
        <div class="bg-base-100">
          <slot name="visual">
            <img
              v-if="image"
              :src="image.src"
              :alt="image.alt"
              :width="image.width"
              :height="image.height"
              class="h-auto w-full"
              loading="lazy"
            >
          </slot>
        </div>
      </div>
    </div>
  </div>
</template>
