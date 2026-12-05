package github

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/google/go-github/v93/github"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func TestPackageVersionTagsColumn(t *testing.T) {
	var tagsTransform *transform.ColumnTransforms
	for _, column := range tableGitHubPackageVersion().Columns {
		if column.Name == "tags" {
			tagsTransform = column.Transform
			break
		}
	}
	if tagsTransform == nil {
		t.Fatal("tags column is missing its transform")
	}

	for _, tt := range []struct {
		name     string
		metadata string
		want     interface{}
	}{
		{name: "container tags", metadata: `{"container":{"tags":["1.0.0","latest"]}}`, want: []string{"1.0.0", "latest"}},
		{name: "untagged container", metadata: `{"container":{"tags":[]}}`, want: []string{}},
		{name: "non-container package", metadata: `{"package_type":"npm"}`},
		{name: "absent metadata"},
		{name: "null metadata", metadata: `null`},
		{name: "unexpected metadata shape", metadata: `[]`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			item := PackageVersionInfo{
				PackageVersion: &github.PackageVersion{Metadata: json.RawMessage(tt.metadata)},
			}
			got, err := tagsTransform.Execute(context.Background(), &transform.TransformData{
				ColumnName:  "tags",
				HydrateItem: item,
			})
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("tags = (%#v, %v), want %#v", got, err, tt.want)
			}
		})
	}
}
