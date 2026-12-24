<script setup lang="ts">
import type { SiteCopy } from '../content';
import { computed } from 'vue';
import { keepWhole } from '../components/keepWhole';
import { site } from '../site';

const props = defineProps<{ copy: SiteCopy['openSource'] }>();

const cards = computed(() => [
  { ...props.copy.cloud, links: [{ label: props.copy.cloud.cta, href: site.loginUrl, primary: true }] },
  {
    ...props.copy.selfHost,
    links: [
      { label: props.copy.selfHost.guide, href: site.selfHostUrl, primary: true },
      { label: props.copy.selfHost.docs, href: site.docsUrl, primary: false },
    ],
  },
]);
</script>

<template>
  <section id="open-source" class="py-16 md:py-24">
    <div class="mx-auto max-w-6xl px-4 md:px-6">
      <div class="flex max-w-3xl flex-col gap-4">
        <p class="badge badge-ghost hairline font-mono text-eyebrow">
          {{ copy.eyebrow }}
        </p>
        <h2 class="font-display text-display-2 font-semibold">
          {{ copy.title }}
        </h2>
        <p class="text-lead text-base-content/70">
          <template v-for="(part, i) in keepWhole(copy.body)" :key="i">
            <span v-if="part.whole" class="whitespace-nowrap">{{ part.text }}</span><template v-else>
              {{ part.text }}
            </template>
          </template>
        </p>
        <div class="flex flex-wrap items-center gap-3">
          <span class="badge badge-lg hairline bg-base-100 font-mono">{{ copy.license }}</span>
          <a class="link font-semibold link-primary" :href="site.githubUrl">{{ copy.github }}</a>
        </div>
      </div>
      <div class="mt-6 grid gap-6 md:grid-cols-2">
        <div
          v-for="card in cards"
          :key="card.title"
          class="card hairline flex flex-col gap-4 bg-base-100 p-6 shadow-card"
        >
          <div class="flex flex-col gap-1">
            <h3 class="text-h3 font-semibold">
              {{ card.title }}
            </h3>
            <p class="text-base-content/70">
              {{ card.body }}
            </p>
          </div>
          <ul class="flex flex-1 flex-col gap-2">
            <li v-for="item in card.items" :key="item" class="flex items-start gap-2">
              <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="mt-1 size-4 shrink-0 text-primary" aria-hidden="true"><path d="M20 6 9 17l-5-5" /></svg>
              <span class="min-w-0 break-words"><template v-for="(part, j) in keepWhole(item)" :key="j"><span v-if="part.whole" class="whitespace-nowrap">{{ part.text }}</span><template v-else>{{ part.text }}</template></template></span>
            </li>
          </ul>
          <div class="flex flex-wrap gap-3">
            <a
              v-for="link in card.links"
              :key="link.href"
              class="btn"
              :class="link.primary ? 'btn-primary' : 'btn-ghost hairline'"
              :href="link.href"
            >{{ link.label }}</a>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
