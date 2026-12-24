<script setup lang="ts">
import type { SiteCopy } from '../content';
import { computed } from 'vue';
import FaqList from '../components/FaqList.vue';
import { keepWhole } from '../components/keepWhole';
import { site } from '../site';

const props = defineProps<{ copy: SiteCopy['faq'] }>();

const lastAnswer = computed(() => props.copy.items[5]!.a.replace(site.githubUrl, ''));
</script>

<template>
  <section id="faq" class="py-16 md:py-24">
    <div class="px-4 md:px-6">
      <div class="mb-4 flex justify-center">
        <p class="badge badge-ghost hairline font-mono text-eyebrow">
          {{ copy.eyebrow }}
        </p>
      </div>
      <FaqList :title="copy.title" :items="copy.items">
        <template #item-6>
          <p>
            <template v-for="(part, i) in keepWhole(lastAnswer)" :key="i">
              <span v-if="part.whole" class="whitespace-nowrap">{{ part.text }}</span><template v-else>
                {{ part.text }}
              </template>
            </template><a class="link link-primary" :href="site.githubUrl">{{ site.githubUrl }}</a>
          </p>
        </template>
      </FaqList>
    </div>
  </section>
</template>
