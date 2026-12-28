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
	CacheOperationChat               = "chat"
	CacheOperationNegative           = "negative"
	CacheOperationPutNegative        = "put_negative"
	CacheOperationClearNegative      = "clear_negative"
	CacheOperationChatList           = "chat_list"
	CacheOperationHead               = "head"
	CacheOperationPutChat            = "put_chat"
	CacheOperationPutChatList        = "put_chat_list"
	CacheOperationPutHead            = "put_head"
	CacheOperationInvalidateMeta     = "invalidate_meta"
	CacheOperationInvalidateChat     = "invalidate_chat"
	CacheOperationInvalidateOwner    = "invalidate_owner"
	CacheOperationPost               = "post"
	CacheOperationPutPost            = "put_post"
	CacheOperationInvalidatePost     = "invalidate_post"
	CacheOperationPostList           = "post_list"
	CacheOperationPutPostList        = "put_post_list"
	CacheOperationInvalidatePostList = "invalidate_post_list"
)

const (
	DownstreamAI = "ai"
)

const (
	AuthRefusalAPIKey = "api_key"
)

const (
	DatastoreOperationCreateChat            = "create_chat"
	DatastoreOperationChat                  = "chat"
	DatastoreOperationChats                 = "chats"
	DatastoreOperationRenameChat            = "rename_chat"
	DatastoreOperationDeleteChat            = "delete_chat"
	DatastoreOperationSaveUserMessage       = "save_user_message"
	DatastoreOperationSaveAssistantMessage  = "save_assistant_message"
	DatastoreOperationChatHistory           = "chat_history"
	DatastoreOperationCreateTag             = "create_tag"
	DatastoreOperationTags                  = "tags"
	DatastoreOperationCreatePost            = "create_post"
	DatastoreOperationPost                  = "post"
	DatastoreOperationPostBySlug            = "post_by_slug"
	DatastoreOperationPosts                 = "posts"
	DatastoreOperationUpdatePost            = "update_post"
	DatastoreOperationDeletePost            = "delete_post"
	DatastoreOperationPostsByIDs            = "posts_by_ids"
	DatastoreOperationSetPostSummary        = "set_post_summary"
	DatastoreOperationMarkPostSummaryFailed = "mark_post_summary_failed"
	DatastoreOperationRecordInteraction     = "record_post_interaction"
	DatastoreOperationPostInteraction       = "post_interaction"
	DatastoreOperationDeletePostInteraction = "delete_post_interaction"
	DatastoreOperationPostInteractionStates = "post_interaction_states"
	DatastoreOperationCreateOutboxEvent     = "create_outbox_event"
	DatastoreOperationOutboxEvent           = "outbox_event"
	DatastoreOperationClaimOutboxEvents     = "claim_outbox_events"
	DatastoreOperationMarkOutboxPublished   = "mark_outbox_published"
	DatastoreOperationMarkOutboxFailed      = "mark_outbox_failed"
	DatastoreOperationResetOutboxEvent      = "reset_outbox_event"
	DatastoreOperationListDeadOutboxEvents  = "list_dead_outbox_events"
	DatastoreOperationNextOutboxSeq         = "next_outbox_seq"
)
