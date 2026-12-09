package model

import (
	"reflect"
	"testing"
)

func TestNormalizeActionParams(t *testing.T) {
	tokens := []any{"Scene.s1.Token.t1"}
	other := []any{"Scene.s1.Token.t2"}

	cases := []struct {
		name    string
		action  string
		payload map[string]any
		want    map[string]any
	}{
		{
			name:    "only tokens",
			action:  "start-encounter",
			payload: map[string]any{"tokens": tokens, "userId": "u1"},
			want:    map[string]any{"tokenUuids": tokens, "userId": "u1"},
		},
		{
			name:    "only tokenUuids",
			action:  "start-encounter",
			payload: map[string]any{"tokenUuids": tokens},
			want:    map[string]any{"tokenUuids": tokens},
		},
		{
			name:    "both names, tokens wins",
			action:  "start-encounter",
			payload: map[string]any{"tokens": tokens, "tokenUuids": other},
			want:    map[string]any{"tokenUuids": tokens},
		},
		{
			name:    "neither name",
			action:  "start-encounter",
			payload: map[string]any{"startWithPlayers": true},
			want:    map[string]any{"startWithPlayers": true},
		},
		{
			name:    "other action keeps tokens",
			action:  "scene-screenshot",
			payload: map[string]any{"tokens": "t1,t2"},
			want:    map[string]any{"tokens": "t1,t2"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			NormalizeActionParams(tc.action, tc.payload)
			if !reflect.DeepEqual(tc.payload, tc.want) {
				t.Fatalf("payload = %v, want %v", tc.payload, tc.want)
			}
		})
	}
}

func TestNormalizeActionParamsNilPayload(t *testing.T) {
	NormalizeActionParams("start-encounter", nil)
}
