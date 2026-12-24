-- +goose Up
-- +goose StatementBegin

-- SECURITY: names a project in any org before the caller's reach is checked; it returns only the ids and slugs every later read is scoped by.
CREATE FUNCTION {{.Schema}}.{{.TablePrefix}}resolve_project_by_public_id(p_public_id text)
RETURNS TABLE (id uuid, org_id uuid, slug text, org_slug text)
LANGUAGE sql STABLE
SECURITY DEFINER
SET search_path = {{.Schema}}, pg_catalog, pg_temp
AS $$
  SELECT p.id, p.org_id, p.slug, o.slug
  FROM {{.Schema}}.{{.TablePrefix}}projects p
  JOIN {{.Schema}}.{{.TablePrefix}}orgs o ON o.id = p.org_id
  WHERE p.public_id = p_public_id
  LIMIT 1;
$$;

REVOKE ALL ON FUNCTION {{.Schema}}.{{.TablePrefix}}resolve_project_by_public_id(text) FROM PUBLIC;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP FUNCTION IF EXISTS {{.Schema}}.{{.TablePrefix}}resolve_project_by_public_id(text);

-- +goose StatementEnd
