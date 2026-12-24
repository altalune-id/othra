<script setup lang="ts">
import type { SiteCopy } from '../content';
import { useTemplateRef } from 'vue';
import AiNameRotator from '../components/AiNameRotator.vue';
import AiSetupSwitch from '../components/AiSetupSwitch.vue';
import FeatureBlock from '../components/FeatureBlock.vue';
import ResourceServerMock from '../mocks/ResourceServerMock.vue';
import StagePauseButton from '../shared/components/StagePauseButton.vue';
import { track } from '../shared/track';
import { site } from '../site';

defineProps<{ copy: SiteCopy['ai'], copyBar: SiteCopy['copyBar'], mocks: SiteCopy['mocks'], pauseLabel: string, playLabel: string }>();

const setup = useTemplateRef<{ focus: () => Promise<void> }>('setup');

async function focusCopy(event: MouseEvent) {
  event.preventDefault();
  track('hero_add_to_ai_click');
  await setup.value?.focus();
  history.replaceState(history.state, '', '#connect');
}
</script>

<template>
  <section id="ai" class="py-16 md:py-24">
    <div class="mx-auto max-w-6xl px-4 md:px-6">
      <FeatureBlock :eyebrow="copy.eyebrow" :title="copy.title" :body="copy.body" :url="mocks.serverUrl" reverse>
        <p class="mt-4 text-lead">
          {{ copy.ask }} <AiNameRotator :names="copy.names" />
        </p>
        <a class="btn btn-primary mt-6" href="#connect" @click="focusCopy">{{ copy.cta }}</a>
        <div id="connect" class="mt-4">
          <AiSetupSwitch ref="setup" :copy="copyBar" :url="site.mcpUrl" />
        </div>
        <p class="mt-3 text-ui text-base-content/70">
          {{ copy.trust }}
        </p>
        <template #controls>
          <div data-stage-pause class="shrink-0">
            <StagePauseButton :pause-label="pauseLabel" :play-label="playLabel" />
          </div>
        </template>
        <template #visual>
          <div class="grid min-w-0 place-items-center p-4 sm:p-8">
            <ResourceServerMock :copy="mocks.resourceServer" />
          </div>
        </template>
      </FeatureBlock>
    </div>
  </section>
</template>
