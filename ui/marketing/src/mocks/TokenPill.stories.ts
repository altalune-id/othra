import type { Meta, StoryObj } from '@storybook/vue3-vite';
import { tabs } from './fixtures';
import TokenPill from './TokenPill.vue';

const meta: Meta<typeof TokenPill> = {
  title: 'Mocks/TokenPill',
  component: TokenPill,
  args: { text: tabs[0]!.pill, shown: true },
  render: args => ({
    components: { TokenPill },
    setup: () => ({ args }),
    template: `<div class="p-6" aria-hidden="true"><TokenPill v-bind="args" /></div>`,
  }),
};
export default meta;

export const Hidden: StoryObj<typeof TokenPill> = { args: { shown: false } };
export const Shown: StoryObj<typeof TokenPill> = {};
