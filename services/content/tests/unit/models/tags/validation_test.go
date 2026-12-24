package models_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
)

func TestValidateTagName(t *testing.T) {
	for name, tc := range map[string]struct {
		tag     string
		wantErr string
	}{
		"one character serves":         {tag: "go"},
		"a padded name serves":         {tag: "  go  "},
		"the exact bound serves":       {tag: strings.Repeat("a", tagmodels.MaxTagLen)},
		"over the bound fails":         {tag: strings.Repeat("a", tagmodels.MaxTagLen+1), wantErr: "name must be at most 64 bytes"},
		"over the byte bound fails":    {tag: strings.Repeat("é", 33), wantErr: "name must be at most 64 bytes"},
		"an empty name fails":          {tag: "", wantErr: "name must not be empty"},
		"a whitespace-only name fails": {tag: "   ", wantErr: "name must not be empty"},
	} {
		t.Run(name, func(t *testing.T) {
			err := tagmodels.ValidateTagName(tc.tag)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateTagName(%q) = %v, want nil", tc.tag, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("ValidateTagName(%q) = %v, want it to contain %q", tc.tag, err, tc.wantErr)
			}
		})
	}
}

func TestNormalizeTags(t *testing.T) {
	for name, tc := range map[string]struct {
		tags    []string
		want    []string
		wantErr string
	}{
		"nothing in, empty out":         {tags: nil, want: []string{}},
		"blanks drop out":               {tags: []string{"", "  "}, want: []string{}},
		"tags trim in first-seen order": {tags: []string{" golang ", "graphql", "golang"}, want: []string{"golang", "graphql"}},
		"a clean list rides unchanged":  {tags: []string{"go", "mongo"}, want: []string{"go", "mongo"}},
		"case variants stay distinct":   {tags: []string{"Go", "go"}, want: []string{"Go", "go"}},
		"overlong tag fails":            {tags: []string{"go", strings.Repeat("a", tagmodels.MaxTagLen+1)}, wantErr: "tags each tag must be at most 64 bytes"},
		"too many tags fails":           {tags: numberedTags(tagmodels.MaxTagCount + 1), wantErr: fmt.Sprintf("tags must list at most %d tags", tagmodels.MaxTagCount)},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := tagmodels.NormalizeTags(tc.tags)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("NormalizeTags(%q) err = %v, want it to contain %q", tc.tags, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeTags(%q) err = %v, want nil", tc.tags, err)
			}
			if got == nil {
				t.Fatal("NormalizeTags returned nil, want a non-nil empty slice")
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("NormalizeTags(%q) = %q, want %q", tc.tags, got, tc.want)
			}
		})
	}
}

func numberedTags(count int) []string {
	tags := make([]string, count)
	for i := range tags {
		tags[i] = fmt.Sprintf("tag-%d", i+1)
	}
	return tags
}
