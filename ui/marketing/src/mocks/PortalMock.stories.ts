import type { Meta, StoryObj } from '@storybook/vue3-vite';
import { portalMock } from './fixtures';
import PortalMock from './PortalMock.vue';

const meta: Meta<typeof PortalMock> = {
  title: 'Mocks/PortalMock',
  component: PortalMock,
  args: { copy: portalMock },
  render: args => ({
    components: { PortalMock },
    setup: () => ({ args }),
    template: `<div class="max-w-3xl p-6"><PortalMock v-bind="args" /></div>`,
  }),
};
export default meta;

type Story = StoryObj<typeof PortalMock>;

export const Default: Story = { args: { removing: false } };
export const Removing: Story = { args: { removing: true } };
