# Install Othra with an AI agent

Steps for a coding agent that sets up Othra with Docker Compose for its user. A person can follow them too.

## Rules

- Ask the user before installing software, changing a port, or writing outside the `othra` folder.
- Generate secrets with `openssl rand -hex 32`. Never print them, never commit them.
- Never overwrite or delete an existing `.env`. Never run `docker compose down -v`: it deletes the data.
- Never change `OTHRA_SECRETS_ENCRYPTION_KEY` once Othra has started with it.
- Never paste the install link anywhere but to the user: whoever opens it becomes the owner.

## Steps

1. Check the tools: `docker compose version` (Compose v2), `openssl version`, `curl --version`, `tar --version`. If one
   is missing, tell the user and stop.
2. Ask the user:
   1. whether this is a trial on this machine or a server others will reach;
   2. whether to use port 5150;
   3. for a server: the public `https://` URL, who runs the HTTPS reverse proxy, and the mail settings (an SMTP server,
      or a Resend API key). Othra refuses to start in production without them. This runbook does not set up the proxy.
3. If `othra/.env` already exists, stop and ask the user: it holds the encryption key and the database passwords.
   Otherwise create the folder, download the files and generate the secrets:

   ```bash
   mkdir -p othra && cd othra
   base=https://github.com/altalune-id/othra/releases/latest/download
   curl -fsSLO "$base/compose.yaml"
   curl -fsSL "$base/othra-db.tar.gz" | tar -xzf -
   test -e .env || {
     curl -fsSL -o .env "$base/compose.env.example"
     for key in OTHRA_HTTP_STATE_SECRET OTHRA_SECRETS_ENCRYPTION_KEY POSTGRES_PASSWORD \
       DB_MIGRATOR_PASSWORD DB_SERVICE_PASSWORD; do
       echo "$key=$(openssl rand -hex 32)" >> .env
     done
   }
   ```

4. Edit `.env`:
   1. For another port, set `OTHRA_PORT=127.0.0.1:<port>` and `OTHRA_HTTP_BASE_URL=http://localhost:<port>`.
   2. For a server, set `OTHRA_ENV=production`, `OTHRA_HTTP_BASE_URL` and the `OTHRA_MAIL_*` lines. Ask the user to type
      the mail password or API key into the file themselves.
5. Start it: `docker compose up -d --wait`.
6. Check it:
   1. `docker compose ps` shows `postgres` and `othra` as `healthy` within 2 minutes.
   2. `curl -fsS http://localhost:5150/healthz` succeeds (use the chosen port).
   3. If not, read `docker compose logs othra --tail=50` and fix what the error names. A line starting `config:` names
      the setting.
7. Report to the user:
   1. the install link, from `docker compose logs othra | grep 'install?token='`; they create the first owner there
      (a restart before that prints a new link);
   2. the console URL, `<base URL>/console/`;
   3. where `.env` is, and that it must be backed up;
   4. how to stop (`docker compose down`) and upgrade (fetch `compose.yaml` and `othra-db.tar.gz` again as in step 3, then
      `docker compose pull && docker compose up -d --wait`);
   5. for a trial: emails are printed to the log, not sent.

## Optional settings

Add to `.env`, then run `docker compose up -d`. Keys are listed in
[the README](https://github.com/altalune-id/othra#configuration) and in full in
[.env.reference](https://github.com/altalune-id/othra/blob/main/.env.reference).
