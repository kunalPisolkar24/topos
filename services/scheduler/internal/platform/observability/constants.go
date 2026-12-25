package observability

const (
	JobSuccess JobStatus = "success"
	JobError   JobStatus = "error"
)

const FailureAPICall FailureReason = "api_call"

const (
	DownstreamOK          DownstreamCode = "ok"
	DownstreamInternal    DownstreamCode = "internal"
	DownstreamUnavailable DownstreamCode = "unavailable"
	DownstreamError       DownstreamCode = "error"
)
