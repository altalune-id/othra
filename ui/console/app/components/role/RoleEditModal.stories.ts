import type { Meta, StoryObj } from '@storybook/vue3-vite';
import RoleEditModal from './RoleEditModal.vue';

const meta = {
  title: 'Roles/RoleEditModal',
  component: RoleEditModal,
  args: { open: true, name: '', description: '', permissions: [] },
} satisfies Meta<typeof RoleEditModal>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Create: Story = {};

export const Edit: Story = {
  args: { editing: true, name: 'Webhook editor', description: 'Manages webhooks.', permissions: ['org:read', 'project:read', 'webhook:read', 'webhook:write'] },
};

export const WithError: Story = {
  args: { name: 'Viewer', permissions: ['webhook:read'], error: { message: 'A role named Viewer already exists', reference: 'Ref: req-1' }, fieldErrors: { name: 'A role named Viewer already exists' } },
};
