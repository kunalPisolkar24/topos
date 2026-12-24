package services_test

import (
	"context"
	"testing"

	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
	tagsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/tags"
	tagservice "github.com/kunalPisolkar24/topos/services/content/internal/services/tags"
)

type fakeTagRepository struct {
	tags func(ctx context.Context, in tagsrepo.SearchInput) (tagmodels.TagPage, error)
}

func (f *fakeTagRepository) CreateOrFind(_ context.Context, name string) (tagmodels.Tag, error) {
	return tagmodels.Tag{ID: "tag-" + name, Name: name}, nil
}

func (f *fakeTagRepository) Tags(ctx context.Context, in tagsrepo.SearchInput) (tagmodels.TagPage, error) {
	if f.tags == nil {
		return tagmodels.TagPage{}, nil
	}
	return f.tags(ctx, in)
}

func TestGetTagsTrimsQueryAndClampsLimit(t *testing.T) {
	var captured tagsrepo.SearchInput
	repo := &fakeTagRepository{
		tags: func(_ context.Context, in tagsrepo.SearchInput) (tagmodels.TagPage, error) {
			captured = in
			return tagmodels.TagPage{Tags: []tagmodels.Tag{{ID: "t1", Name: "golang"}}}, nil
		},
	}
	service := tagservice.NewTagService(tagservice.TagDependencies{Tags: repo})

	page, err := service.GetTags(context.Background(), tagservice.GetTagsInput{Query: "  go  ", Cursor: "abc", Limit: 9999})
	if err != nil {
		t.Fatalf("GetTags: %v", err)
	}
	if captured.Query != "go" || captured.Cursor != "abc" {
		t.Errorf("repo input = %+v, want trimmed query and the cursor", captured)
	}
	if captured.Limit != tagmodels.MaxTagsLimit {
		t.Errorf("repo limit = %d, want the clamped max %d", captured.Limit, tagmodels.MaxTagsLimit)
	}
	if len(page.Tags) != 1 {
		t.Errorf("page = %+v, want the repository page", page)
	}

	if _, err := service.GetTags(context.Background(), tagservice.GetTagsInput{}); err != nil {
		t.Fatalf("GetTags defaults: %v", err)
	}
	if captured.Limit != tagmodels.DefaultTagsLimit {
		t.Errorf("default repo limit = %d, want %d", captured.Limit, tagmodels.DefaultTagsLimit)
	}
}
