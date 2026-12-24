import type { Meta, StoryObj } from '@storybook/vue3-vite';
import { tabs } from './fixtures';
import TokenClaims from './TokenClaims.vue';

const meta: Meta<typeof TokenClaims> = {
  title: 'Mocks/TokenClaims',
  component: TokenClaims,
  args: { claims: tabs[0]!.claims, shown: true },
  render: args => ({
    components: { TokenClaims },
    setup: () => ({ args }),
    template: `<div class="p-6" aria-hidden="true"><TokenClaims v-bind="args" /></div>`,
  }),
};
export default meta;

export const Hidden: StoryObj<typeof TokenClaims> = { args: { shown: false } };
export const Shown: StoryObj<typeof TokenClaims> = {};
