package chat

import (
	"time"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
)

func chatToProto(chat chatmodels.Chat) *Chat {
	return &Chat{
		Id:        chat.ID,
		Title:     chat.Title,
		CreatedAt: timestamppb.New(chat.CreatedAt),
		UpdatedAt: timestamppb.New(chat.UpdatedAt),
	}
}

func summaryToProto(summary chatmodels.ChatSummary) *ChatSummary {
	return &ChatSummary{
		Id:        summary.ID,
		Title:     summary.Title,
		UpdatedAt: timestamppb.New(summary.UpdatedAt),
	}
}

func messagesToProto(messages []chatmodels.Message) ([]*Message, error) {
	converted := make([]*Message, 0, len(messages))
	for _, message := range messages {
		protoMessage, err := messageToProto(message)
		if err != nil {
			return nil, err
		}
		converted = append(converted, protoMessage)
	}
	return converted, nil
}

func messageToProto(message chatmodels.Message) (*Message, error) {
	analysis, err := analysisToProto(message.Analysis)
	if err != nil {
		return nil, err
	}
	return &Message{
		Id:        message.ID,
		ChatId:    message.ChatID,
		Role:      roleToProto(message.Role),
		Content:   message.Content,
		Analysis:  analysis,
		CreatedAt: timestamppb.New(message.CreatedAt),
	}, nil
}

func analysisToProto(analysis *chatmodels.Analysis) (*Analysis, error) {
	if analysis == nil {
		return nil, nil
	}
	result, err := resultToProto(analysis.Result)
	if err != nil {
		return nil, err
	}
	return &Analysis{
		State:           stateToProto(analysis.State),
		Model:           modelToProto(analysis.Model),
		SourceMessageId: analysis.SourceMessageID,
		Error:           analysis.Error,
		Result:          result,
	}, nil
}

func resultToProto(result *chatmodels.AnalysisResult) (*AnalysisResult, error) {
	if result == nil {
		return nil, nil
	}
	proto := &AnalysisResult{
		Label:      labelToProto(result.Label),
		Confidence: result.Confidence,
		Scores:     &Scores{Ai: result.Scores.AI, Human: result.Scores.Human},
	}
	for _, highlight := range result.Highlights {
		proto.Highlights = append(proto.Highlights, &Highlight{
			CharStart:    highlight.CharStart,
			CharEnd:      highlight.CharEnd,
			AiConfidence: highlight.AIConfidence,
			Label:        labelToProto(highlight.Label),
		})
	}
	if result.Raw != nil {
		raw, err := structpb.NewStruct(result.Raw)
		if err != nil {
			return nil, err
		}
		proto.Raw = raw
	}
	return proto, nil
}

func analysisFromProto(req *SaveAnalysisMessageRequest) (*chatmodels.Analysis, error) {
	analysis := &chatmodels.Analysis{
		State:           stateFromProto(req.State),
		Model:           modelFromProto(req.Model),
		SourceMessageID: req.SourceMessageId,
		Error:           req.Error,
	}
	if req.Analysis != nil {
		analysis.Result = resultFromProto(req.Analysis)
	}
	return analysis, nil
}

func resultFromProto(result *AnalysisResult) *chatmodels.AnalysisResult {
	converted := &chatmodels.AnalysisResult{
		Label:      labelFromProto(result.Label),
		Confidence: result.Confidence,
	}
	if result.Scores != nil {
		converted.Scores = chatmodels.Scores{AI: result.Scores.Ai, Human: result.Scores.Human}
	}
	for _, highlight := range result.Highlights {
		converted.Highlights = append(converted.Highlights, chatmodels.Highlight{
			CharStart:    highlight.CharStart,
			CharEnd:      highlight.CharEnd,
			AIConfidence: highlight.AiConfidence,
			Label:        labelFromProto(highlight.Label),
		})
	}
	if result.Raw != nil {
		converted.Raw = result.Raw.AsMap()
	}
	return converted
}

func roleToProto(role chatmodels.Role) Role {
	switch role {
	case chatmodels.RoleUser:
		return Role_ROLE_USER
	case chatmodels.RoleAssistant:
		return Role_ROLE_ASSISTANT
	default:
		return Role_ROLE_UNSPECIFIED
	}
}

func stateToProto(state chatmodels.AnalysisState) AnalysisState {
	switch state {
	case chatmodels.StateRunning:
		return AnalysisState_ANALYSIS_STATE_RUNNING
	case chatmodels.StateCompleted:
		return AnalysisState_ANALYSIS_STATE_COMPLETED
	case chatmodels.StateFailed:
		return AnalysisState_ANALYSIS_STATE_FAILED
	case chatmodels.StateCancelled:
		return AnalysisState_ANALYSIS_STATE_CANCELLED
	default:
		return AnalysisState_ANALYSIS_STATE_UNSPECIFIED
	}
}

func modelToProto(model chatmodels.Model) Model {
	switch model {
	case chatmodels.ModelSpark:
		return Model_MODEL_SPARK
	case chatmodels.ModelFlare:
		return Model_MODEL_FLARE
	default:
		return Model_MODEL_UNSPECIFIED
	}
}

func labelToProto(label chatmodels.Label) Label {
	switch label {
	case chatmodels.LabelAI:
		return Label_LABEL_AI
	case chatmodels.LabelHuman:
		return Label_LABEL_HUMAN
	default:
		return Label_LABEL_UNSPECIFIED
	}
}

// An unspecified state stays empty and the domain validator rejects it.
func stateFromProto(state AnalysisState) chatmodels.AnalysisState {
	switch state {
	case AnalysisState_ANALYSIS_STATE_RUNNING:
		return chatmodels.StateRunning
	case AnalysisState_ANALYSIS_STATE_COMPLETED:
		return chatmodels.StateCompleted
	case AnalysisState_ANALYSIS_STATE_FAILED:
		return chatmodels.StateFailed
	case AnalysisState_ANALYSIS_STATE_CANCELLED:
		return chatmodels.StateCancelled
	default:
		return ""
	}
}

func modelFromProto(model Model) chatmodels.Model {
	switch model {
	case Model_MODEL_SPARK:
		return chatmodels.ModelSpark
	case Model_MODEL_FLARE:
		return chatmodels.ModelFlare
	default:
		return ""
	}
}

func labelFromProto(label Label) chatmodels.Label {
	switch label {
	case Label_LABEL_AI:
		return chatmodels.LabelAI
	case Label_LABEL_HUMAN:
		return chatmodels.LabelHuman
	default:
		return ""
	}
}

func timestampOf(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime()
}
