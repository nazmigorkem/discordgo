package discordgo

import "testing"

func TestGuildRoleDeleteBelowRoleID(t *testing.T) {
	testCases := []struct {
		roleID string
		want   string
	}{
		{roleID: "201", want: "202"},
		{roleID: "202", want: "203"},
		{roleID: "203", want: "205"},
		{roleID: "205", want: "100"},
	}

	for _, testCase := range testCases {
		state := NewState()
		err := state.GuildAdd(&Guild{
			ID: "100",
			Roles: []*Role{
				{ID: "100", Position: 0},
				{ID: "205", Position: 1},
				{ID: "204", Position: 2, Managed: true},
				{ID: "203", Position: 3},
				{ID: "202", Position: 3},
				{ID: "201", Position: 4},
			},
		})
		if err != nil {
			t.Fatal(err)
		}

		event := &GuildRoleDelete{GuildID: "100", RoleID: testCase.roleID}

		err = state.OnInterface(&Session{StateEnabled: true}, event)
		if err != nil {
			t.Fatal(err)
		}

		if event.BelowRoleID != testCase.want {
			t.Errorf("role %s: got below %q, want %q", testCase.roleID, event.BelowRoleID, testCase.want)
		}

		_, err = state.Role("100", testCase.roleID)
		if err != ErrStateNotFound {
			t.Errorf("role %s: still in state after delete", testCase.roleID)
		}
	}
}
