package github

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/google/go-github/v93/github"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func TestAuditLogColumns(t *testing.T) {
	for _, tt := range []struct {
		name string
		json string
		want map[string]interface{}
	}{
		{
			name: "event with team, repository, and data",
			json: `{
				"action": "team.add_repository",
				"team": "example/developers",
				"repo": "example/widget",
				"data": {"permission": "read", "details": {"source": "fixture"}}
			}`,
			want: map[string]interface{}{
				"team": "example/developers",
				"repo": "example/widget",
				"data": map[string]interface{}{
					"permission": "read",
					"details":    map[string]interface{}{"source": "fixture"},
				},
			},
		},
		{
			name: "event without optional fields",
			json: `{"action": "org.create", "team": null, "repo": null}`,
			want: map[string]interface{}{
				"team": nil,
				"repo": nil,
				"data": map[string]interface{}(nil),
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var entry github.AuditEntry
			if err := json.Unmarshal([]byte(tt.json), &entry); err != nil {
				t.Fatal(err)
			}

			checked := 0
			for _, column := range tableGitHubAuditLog().Columns {
				want, ok := tt.want[column.Name]
				if !ok {
					continue
				}
				checked++
				if column.Transform == nil {
					t.Errorf("column %s is missing its transform", column.Name)
					continue
				}
				got, err := column.Transform.Execute(context.Background(), &transform.TransformData{
					ColumnName:  column.Name,
					HydrateItem: &entry,
				})
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Errorf("column %s = (%#v, %v), want %#v", column.Name, got, err, want)
				}
			}
			if checked != len(tt.want) {
				t.Errorf("checked %d columns, want %d", checked, len(tt.want))
			}
		})
	}
}
