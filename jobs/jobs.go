package jobs

var All = []any{
	ExpireInvitations{},
	ExpireReservations{},
	PruneOAuth{},
	PruneRefusedKeyUses{},
	VerifyProviderKey{},
}
