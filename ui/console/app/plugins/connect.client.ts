import type { Interceptor } from '@connectrpc/connect';
import { createClient } from '@connectrpc/connect';
import { createConnectTransport } from '@connectrpc/connect-web';
import { createRedirectOnce, isUnauthenticated } from '#base/lib/auth/unauthenticated';
import { AdminService } from '#gen/admin/v1/admin_pb';
import { APIKeyService } from '#gen/apikey/v1/apikey_pb';
import { AuthService } from '#gen/auth/v1/auth_pb';
import { ClientService } from '#gen/client/v1/client_pb';
import { EndUserService } from '#gen/enduser/v1/enduser_pb';
import { InviteService } from '#gen/invite/v1/invite_pb';
import { SigningKeyService } from '#gen/keys/v1/keys_pb';
import { MemberService } from '#gen/member/v1/member_pb';
import { OrgService } from '#gen/org/v1/org_pb';
import { ProjectService } from '#gen/project/v1/project_pb';
import { ResourceServerService } from '#gen/resourceserver/v1/resourceserver_pb';
import { RoleService } from '#gen/role/v1/role_pb';
import { UpstreamService } from '#gen/upstream/v1/upstream_pb';
import { WebhookService } from '#gen/webhook/v1/webhook_pb';
import { loginURL } from '~/lib/auth/urls';

// One Connect transport for every client: same origin as the app and cookie-bearing. A 401 sends the
// browser to /login once and returns here afterwards. Whoami has its own transport without that
// redirect, so an anonymous console (before credentials are required) stays usable.
export default defineNuxtPlugin({
  name: 'connect',
  setup() {
    const config = useRuntimeConfig();
    const apiUrl = config.public.apiUrl;
    const redirectOnce = createRedirectOnce(url => window.location.assign(url));
    const toLogin: Interceptor = next => async (req) => {
      try {
        return await next(req);
      } catch (err) {
        if (isUnauthenticated(err)) {
          redirectOnce(loginURL(apiUrl, window.location));
        }
        throw err;
      }
    };
    const options = {
      baseUrl: apiUrl || '/api',
      fetch: (input: RequestInfo | URL, init?: RequestInit) => globalThis.fetch(input, { ...init, credentials: 'include' }),
    };
    const transport = createConnectTransport({ ...options, interceptors: [toLogin] });
    const whoamiTransport = createConnectTransport(options);
    return {
      provide: {
        orgClient: createClient(OrgService, transport),
        projectClient: createClient(ProjectService, transport),
        apiKeyClient: createClient(APIKeyService, transport),
        webhookClient: createClient(WebhookService, transport),
        memberClient: createClient(MemberService, transport),
        roleClient: createClient(RoleService, transport),
        adminClient: createClient(AdminService, transport),
        inviteClient: createClient(InviteService, transport),
        signingKeyClient: createClient(SigningKeyService, transport),
        clientClient: createClient(ClientService, transport),
        resourceServerClient: createClient(ResourceServerService, transport),
        upstreamClient: createClient(UpstreamService, transport),
        endUserClient: createClient(EndUserService, transport),
        authClient: createClient(AuthService, whoamiTransport),
      },
    };
  },
});
