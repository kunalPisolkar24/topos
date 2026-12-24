package posts

// MarkSummaryStale clears the stored summary and flags the post for
// regeneration by the summary worker.
func (p *Post) MarkSummaryStale() {
	p.Summary = ""
	p.SummaryStatus = SummaryStatusPending
}

// NormalizePage clamps an offset page request into its valid ranges,
// defaulting the page or limit when out of range so callers never
// spell the bounds themselves.
func NormalizePage(page, limit int) (int, int) {
	if page < DefaultPage {
		page = DefaultPage
	}
	if page > MaxPage {
		page = MaxPage
	}
	if limit < 1 {
		limit = DefaultPostsLimit
	}
	if limit > MaxPostsLimit {
		limit = MaxPostsLimit
	}
	return page, limit
}
