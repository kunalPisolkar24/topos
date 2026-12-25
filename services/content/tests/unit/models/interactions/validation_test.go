package models_test

import (
	"errors"
	"strings"
	"testing"

	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
)

func validInteraction() interactionmodels.PostInteraction {
	return interactionmodels.PostInteraction{
		UserID: "user-1",
		PostID: "post-1",
		Kind:   interactionmodels.KindLike,
	}
}

func TestKindValid(t *testing.T) {
	for kind, want := range map[interactionmodels.Kind]bool{
		interactionmodels.KindView: true,
		interactionmodels.KindLike: true,
		interactionmodels.KindSave: true,
		"":                         false,
		"VIEW":                     false,
		"love":                     false,
	} {
		if got := kind.Valid(); got != want {
			t.Errorf("Kind(%q).Valid() = %v, want %v", kind, got, want)
		}
	}
}

func TestPostInteractionValidate(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate  func(*interactionmodels.PostInteraction)
		wantErr string
	}{
		"a well-formed like serves": {},
		"a well-formed view serves": {mutate: func(i *interactionmodels.PostInteraction) {
			i.Kind = interactionmodels.KindView
		}},
		"an empty user fails": {mutate: func(i *interactionmodels.PostInteraction) {
			i.UserID = "  "
		}, wantErr: "user_id must not be empty"},
		"an empty post fails": {mutate: func(i *interactionmodels.PostInteraction) {
			i.PostID = ""
		}, wantErr: "post_id must not be empty"},
		"an unknown kind fails": {mutate: func(i *interactionmodels.PostInteraction) {
			i.Kind = "love"
		}, wantErr: "kind must be a known interaction kind"},
		"an empty kind fails": {mutate: func(i *interactionmodels.PostInteraction) {
			i.Kind = ""
		}, wantErr: "kind must be a known interaction kind"},
	} {
		t.Run(name, func(t *testing.T) {
			interaction := validInteraction()
			if tc.mutate != nil {
				tc.mutate(&interaction)
			}
			err := interaction.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Validate() = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestValidationErrorFieldReason(t *testing.T) {
	interaction := validInteraction()
	interaction.UserID = "  "

	var validationErr *interactionmodels.ValidationError
	if !errors.As(interaction.Validate(), &validationErr) {
		t.Fatal("Validate() error is not a *ValidationError")
	}
	field, reason := validationErr.FieldReason()
	if field != "user_id" || reason != "must not be empty" {
		t.Errorf("FieldReason() = (%q, %q), want the user_id refusal", field, reason)
	}
}
