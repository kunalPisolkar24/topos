package interactions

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
