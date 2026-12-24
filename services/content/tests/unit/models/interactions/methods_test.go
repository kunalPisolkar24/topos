package models_test

import (
	"testing"

	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
)

func TestStateMark(t *testing.T) {
	for name, tc := range map[string]struct {
		kinds []interactionmodels.Kind
		want  interactionmodels.State
	}{
		"a fresh state is unmarked":         {kinds: nil, want: interactionmodels.State{}},
		"a view marks viewed only":          {kinds: []interactionmodels.Kind{interactionmodels.KindView}, want: interactionmodels.State{Viewed: true}},
		"a like marks liked only":           {kinds: []interactionmodels.Kind{interactionmodels.KindLike}, want: interactionmodels.State{Liked: true}},
		"a save marks saved only":           {kinds: []interactionmodels.Kind{interactionmodels.KindSave}, want: interactionmodels.State{Saved: true}},
		"every kind marks together":         {kinds: []interactionmodels.Kind{interactionmodels.KindView, interactionmodels.KindLike, interactionmodels.KindSave}, want: interactionmodels.State{Viewed: true, Liked: true, Saved: true}},
		"an unknown kind marks nothing":     {kinds: []interactionmodels.Kind{"love"}, want: interactionmodels.State{}},
		"an empty kind marks nothing":       {kinds: []interactionmodels.Kind{""}, want: interactionmodels.State{}},
		"a repeated kind stays marked once": {kinds: []interactionmodels.Kind{interactionmodels.KindLike, interactionmodels.KindLike}, want: interactionmodels.State{Liked: true}},
	} {
		t.Run(name, func(t *testing.T) {
			var state interactionmodels.State
			for _, kind := range tc.kinds {
				state.Mark(kind)
			}
			if state != tc.want {
				t.Errorf("state after %v = %+v, want %+v", tc.kinds, state, tc.want)
			}
		})
	}
}
