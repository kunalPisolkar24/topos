package interactions

// Mark folds one existing interaction document into the state.
// Unknown kinds leave the state untouched.
func (s *State) Mark(kind Kind) {
	switch kind {
	case KindView:
		s.Viewed = true
	case KindLike:
		s.Liked = true
	case KindSave:
		s.Saved = true
	}
}
