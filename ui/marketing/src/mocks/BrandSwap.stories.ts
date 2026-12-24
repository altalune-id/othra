import type { Meta, StoryObj } from '@storybook/vue3-vite';
import BrandSwap from './BrandSwap.vue';
import { brand } from './fixtures';

const meta: Meta<typeof BrandSwap> = {
  title: 'Mocks/BrandSwap',
  component: BrandSwap,
  args: { copy: brand },
  render: args => ({
    components: { BrandSwap },
    setup: () => ({ args }),
    template: `<div class="max-w-xl p-6"><BrandSwap v-bind="args" /></div>`,
  }),
};
export default meta;

type Story = StoryObj<typeof BrandSwap>;

export const Acme: Story = { args: { active: 0 } };
export const Lumen: Story = { args: { active: 1 } };
export const KopiKita: Story = { args: { active: 2 } };
export const Looping: Story = {};
export const DarkSite: Story = { globals: { theme: 'site-dark' } };
