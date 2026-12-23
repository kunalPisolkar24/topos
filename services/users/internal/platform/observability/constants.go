package observability

const (
	RPCStatusOK       RPCStatus = "ok"
	RPCStatusInternal RPCStatus = "internal"
)

const (
	CacheHit   CacheResult = "hit"
	CacheMiss  CacheResult = "miss"
	CacheOK    CacheResult = "ok"
	CacheError CacheResult = "error"
)

const (
	DatastoreOK          DatastoreResult = "ok"
	DatastoreNotFound    DatastoreResult = "not_found"
	DatastoreConflict    DatastoreResult = "conflict"
	DatastoreUnavailable DatastoreResult = "unavailable"
	DatastoreError       DatastoreResult = "error"
)

const (
	CacheOperationUserGet                = "user_get"
	CacheOperationUserPointer            = "user_pointer"
	CacheOperationUserNegative           = "user_negative"
	CacheOperationUserPut                = "user_put"
	CacheOperationUserInvalidate         = "user_invalidate"
	CacheOperationSessionGet             = "session_get"
	CacheOperationSessionEpoch           = "session_epoch"
	CacheOperationSessionNegative        = "session_negative"
	CacheOperationSessionPut             = "session_put"
	CacheOperationSessionInvalidate      = "session_invalidate"
	CacheOperationGeoGet                 = "geo_get"
	CacheOperationGeoPut                 = "geo_put"
	CacheOperationSubscriptionGet        = "subscription_get"
	CacheOperationSubscriptionPut        = "subscription_put"
	CacheOperationSubscriptionInvalidate = "subscription_invalidate"
)

const (
	DownstreamChats         = "chats"
	DownstreamInference     = "inference"
	DownstreamIPGeolocation = "ipgeolocation"
	DownstreamPaddle        = "paddle"
)

const (
	AuthRefusalAPIKey  = "api_key"
	AuthRefusalSession = "session"
)
