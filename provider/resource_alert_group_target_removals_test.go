package provider

import (
	"reflect"
	"strings"
	"testing"
)

func TestAlertGroupTargetRemovals(t *testing.T) {
	const canonical = "a1b2c3d4-e5f6-4789-8abc-def012345678"
	target := func(targetType, targetId string, id interface{}) interface{} {
		item := map[string]interface{}{"target_type": targetType, "target_id": targetId}
		if id != nil {
			item["id"] = id
		}
		return item
	}
	destroy := func(id string) interface{} {
		return map[string]interface{}{"id": id, "_destroy": true}
	}

	cases := []struct {
		name       string
		previous   []interface{}
		configured []interface{}
		current    []interface{}
		want       []interface{}
		wantErr    string
	}{
		{
			name:       "removes a dropped target",
			previous:   []interface{}{target("Service", "s1", nil), target("Service", "s2", nil)},
			configured: []interface{}{target("Service", "s1", nil)},
			current:    []interface{}{target("Service", "s1", "r1"), target("Service", "s2", "r2")},
			want:       []interface{}{destroy("r2")},
		},
		{
			name:       "missing id",
			previous:   []interface{}{target("Service", "s2", nil)},
			configured: []interface{}{},
			current:    []interface{}{target("Service", "s2", nil)},
			wantErr:    "has no id to remove",
		},
		{
			name:       "empty id",
			previous:   []interface{}{target("Service", "s2", nil)},
			configured: []interface{}{},
			current:    []interface{}{target("Service", "s2", "")},
			wantErr:    "has no id to remove",
		},
		{
			name:       "skips entries that are not maps",
			previous:   []interface{}{target("Service", "s2", nil)},
			configured: []interface{}{"x", 1},
			current:    []interface{}{"x", nil, target("Service", "s2", "r2")},
			want:       []interface{}{destroy("r2")},
		},
		{
			name:       "removes every row with the same key",
			previous:   []interface{}{target("Service", "s2", nil)},
			configured: []interface{}{},
			current:    []interface{}{target("Service", "s2", "r1"), target("Service", "s2", "r2")},
			want:       []interface{}{destroy("r1"), destroy("r2")},
		},
		{
			name:       "same id with a different type is a different target",
			previous:   []interface{}{target("Service", "s1", nil), target("Group", "s1", nil)},
			configured: []interface{}{target("Service", "s1", nil)},
			current:    []interface{}{target("Service", "s1", "r1"), target("Group", "s1", "r2")},
			want:       []interface{}{destroy("r2")},
		},
		{
			name:       "upper case config matches canonical",
			previous:   []interface{}{target("Service", strings.ToUpper(canonical), nil)},
			configured: []interface{}{target("Service", strings.ToUpper(canonical), nil)},
			current:    []interface{}{target("Service", canonical, "r1")},
			want:       []interface{}{},
		},
		{
			name:       "braces in config match canonical",
			previous:   []interface{}{target("Service", "{"+canonical+"}", nil)},
			configured: []interface{}{target("Service", "{"+canonical+"}", nil)},
			current:    []interface{}{target("Service", canonical, "r1")},
			want:       []interface{}{},
		},
		{
			name:       "unhyphenated config matches canonical",
			previous:   []interface{}{target("Service", strings.ReplaceAll(canonical, "-", ""), nil)},
			configured: []interface{}{target("Service", strings.ReplaceAll(canonical, "-", ""), nil)},
			current:    []interface{}{target("Service", canonical, "r1")},
			want:       []interface{}{},
		},
		{
			name:       "non canonical old state is removed when config drops it",
			previous:   []interface{}{target("Service", "{"+strings.ToUpper(canonical)+"}", nil)},
			configured: []interface{}{},
			current:    []interface{}{target("Service", canonical, "r1")},
			want:       []interface{}{destroy("r1")},
		},
		{
			name:       "keeps a row that was not in old state",
			previous:   []interface{}{target("Service", "s1", nil), target("Service", "s2", nil)},
			configured: []interface{}{target("Service", "s1", nil)},
			current:    []interface{}{target("Service", "s1", "r1"), target("Service", "s2", "r2"), target("Service", "s3", "r3")},
			want:       []interface{}{destroy("r2")},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := alertGroupTargetRemovals(tc.previous, tc.configured, tc.current)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
