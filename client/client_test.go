package client

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseGroupRuleExpression(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:  "3 Groups",
			input: `"isMemberOfAnyGroup("00g1lghmvirItveA14x7", "00g360hu5bfvaBHP84x7", "00g1l7ll9aGlqnSg24x7")"`,
			expected: []string{
				"00g1lghmvirItveA14x7",
				"00g360hu5bfvaBHP84x7",
				"00g1l7ll9aGlqnSg24x7",
			},
		},
		{
			name:  "1 Group",
			input: `isMemberOfAnyGroup("00gar7xacmKf3wNAt4x7")`,
			expected: []string{
				"00gar7xacmKf3wNAt4x7",
			},
		},
		{
			name:  "isMemberOfGroupName with OR",
			input: `isMemberOfGroupName("20-my-team-name") || isMemberOfGroupName("20-my-other-team-name")`,
			expected: []string{
				"20-my-team-name",
				"20-my-other-team-name",
			},
		},
		{
			name:  "isMemberOfGroupName with AND",
			input: `isMemberOfGroupName("20-my-team-name") && isMemberOfGroupName("20-my-other-team-name")`,
			expected: []string{
				"20-my-team-name",
				"20-my-other-team-name",
			},
		},
		{
			name:  `isMemberOfGroupNameStartsWith. Note this doesn't work properly for now because it won't give the actual groups, just the prefix`,
			input: `isMemberOfGroupNameStartsWith("my-prefix-")`,
			expected: []string{
				"my-prefix-",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, parseGroupRuleExpression(tc.input))
		})
	}
}

func TestIntersectGroupNames(t *testing.T) {
	testCases := []struct {
		name         string
		groupsByUser [][]string
		expected     []string
	}{
		{
			name:         "no users",
			groupsByUser: nil,
			expected:     []string{},
		},
		{
			name:         "single user returns all their groups sorted",
			groupsByUser: [][]string{{"b", "a"}},
			expected:     []string{"a", "b"},
		},
		{
			name: "three users share one group",
			groupsByUser: [][]string{
				{"all", "team-a", "vpn"},
				{"all", "team-b", "vpn"},
				{"all", "team-c"},
			},
			expected: []string{"all"},
		},
		{
			name: "no shared group",
			groupsByUser: [][]string{
				{"team-a"},
				{"team-b"},
			},
			expected: []string{},
		},
		{
			name: "user without groups yields nothing",
			groupsByUser: [][]string{
				{"team-a"},
				{},
			},
			expected: []string{},
		},
		{
			name: "duplicate groups within a user list are uniqued",
			groupsByUser: [][]string{
				{"a", "a", "b"},
				{"a", "b"},
			},
			expected: []string{"a", "b"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, intersectGroupNames(tc.groupsByUser))
		})
	}
}

func TestUniqueUserNames(t *testing.T) {
	testCases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty",
			input:    nil,
			expected: []string{},
		},
		{
			name:     "no duplicates",
			input:    []string{"alice", "bob"},
			expected: []string{"alice", "bob"},
		},
		{
			name:     "exact duplicates keep first-seen order",
			input:    []string{"alice", "bob", "alice"},
			expected: []string{"alice", "bob"},
		},
		{
			name:     "case-insensitive duplicates keep first casing",
			input:    []string{"Alice", "bob", "alice", "BOB"},
			expected: []string{"Alice", "bob"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, uniqueUserNames(tc.input))
		})
	}
}
