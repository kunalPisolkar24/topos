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
	DatastoreOK            DatastoreResult = "ok"
	DatastoreNotFound      DatastoreResult = "not_found"
	DatastoreConflict      DatastoreResult = "conflict"
	DatastoreInvalidCursor DatastoreResult = "invalid_cursor"
	DatastoreUnavailable   DatastoreResult = "unavailable"
	DatastoreError         DatastoreResult = "error"
)

const (
	CacheOperationChat            = "chat"
	CacheOperationNegative        = "negative"
	CacheOperationPutNegative     = "put_negative"
	CacheOperationClearNegative   = "clear_negative"
	CacheOperationChatList        = "chat_list"
	CacheOperationHead            = "head"
	CacheOperationPutChat         = "put_chat"
	CacheOperationPutChatList     = "put_chat_list"
	CacheOperationPutHead         = "put_head"
	CacheOperationInvalidateMeta  = "invalidate_meta"
	CacheOperationInvalidateChat  = "invalidate_chat"
	CacheOperationInvalidateOwner = "invalidate_owner"
)

const (
	DownstreamAI = "ai"
)

const (
	AuthRefusalAPIKey = "api_key"
)

const (
	DatastoreOperationCreateChat           = "create_chat"
	DatastoreOperationChat                 = "chat"
	DatastoreOperationChats                = "chats"
	DatastoreOperationRenameChat           = "rename_chat"
	DatastoreOperationDeleteChat           = "delete_chat"
	DatastoreOperationSaveUserMessage      = "save_user_message"
	DatastoreOperationSaveAssistantMessage = "save_assistant_message"
	DatastoreOperationChatHistory          = "chat_history"
)
