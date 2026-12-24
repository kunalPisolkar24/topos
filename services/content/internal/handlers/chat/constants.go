package chat

import chatv1 "github.com/kunalPisolkar24/detectAI/services/chats/proto/chats"

const (
	Role_ROLE_UNSPECIFIED                    = chatv1.Role_ROLE_UNSPECIFIED
	Role_ROLE_USER                           = chatv1.Role_ROLE_USER
	Role_ROLE_ASSISTANT                      = chatv1.Role_ROLE_ASSISTANT
	Model_MODEL_UNSPECIFIED                  = chatv1.Model_MODEL_UNSPECIFIED
	Model_MODEL_SPARK                        = chatv1.Model_MODEL_SPARK
	Model_MODEL_FLARE                        = chatv1.Model_MODEL_FLARE
	AnalysisState_ANALYSIS_STATE_UNSPECIFIED = chatv1.AnalysisState_ANALYSIS_STATE_UNSPECIFIED
	AnalysisState_ANALYSIS_STATE_RUNNING     = chatv1.AnalysisState_ANALYSIS_STATE_RUNNING
	AnalysisState_ANALYSIS_STATE_COMPLETED   = chatv1.AnalysisState_ANALYSIS_STATE_COMPLETED
	AnalysisState_ANALYSIS_STATE_FAILED      = chatv1.AnalysisState_ANALYSIS_STATE_FAILED
	AnalysisState_ANALYSIS_STATE_CANCELLED   = chatv1.AnalysisState_ANALYSIS_STATE_CANCELLED
	Label_LABEL_UNSPECIFIED                  = chatv1.Label_LABEL_UNSPECIFIED
	Label_LABEL_AI                           = chatv1.Label_LABEL_AI
	Label_LABEL_HUMAN                        = chatv1.Label_LABEL_HUMAN
)
