<script setup lang="ts">
import type { SiteCopy } from '../content';
import FeatureBlock from '../components/FeatureBlock.vue';
import ClientPickerMock from '../mocks/ClientPickerMock.vue';
import StagePauseButton from '../shared/components/StagePauseButton.vue';

defineProps<{ copy: SiteCopy['apps'], mocks: SiteCopy['mocks'], pauseLabel: string, playLabel: string }>();
</script>

<template>
  <section id="apps" class="py-16 md:py-24">
    <div class="mx-auto max-w-6xl px-4 md:px-6">
      <FeatureBlock :eyebrow="copy.eyebrow" :title="copy.title" :body="copy.body" :url="mocks.pickerUrl">
        <template #controls>
          <div data-stage-pause class="shrink-0">
            <StagePauseButton :pause-label="pauseLabel" :play-label="playLabel" />
          </div>
        </template>
        <template #visual>
          <div class="grid min-w-0 place-items-center p-4 sm:p-8">
            <ClientPickerMock :copy="mocks.picker" />
          </div>
        </template>
      </FeatureBlock>
    </div>
  </section>
</template>
