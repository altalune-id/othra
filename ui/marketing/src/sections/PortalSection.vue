<script setup lang="ts">
import type { SiteCopy } from '../content';
import FeatureBlock from '../components/FeatureBlock.vue';
import PortalMock from '../mocks/PortalMock.vue';
import StagePauseButton from '../shared/components/StagePauseButton.vue';

const props = defineProps<{ copy: SiteCopy['portal'], mocks: SiteCopy['mocks'], pauseLabel: string, playLabel: string }>();

const portal = { ...props.mocks.portal, alt: props.mocks.portalAlt };
</script>

<template>
  <section id="portal" class="py-16 md:py-24">
    <div class="mx-auto max-w-6xl px-4 md:px-6">
      <FeatureBlock :eyebrow="copy.eyebrow" :title="copy.title" :body="copy.body" :url="mocks.portalUrl">
        <template #controls>
          <div data-stage-pause class="shrink-0">
            <StagePauseButton :pause-label="pauseLabel" :play-label="playLabel" />
          </div>
        </template>
        <template #visual>
          <PortalMock :copy="portal" />
        </template>
      </FeatureBlock>
    </div>
  </section>
</template>
