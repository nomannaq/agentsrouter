package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_18_172805_grant_app_role", Run: grantAppRole},
	{Name: "2026_12_18_175036_create_orgs_table", Run: createOrgsTable},
	{Name: "2026_12_18_175041_create_memberships_table", Run: createMembershipsTable},
	{Name: "2026_12_18_180822_create_user_org_ids_function", Run: createUserOrgIdsFunction},
	{Name: "2026_12_18_183057_create_api_keys_table", Run: createApiKeysTable},
	{Name: "2026_12_18_183101_create_api_key_lookup_function", Run: createApiKeyLookupFunction},
	{Name: "2026_12_18_212312_create_invitations_table", Run: createInvitationsTable},
	{Name: "2026_12_18_212315_create_invitation_functions", Run: createInvitationFunctions},
	{Name: "2026_12_18_230504_create_audit_events_table", Run: createAuditEventsTable},
	{Name: "2026_12_19_000001_create_invitation_token_exists_function", Run: createInvitationTokenExistsFunction},
	{Name: "2026_12_19_142647_create_invitation_has_account_function", Run: createInvitationHasAccountFunction},
	{Name: "2026_12_19_143116_add_declined_to_invitations", Run: addDeclinedToInvitations},
	{Name: "2026_12_19_144758_create_invitations_for_email_function", Run: createInvitationsForEmailFunction},
	{Name: "2026_12_20_010000_require_org_owner", Run: requireOrgOwner},
	{Name: "2026_12_20_100000_create_provider_keys_table", Run: createProviderKeysTable},
	{Name: "2026_12_20_100001_add_provider_key_audit_actions", Run: addProviderKeyAuditActions},
	{Name: "2026_12_20_200000_create_provider_requests_table", Run: createProviderRequestsTable},
	{Name: "2026_12_20_300000_add_provider_id_to_audit_events", Run: addProviderIDToAuditEvents},
	{Name: "2026_12_21_185511_create_calls_table", Run: createCallsTable},
}
