import type { Meta, StoryObj } from '@storybook/vue3-vite';
import { resourceServer } from './fixtures';
import ResourceServerMock from './ResourceServerMock.vue';

const meta: Meta<typeof ResourceServerMock> = {
  title: 'Mocks/ResourceServerMock',
  component: ResourceServerMock,
  args: { copy: resourceServer },
  render: args => ({
    components: { ResourceServerMock },
    setup: () => ({ args }),
    template: `<div class="max-w-xl p-6"><ResourceServerMock v-bind="args" /></div>`,
  }),
};
export default meta;

type Story = StoryObj<typeof ResourceServerMock>;

export const Before: Story = { args: { verified: false } };
export const After: Story = { args: { verified: true } };
export const Looping: Story = {};
