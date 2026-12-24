import type { Meta, StoryObj } from '@storybook/vue3-vite';
import ClientPickerMock from './ClientPickerMock.vue';
import { picker } from './fixtures';

const meta: Meta<typeof ClientPickerMock> = {
  title: 'Mocks/ClientPickerMock',
  component: ClientPickerMock,
  args: { copy: picker },
  render: args => ({
    components: { ClientPickerMock },
    setup: () => ({ args }),
    template: `<div class="max-w-xl p-6"><ClientPickerMock v-bind="args" /></div>`,
  }),
};
export default meta;

type Story = StoryObj<typeof ClientPickerMock>;

export const Before: Story = { args: { chosen: false } };
export const After: Story = { args: { chosen: true } };
export const Looping: Story = {};
