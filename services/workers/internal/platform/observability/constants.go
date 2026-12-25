package observability

const (
	JobSuccess JobStatus = "success"
	JobError   JobStatus = "error"
)

const FailureMessageFailed FailureReason = "message_failed"

const (
	DownstreamOK          DownstreamCode = "ok"
	DownstreamInternal    DownstreamCode = "internal"
	DownstreamUnavailable DownstreamCode = "unavailable"
	DownstreamError       DownstreamCode = "error"
)
