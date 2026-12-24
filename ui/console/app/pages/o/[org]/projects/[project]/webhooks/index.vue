<script setup lang="ts">
import PageHeader from '#base/components/ui/PageHeader.vue';
import ProjectReadOnlyNote from '~/components/project/ProjectReadOnlyNote.vue';
import WebhookCreateModal from '~/components/webhook/create/WebhookCreateModal.vue';
import WebhookList from '~/components/webhook/list/WebhookList.vue';
import { useCan } from '~/composables/useCan';
import { useOrgsStore } from '~/stores/orgs';
import { useProjectsStore } from '~/stores/projects';

const route = useRoute();
const { t } = useI18n();
const orgs = useOrgsStore();
const projects = useProjectsStore();
const canRead = useCan('webhook:read');
const canWrite = useCan('webhook:write');
const org = computed(() => orgs.bySlug(route.params.org as string));
const project = computed(() =>
  projects.items.find(item => item.orgId === org.value?.id && item.slug === route.params.project),
);

if (!project.value) {
  throw createError({ statusCode: 404, statusMessage: t('error.project_not_found'), fatal: true });
}

useHead({ title: () => `${project.value?.name ?? t('project.title')} · ${t('webhooks.title')} · Othra` });
</script>

<template>
  <div v-if="org && project" class="flex flex-col gap-4">
    <PageHeader :title="t('webhooks.title')" :description="t('webhooks.subtitle')">
      <template v-if="canWrite" #actions>
        <WebhookCreateModal :org-id="org.id" :project-id="project.id" />
      </template>
    </PageHeader>
    <ProjectReadOnlyNote v-if="!canRead" :text="t('webhooks.no_access')" />
    <ProjectReadOnlyNote v-else-if="!canWrite" />
    <WebhookList v-if="canRead" :org-id="org.id" :project-id="project.id" />
  </div>
</template>
