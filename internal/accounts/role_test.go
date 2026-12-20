package accounts

import "testing"

func TestRoleAtLeast(t *testing.T) {
	tests := []struct {
		role, other Role
		want        bool
	}{
		{RoleOwner, RoleOwner, true},
		{RoleOwner, RoleAdmin, true},
		{RoleOwner, RoleMember, true},
		{RoleAdmin, RoleOwner, false},
		{RoleAdmin, RoleAdmin, true},
		{RoleAdmin, RoleMember, true},
		{RoleMember, RoleOwner, false},
		{RoleMember, RoleAdmin, false},
		{RoleMember, RoleMember, true},
		{RoleMember, Role("guest"), false},
		{Role("guest"), RoleMember, false},
	}
	for _, tt := range tests {
		if got := tt.role.atLeast(tt.other); got != tt.want {
			t.Errorf("%s atLeast %s = %v, want %v", tt.role, tt.other, got, tt.want)
		}
	}
}
