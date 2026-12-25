package posts

func (p *Post) MarkSummaryStale() {
	p.Summary = ""
	p.SummaryStatus = SummaryStatusPending
}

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
