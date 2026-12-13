package responses

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/samber/lo"

	"github.com/looplj/axonhub/llm"
	"github.com/looplj/axonhub/llm/httpclient"
	"github.com/looplj/axonhub/llm/streams"
)

// TransformStream transforms the unified llm.Response stream to OpenAI Responses API SSE events.
func (t *InboundTransformer) TransformStream(
	ctx context.Context,
	stream streams.Stream[*llm.Response],
) (streams.Stream[*httpclient.StreamEvent], error) {
	stream = streams.MapErr(stream, func(resp *llm.Response) (*llm.Response, error) {
		return mapResponseFunctionNames(resp, false), nil
	})
	return &responsesInboundStream{
		source:                     stream,
		ctx:                        ctx,
		toolCalls:                  make(map[int]*llm.ToolCall),
		transformerMetadata:        make(map[string]any),
		pendingReasoning:           make(map[string][]string),
		pendingReasoningSignatures: make(map[string]string),
		completedReasoningItems:    make(map[string]bool),
		queuedReasoningItems:       make(map[string]bool),
	}, nil
}

// responsesInboundStream implements the stateful stream transformation.
//
//nolint:containedctx // Checked.
type responsesInboundStream struct {
	source streams.Stream[*llm.Response]
	ctx    context.Context

	// State tracking
	hasStarted              bool
	hasResponseCreated      bool
	hasMessageItemStarted   bool
	hasReasoningItemStarted bool
	hasReasoningSummaryPart bool
	hasContentPartStarted   bool
	currentContentPartType  string
	hasFinished             bool
	responseCompleted       bool
	terminalEventType       StreamEventType
	incompleteDetails       *ResponseIncompleteDetails
	pendingAnnotations      []llm.Annotation

	// Response metadata
	responseID         string
	model              string
	createdAt          int64
	previousResponseID *string
	serviceTier        string

	// Content tracking
	outputIndex    int
	contentIndex   int
	sequenceNumber int
	currentItemID  string

	// Content accumulation for items (used for emitting done events)
	currentContentPart            strings.Builder
	accumulatedReasoning          strings.Builder
	accumulatedReasoningSignature strings.Builder
	currentReasoningSourceID      string
	messageContentItems           []Item
	pendingReasoning              map[string][]string
	pendingReasoningSignatures    map[string]string
	pendingReasoningOrder         []string
	completedReasoningItems       map[string]bool
	queuedReasoningItems          map[string]bool

	// Tool call tracking
	toolCalls           map[int]*llm.ToolCall
	currentToolCallIdx  int
	toolCallItemStarted map[int]bool
	toolCallOutputIndex map[int]int // Maps tool call index to output index

	// Response accumulation using streamAggregator
	usage               *llm.Usage
	aggregator          *streamAggregator
	transformerMetadata map[string]any
	searchIndexes       map[string]int
	responseHeaders     http.Header
	responseHeadersSent bool

	// Event queue
	eventQueue []*httpclient.StreamEvent
	queueIndex int
	err        error

	// Error event tracking - when true, we've already emitted an error event
	// to the client so Err() should return nil to avoid double error emission
	errorEventEmitted bool
}

func (s *responsesInboundStream) enqueueEvent(ev *StreamEvent) error {
	ev.SequenceNumber = s.sequenceNumber
	s.sequenceNumber++

	eventData, err := json.Marshal(ev)
	if err != nil {
		return err
	}

	streamEvent := &httpclient.StreamEvent{
		Type:       string(ev.Type),
		Data:       eventData,
		StatusCode: ev.StatusCode,
	}
	s.attachResponseHeaders(streamEvent)

	s.eventQueue = append(s.eventQueue, streamEvent)

	// Use aggregator to accumulate state for response.completed
	if s.aggregator == nil {
		s.aggregator = newStreamAggregator()
	}

	s.aggregator.processEvent(ev)

	return nil
}

//nolint:maintidx,gocognit // It is complex and hard to split.
func (s *responsesInboundStream) Next() bool {
	// If we have events in the queue, return them first
	if s.queueIndex < len(s.eventQueue) {
		return true
	}

	// Clear the queue and reset index for new events
	s.eventQueue = nil
	s.queueIndex = 0

	// Try to get the next chunk from source
	if !s.source.Next() {
		// Keep the source error available for persistence without emitting a
		// second terminal event after the client already received the outcome.
		if s.responseCompleted {
			return false
		}
		if s.err == nil && !s.errorEventEmitted && s.source.Err() == nil && s.hasFinished && !s.responseCompleted {
			if err := s.enqueueTerminalResponse(); err != nil {
				s.err = fmt.Errorf("failed to enqueue terminal response event: %w", err)
				return false
			}
			return s.Next()
		}

		// Source stream ended - check if we need to emit an error event
		if s.err == nil && !s.errorEventEmitted && s.source.Err() != nil {
			sourceErr := s.source.Err()
			// Don't emit error event for client cancellation
			if errors.Is(sourceErr, context.Canceled) {
				slog.DebugContext(s.ctx, "stream canceled by client")
				return false
			}
			if errors.Is(sourceErr, context.DeadlineExceeded) {
				slog.DebugContext(s.ctx, "stream deadline exceeded")
				return false
			}
			// Emit an error event for upstream failures
			if err := s.emitStreamErrorEvent(sourceErr); err != nil {
				s.err = fmt.Errorf("failed to enqueue stream error event: %w", err)
				return false
			}

			return s.Next()
		}

		return false
	}

	chunk := s.source.Current()
	if chunk == nil {
		return s.Next() // Try next chunk
	}

	// Handle [DONE] marker
	if chunk.Object == "[DONE]" {
		return s.Next() // Try next chunk
	}

	if headers, ok := responseTransportHeaders(chunk.TransformerMetadata); ok {
		s.responseHeaders = headers
	}
	if raw, ok := rawResponseMetadataEvent(chunk.TransformerMetadata); ok {
		event := &httpclient.StreamEvent{
			Type: string(StreamEventTypeResponseMetadata),
			Data: raw,
		}
		s.attachResponseHeaders(event)
		s.eventQueue = append(s.eventQueue, event)
		return s.Next()
	}

	// Keep the latest non-empty snapshot so terminal metadata can correct values
	// emitted by earlier chunks.
	if chunk.ID != "" {
		s.responseID = chunk.ID
	}

	if chunk.Model != "" {
		s.model = chunk.Model
	}

	if chunk.Created != 0 {
		s.createdAt = chunk.Created
	}
	if chunk.PreviousResponseID != nil {
		s.previousResponseID = chunk.PreviousResponseID
	}

	// Track usage
	if chunk.Usage != nil {
		s.usage = chunk.Usage
	}

	if chunk.ServiceTier != "" {
		s.serviceTier = chunk.ServiceTier
		if s.aggregator != nil {
			s.aggregator.serviceTier = chunk.ServiceTier
		}
	}

	if len(chunk.TransformerMetadata) > 0 {
		s.mergeTransformerMetadata(chunk.TransformerMetadata)
	}

	// Generate response.created event if this is the first chunk
	if !s.hasResponseCreated {
		s.hasResponseCreated = true

		response := &Response{
			Object:             "response",
			ID:                 s.responseID,
			Model:              s.model,
			CreatedAt:          s.createdAt,
			Status:             lo.ToPtr("in_progress"),
			Output:             []Item{},
			PreviousResponseID: s.previousResponseID,
		}
		if s.serviceTier != "" {
			response.ServiceTier = lo.ToPtr(s.serviceTier)
		}

		if s.usage != nil {
			response.Usage = ConvertLLMUsageToResponsesUsage(s.usage)
		}
		err := s.enqueueEvent(&StreamEvent{
			Type:     StreamEventTypeResponseCreated,
			Response: response,
		})
		if err != nil {
			s.err = fmt.Errorf("failed to enqueue response.created event: %w", err)
			return false
		}

		// Also emit response.in_progress
		err = s.enqueueEvent(&StreamEvent{
			Type:     StreamEventTypeResponseInProgress,
			Response: response,
		})
		if err != nil {
			s.err = fmt.Errorf("failed to enqueue response.in_progress event: %w", err)
			return false
		}
	}
	if chunk.Error != nil {
		if err := s.emitStreamErrorEvent(chunk.Error); err != nil {
			s.err = fmt.Errorf("failed to emit upstream error event: %w", err)
			return false
		}
		return s.Next()
	}

	// Process choices
	if _, ok := chunk.TransformerMetadata[responsesWebSearchCallsTransformerMetadataKey]; ok {
		if err := s.emitWebSearchItems(false); err != nil {
			s.err = err
			return false
		}
	}
	if len(chunk.Choices) > 0 {
		choice := chunk.Choices[0]

		// Handle reasoning content (thinking) delta
		if choice.Delta != nil && choice.Delta.ReasoningContent != nil && *choice.Delta.ReasoningContent != "" {
			if err := s.handleReasoningContent(choice.Delta.ReasoningContent, chunk.TransformerMetadata); err != nil {
				s.err = err
				return false
			}
		}

		// Handle encrypted reasoning content delta (stored in ReasoningSignature)
		if choice.Delta != nil && choice.Delta.ReasoningSignature != nil && *choice.Delta.ReasoningSignature != "" {
			if err := s.handleReasoningSignature(choice.Delta, chunk.TransformerMetadata); err != nil {
				s.err = err
				return false
			}
		}

		if choice.Message != nil && len(choice.Message.Annotations) > 0 {
			s.pendingAnnotations = append(s.pendingAnnotations, choice.Message.Annotations...)
		}
		if choice.Delta != nil && len(choice.Delta.Annotations) > 0 {
			s.pendingAnnotations = append(s.pendingAnnotations, choice.Delta.Annotations...)
		}

		// Handle text content delta
		if choice.Delta != nil && choice.Delta.Content.Content != nil && *choice.Delta.Content.Content != "" {
			if err := s.handleTextContent(choice.Delta.Content.Content); err != nil {
				s.err = err
				return false
			}
		}
		if choice.Message != nil && choice.Message.Refusal != "" {
			if err := s.handleRefusalContent(choice.Message.Refusal); err != nil {
				s.err = err
				return false
			}
		}
		if choice.Delta != nil && choice.Delta.Refusal != "" {
			if err := s.handleRefusalContent(choice.Delta.Refusal); err != nil {
				s.err = err
				return false
			}
		}
		if choice.Delta != nil && len(choice.Delta.Content.MultipleContent) > 0 {
			if err := s.handleCompactionContent(choice.Delta.Content.MultipleContent); err != nil {
				s.err = err
				return false
			}
		}

		// Handle server-backed content items such as tool_search_call/tool_search_output.
		if choice.Delta != nil && len(choice.Delta.Content.MultipleContent) > 0 {
			if err := s.handleServerContentParts(choice.Delta.Content.MultipleContent); err != nil {
				s.err = err
				return false
			}
		}

		// Handle tool calls
		if choice.Delta != nil && len(choice.Delta.ToolCalls) > 0 {
			if err := s.handleToolCalls(choice.Delta.ToolCalls); err != nil {
				s.err = err
				return false
			}
		}

		// Handle finish reason
		if choice.FinishReason != nil && !s.hasFinished {
			s.hasFinished = true
			s.terminalEventType = StreamEventTypeResponseCompleted
			switch *choice.FinishReason {
			case "length":
				s.terminalEventType = StreamEventTypeResponseIncomplete
				s.incompleteDetails = &ResponseIncompleteDetails{Reason: "max_output_tokens"}
			case "content_filter":
				s.terminalEventType = StreamEventTypeResponseIncomplete
				s.incompleteDetails = &ResponseIncompleteDetails{Reason: "content_filter"}
			case "cancelled", "canceled":
				s.terminalEventType = StreamEventTypeResponseCancelled
			case "error":
				s.terminalEventType = StreamEventTypeResponseFailed
			}

			if err := s.flushPendingReasoning(); err != nil {
				s.err = err
				return false
			}

			// Close any open content parts
			if err := s.closeCurrentContentPart(); err != nil {
				s.err = err
				return false
			}

			// Close any open output items
			if err := s.closeCurrentOutputItem(); err != nil {
				s.err = err
				return false
			}
		}
	}

	// Usage follows the finish_reason; emit the final outcome once both arrive.
	// The terminal event must carry the real counts, so it is emitted as soon as a
	// post-finish chunk supplies them. The discriminator is the content of `usage`,
	// not the shape of `choices`: providers that pad every chunk with a zeroed usage
	// object (ModelScope, see #2615) keep waiting, while providers that put the real
	// counts on the finish_reason chunk itself finalize right here instead of at
	// stream end.
	if chunk.Usage.HasRealCounts() && s.hasFinished && !s.responseCompleted {
		if err := s.enqueueTerminalResponse(); err != nil {
			s.err = fmt.Errorf("failed to enqueue terminal response event: %w", err)
			return false
		}
	}

	// Continue to the next event
	return s.Next()
}

func (s *responsesInboundStream) enqueueTerminalResponse() error {
	eventType := s.terminalEventType
	status := "completed"
	if eventType == "" {
		eventType = StreamEventTypeResponseCompleted
	}

	switch eventType {
	case StreamEventTypeResponseFailed:
		status = "failed"
	case StreamEventTypeResponseIncomplete:
		status = "incomplete"
	case StreamEventTypeResponseCancelled:
		status = "canceled"
	}

	s.aggregator.status = status
	if err := s.emitWebSearchItems(true); err != nil {
		return err
	}
	s.responseCompleted = true
	response := s.aggregator.buildResponse()
	response.ID = s.responseID
	response.Model = s.model
	response.CreatedAt = s.createdAt
	response.PreviousResponseID = s.previousResponseID
	if s.serviceTier != "" {
		response.ServiceTier = lo.ToPtr(s.serviceTier)
	}
	response.IncompleteDetails = s.incompleteDetails
	if eventType == StreamEventTypeResponseFailed && response.Error == nil {
		response.Error = &Error{Type: "server_error", Code: "response_failed", Message: "upstream response failed"}
	}
	if s.usage != nil {
		response.Usage = ConvertLLMUsageToResponsesUsage(s.usage)
	}

	if raw, ok := s.transformerMetadata[responsesTerminalDetailsTransformerMetadataKey]; ok {
		// Metadata may have crossed a JSON serialization boundary.
		data, err := json.Marshal(raw)
		if err != nil {
			return fmt.Errorf("failed to encode terminal details: %w", err)
		}
		var details responsesTerminalDetails
		if err := json.Unmarshal(data, &details); err != nil {
			return fmt.Errorf("failed to decode terminal details: %w", err)
		}
		if details.Error != nil {
			response.Error = details.Error
		}
		if details.IncompleteDetails != nil {
			response.IncompleteDetails = details.IncompleteDetails
		}
	}

	return s.enqueueEvent(&StreamEvent{Type: eventType, Response: response})
}

// Assign an output slot when a search first becomes visible, even if the
// provider only reports it in the terminal snapshot. Published indexes cannot move.
func (s *responsesInboundStream) emitWebSearchItems(final bool) error {
	for _, call := range getResponseWebSearchCallsFromMetadata(s.transformerMetadata) {
		index, seen := s.searchIndexes[call.ID]
		if !seen {
			if err := s.closeContentBeforeTool(); err != nil {
				return err
			}
			index = s.outputIndex
			s.outputIndex++
			if s.searchIndexes == nil {
				s.searchIndexes = make(map[string]int)
			}
			s.searchIndexes[call.ID] = index
			added := call
			added.Status = lo.ToPtr("in_progress")
			if err := s.enqueueEvent(&StreamEvent{Type: StreamEventTypeOutputItemAdded, OutputIndex: index, Item: &added}); err != nil {
				return err
			}
		}
		item := s.aggregator.outputItemsByID[call.ID]
		// A terminal snapshot can enrich an already completed search with sources.
		item.Action = call.Action
		if item.Status != "in_progress" {
			continue
		}
		status := lo.FromPtr(call.Status)
		switch status {
		case "completed", "failed", "incomplete":
		default:
			if !final {
				continue
			}
			status = s.aggregator.status
			if status == "cancelled" || status == "canceled" {
				status = "incomplete"
			}
			call.Status = &status
		}
		if err := s.enqueueEvent(&StreamEvent{Type: StreamEventTypeOutputItemDone, OutputIndex: index, Item: &call}); err != nil {
			return err
		}
	}
	return nil
}

func (s *responsesInboundStream) mergeTransformerMetadata(metadata map[string]any) {
	if len(metadata) == 0 {
		return
	}

	if details, ok := metadata[responsesTerminalDetailsTransformerMetadataKey]; ok {
		s.transformerMetadata[responsesTerminalDetailsTransformerMetadataKey] = details
	}

	if calls := getResponseWebSearchCallsFromMetadata(metadata); len(calls) > 0 {
		for _, call := range calls {
			appendResponseWebSearchCallMetadata(s.transformerMetadata, call)
		}
	}
}

func rawResponseMetadataEvent(metadata map[string]any) ([]byte, bool) {
	if len(metadata) == 0 {
		return nil, false
	}

	value := metadata[responseMetadataTransformerMetadataKey]
	switch raw := value.(type) {
	case json.RawMessage:
		return append([]byte(nil), raw...), len(raw) > 0
	case []byte:
		return append([]byte(nil), raw...), len(raw) > 0
	default:
		return nil, false
	}
}

func responseTransportHeaders(metadata map[string]any) (http.Header, bool) {
	if len(metadata) == 0 {
		return nil, false
	}

	headers, ok := metadata[responseHeadersTransformerMetadataKey].(http.Header)
	if !ok || len(headers) == 0 {
		return nil, false
	}

	return headers.Clone(), true
}

func (s *responsesInboundStream) attachResponseHeaders(event *httpclient.StreamEvent) {
	if event == nil || s.responseHeadersSent || len(s.responseHeaders) == 0 {
		return
	}

	event.Headers = s.responseHeaders.Clone()
	s.responseHeadersSent = true
}

func getResponsesReasoningItemMetadata(metadata map[string]any) (responsesReasoningItemMetadata, bool) {
	if len(metadata) == 0 {
		return responsesReasoningItemMetadata{}, false
	}

	raw, ok := metadata[responsesReasoningItemTransformerMetadataKey]
	if !ok || raw == nil {
		return responsesReasoningItemMetadata{}, false
	}

	if item, ok := raw.(responsesReasoningItemMetadata); ok {
		return item, item.ID != ""
	}

	data, err := json.Marshal(raw)
	if err != nil {
		return responsesReasoningItemMetadata{}, false
	}

	var item responsesReasoningItemMetadata
	if err := json.Unmarshal(data, &item); err != nil {
		return responsesReasoningItemMetadata{}, false
	}

	return item, item.ID != ""
}

func (s *responsesInboundStream) handleReasoningContent(content *string, metadata map[string]any) error {
	sourceID := ""
	if item, ok := getResponsesReasoningItemMetadata(metadata); ok {
		sourceID = item.ID
	}
	if sourceID != "" {
		s.queueReasoningItem(sourceID)
		s.pendingReasoning[sourceID] = append(s.pendingReasoning[sourceID], *content)
		return nil
	}

	return s.emitReasoningContent(content, sourceID)
}

func (s *responsesInboundStream) emitReasoningContent(content *string, sourceID string) error {

	if err := s.ensureReasoningItemStarted(sourceID); err != nil {
		return err
	}

	// Start reasoning summary part only when we actually have summary text.
	if !s.hasReasoningSummaryPart {
		s.hasReasoningSummaryPart = true

		err := s.enqueueEvent(&StreamEvent{
			Type:         StreamEventTypeReasoningSummaryPartAdded,
			ItemID:       &s.currentItemID,
			OutputIndex:  s.outputIndex,
			SummaryIndex: lo.ToPtr(0),
			Part:         &StreamEventContentPart{Type: "summary_text"},
		})
		if err != nil {
			return fmt.Errorf("failed to enqueue reasoning_summary_part.added event: %w", err)
		}
	}

	// Accumulate reasoning content
	s.accumulatedReasoning.WriteString(*content)

	// Emit reasoning_summary_text.delta
	err := s.enqueueEvent(&StreamEvent{
		Type:         StreamEventTypeReasoningSummaryTextDelta,
		ItemID:       &s.currentItemID,
		OutputIndex:  s.outputIndex,
		SummaryIndex: lo.ToPtr(0),
		Delta:        *content,
	})
	if err != nil {
		return fmt.Errorf("failed to enqueue reasoning_summary_text.delta event: %w", err)
	}

	return nil
}

func (s *responsesInboundStream) handleServerContentParts(parts []llm.MessageContentPart) error {
	var items []Item
	for _, part := range parts {
		if part.Type != "tool_search_call" && part.Type != "tool_search_output" {
			continue
		}
		if len(part.ServerBlock) == 0 {
			continue
		}

		var item Item
		if err := json.Unmarshal(part.ServerBlock, &item); err != nil {
			continue
		}
		items = append(items, item)
	}

	if len(items) == 0 {
		return nil
	}
	if err := s.flushPendingReasoning(); err != nil {
		return err
	}

	if err := s.closeCurrentContentPart(); err != nil {
		return err
	}

	if err := s.closeCurrentOutputItem(); err != nil {
		return err
	}

	for _, item := range items {
		addedItem := item
		addedItem.Status = lo.ToPtr("in_progress")

		if err := s.enqueueEvent(&StreamEvent{
			Type:        StreamEventTypeOutputItemAdded,
			OutputIndex: s.outputIndex,
			Item:        &addedItem,
		}); err != nil {
			return fmt.Errorf("failed to enqueue output_item.added event: %w", err)
		}

		doneItem := item
		doneItem.Status = lo.ToPtr("completed")

		if err := s.enqueueEvent(&StreamEvent{
			Type:        StreamEventTypeOutputItemDone,
			OutputIndex: s.outputIndex,
			Item:        &doneItem,
		}); err != nil {
			return fmt.Errorf("failed to enqueue output_item.done event: %w", err)
		}

		s.outputIndex++
	}

	return nil
}

func (s *responsesInboundStream) handleReasoningSignature(delta *llm.Message, metadata map[string]any) error {
	sourceID := delta.ID
	itemMetadata, itemScoped := getResponsesReasoningItemMetadata(metadata)
	if itemScoped {
		sourceID = itemMetadata.ID
		s.queueReasoningItem(sourceID)
		s.pendingReasoningSignatures[sourceID] = *delta.ReasoningSignature
		if itemMetadata.Done {
			s.completedReasoningItems[sourceID] = true
			return s.flushCompletedReasoningItems()
		}
		return nil
	}
	if sourceID != "" {
		if contents, ok := s.pendingReasoning[sourceID]; ok {
			for _, content := range contents {
				if err := s.emitReasoningContent(lo.ToPtr(content), sourceID); err != nil {
					return err
				}
			}
			delete(s.pendingReasoning, sourceID)
			s.removePendingReasoningID(sourceID)
		}
	}

	if err := s.ensureReasoningItemStarted(sourceID); err != nil {
		return err
	}

	s.accumulatedReasoningSignature.WriteString(*delta.ReasoningSignature)

	// OpenAI Responses encrypted_content is emitted as an opaque item-level blob,
	// not as a text-style delta. Close the item immediately so consecutive
	// reasoning blobs from separate upstream items are not concatenated.
	if sourceID == "" && delta.ReasoningContent == nil {
		return s.closeReasoningItem()
	}

	return nil
}

func (s *responsesInboundStream) queueReasoningItem(sourceID string) {
	if s.queuedReasoningItems[sourceID] {
		return
	}
	s.queuedReasoningItems[sourceID] = true
	s.pendingReasoningOrder = append(s.pendingReasoningOrder, sourceID)
}

func (s *responsesInboundStream) removePendingReasoningID(sourceID string) {
	for i, id := range s.pendingReasoningOrder {
		if id == sourceID {
			s.pendingReasoningOrder = append(s.pendingReasoningOrder[:i], s.pendingReasoningOrder[i+1:]...)
			return
		}
	}
}

func (s *responsesInboundStream) flushPendingReasoning() error {
	for len(s.pendingReasoningOrder) > 0 {
		sourceID := s.pendingReasoningOrder[0]
		if err := s.emitPendingReasoningItem(sourceID); err != nil {
			return err
		}
		s.pendingReasoningOrder = s.pendingReasoningOrder[1:]
	}
	return nil
}

func (s *responsesInboundStream) flushCompletedReasoningItems() error {
	for len(s.pendingReasoningOrder) > 0 {
		sourceID := s.pendingReasoningOrder[0]
		if !s.completedReasoningItems[sourceID] {
			return nil
		}
		if err := s.emitPendingReasoningItem(sourceID); err != nil {
			return err
		}
		s.pendingReasoningOrder = s.pendingReasoningOrder[1:]
	}
	return nil
}

func (s *responsesInboundStream) emitPendingReasoningItem(sourceID string) error {
	for _, content := range s.pendingReasoning[sourceID] {
		if err := s.emitReasoningContent(lo.ToPtr(content), sourceID); err != nil {
			return err
		}
	}
	if signature, ok := s.pendingReasoningSignatures[sourceID]; ok {
		if err := s.ensureReasoningItemStarted(sourceID); err != nil {
			return err
		}
		s.accumulatedReasoningSignature.Reset()
		s.accumulatedReasoningSignature.WriteString(signature)
	}
	if err := s.closeReasoningItem(); err != nil {
		return err
	}
	delete(s.pendingReasoning, sourceID)
	delete(s.pendingReasoningSignatures, sourceID)
	delete(s.completedReasoningItems, sourceID)
	delete(s.queuedReasoningItems, sourceID)
	return nil
}

func (s *responsesInboundStream) ensureReasoningItemStarted(sourceID string) error {
	// Start reasoning output item if not started.
	if s.hasReasoningItemStarted {
		if sourceID == "" || s.currentReasoningSourceID == "" || s.currentReasoningSourceID == sourceID {
			return nil
		}

		if err := s.closeReasoningItem(); err != nil {
			return err
		}
	}

	// Close any previous output item.
	if err := s.closeCurrentOutputItem(); err != nil {
		return err
	}

	s.hasReasoningItemStarted = true
	s.hasReasoningSummaryPart = false
	s.currentReasoningSourceID = sourceID

	s.currentItemID = sourceID
	if s.currentItemID == "" {
		s.currentItemID = generateItemID()
	}
	item := &Item{
		ID:      s.currentItemID,
		Type:    "reasoning",
		Status:  lo.ToPtr("in_progress"),
		Summary: []ReasoningSummary{},
	}

	err := s.enqueueEvent(&StreamEvent{
		Type:        StreamEventTypeOutputItemAdded,
		OutputIndex: s.outputIndex,
		Item:        item,
	})
	if err != nil {
		return fmt.Errorf("failed to enqueue output_item.added event: %w", err)
	}

	return nil
}

func (s *responsesInboundStream) ensureMessageItem() error {
	if err := s.flushPendingReasoning(); err != nil {
		return err
	}

	// Close reasoning item if it was started
	if s.hasReasoningItemStarted {
		if err := s.closeReasoningItem(); err != nil {
			return err
		}
	}

	// Start message output item if not started
	if !s.hasMessageItemStarted {
		s.hasMessageItemStarted = true

		s.currentItemID = generateItemID()

		err := s.enqueueEvent(&StreamEvent{
			Type:        StreamEventTypeOutputItemAdded,
			OutputIndex: s.outputIndex,
			Item: &Item{
				ID:      s.currentItemID,
				Type:    "message",
				Status:  lo.ToPtr("in_progress"),
				Role:    "assistant",
				Content: &Input{Items: []Item{}},
			},
		})
		if err != nil {
			return fmt.Errorf("failed to enqueue output_item.added event: %w", err)
		}
	}

	return nil
}

func (s *responsesInboundStream) handleTextContent(content *string) error {
	if err := s.ensureMessageItem(); err != nil {
		return err
	}
	if s.hasContentPartStarted && s.currentContentPartType != "output_text" {
		if err := s.closeCurrentContentPart(); err != nil {
			return err
		}
	}

	// Start content part if not started
	if !s.hasContentPartStarted {
		s.hasContentPartStarted = true
		s.currentContentPartType = "output_text"

		textPartItems, _ := attachAnnotationsToFirstTextItem([]Item{{
			Type:        "output_text",
			Annotations: []Annotation{},
		}}, s.pendingAnnotations)

		err := s.enqueueEvent(&StreamEvent{
			Type:         StreamEventTypeContentPartAdded,
			ItemID:       &s.currentItemID,
			OutputIndex:  s.outputIndex,
			ContentIndex: &s.contentIndex,
			Part: &StreamEventContentPart{
				Type:        "output_text",
				Text:        "",
				Annotations: textPartItems[0].Annotations,
			},
		})
		if err != nil {
			return fmt.Errorf("failed to enqueue content_part.added event: %w", err)
		}
		// Keep pendingAnnotations until output_item.done so the final message item preserves them.
	}

	// Accumulate the active content part.
	s.currentContentPart.WriteString(*content)

	// Emit output_text.delta
	err := s.enqueueEvent(&StreamEvent{
		Type:         StreamEventTypeOutputTextDelta,
		ItemID:       &s.currentItemID,
		OutputIndex:  s.outputIndex,
		ContentIndex: &s.contentIndex,
		Delta:        *content,
	})
	if err != nil {
		return fmt.Errorf("failed to enqueue output_text.delta event: %w", err)
	}

	return nil
}

func (s *responsesInboundStream) handleRefusalContent(refusal string) error {
	if err := s.ensureMessageItem(); err != nil {
		return err
	}
	if s.hasContentPartStarted && s.currentContentPartType != "refusal" {
		if err := s.closeCurrentContentPart(); err != nil {
			return err
		}
	}
	if !s.hasContentPartStarted {
		s.hasContentPartStarted = true
		s.currentContentPartType = "refusal"
		if err := s.enqueueEvent(&StreamEvent{
			Type:         StreamEventTypeContentPartAdded,
			ItemID:       &s.currentItemID,
			OutputIndex:  s.outputIndex,
			ContentIndex: &s.contentIndex,
			Part:         &StreamEventContentPart{Type: "refusal", Refusal: lo.ToPtr("")},
		}); err != nil {
			return fmt.Errorf("failed to enqueue refusal content_part.added event: %w", err)
		}
	}

	s.currentContentPart.WriteString(refusal)
	if err := s.enqueueEvent(&StreamEvent{
		Type:         StreamEventTypeRefusalDelta,
		ItemID:       &s.currentItemID,
		OutputIndex:  s.outputIndex,
		ContentIndex: &s.contentIndex,
		Delta:        refusal,
	}); err != nil {
		return fmt.Errorf("failed to enqueue refusal.delta event: %w", err)
	}

	return nil
}

func (s *responsesInboundStream) handleCompactionContent(parts []llm.MessageContentPart) error {
	for _, part := range parts {
		if (part.Type != "compaction" && part.Type != "compaction_summary") || part.Compact == nil {
			continue
		}
		if err := s.flushPendingReasoning(); err != nil {
			return err
		}

		if err := s.closeCurrentOutputItem(); err != nil {
			return err
		}

		item := compactionItemFromPart(part, part.Type)
		if item.ID == "" {
			item.ID = generateItemID()
		}

		for _, eventType := range []StreamEventType{StreamEventTypeOutputItemAdded, StreamEventTypeOutputItemDone} {
			if err := s.enqueueEvent(&StreamEvent{
				Type:        eventType,
				OutputIndex: s.outputIndex,
				Item:        &item,
			}); err != nil {
				return fmt.Errorf("failed to enqueue compaction %s event: %w", eventType, err)
			}
		}

		s.outputIndex++
	}

	return nil
}

func (s *responsesInboundStream) closeContentBeforeTool() error {
	if err := s.flushPendingReasoning(); err != nil {
		return err
	}

	// Close message item if it was started
	if s.hasMessageItemStarted {
		if err := s.closeMessageItem(); err != nil {
			return err
		}
	}

	// Close reasoning item if it was started
	if s.hasReasoningItemStarted {
		if err := s.closeReasoningItem(); err != nil {
			return err
		}
	}

	return nil
}

func (s *responsesInboundStream) handleToolCalls(toolCalls []llm.ToolCall) error {
	if err := s.closeContentBeforeTool(); err != nil {
		return err
	}
	if s.toolCallItemStarted == nil {
		s.toolCallItemStarted = make(map[int]bool)
	}

	if s.toolCallOutputIndex == nil {
		s.toolCallOutputIndex = make(map[int]int)
	}

	for _, tc := range toolCalls {
		toolCallIndex := tc.Index

		// Initialize tool call tracking if needed
		if _, ok := s.toolCalls[toolCallIndex]; !ok {
			if err := s.initToolCall(tc); err != nil {
				return err
			}
		}

		// Process delta based on tool type
		switch {
		case tc.ResponseCustomToolCall != nil:
			if err := s.handleCustomToolCallDelta(tc); err != nil {
				return err
			}
		default:
			if err := s.handleFunctionCallDelta(tc); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *responsesInboundStream) initToolCall(tc llm.ToolCall) error {
	toolCallIndex := tc.Index

	if err := s.closeCurrentContentPart(); err != nil {
		return err
	}

	if err := s.closeCurrentOutputItem(); err != nil {
		return err
	}

	s.toolCalls[toolCallIndex] = &llm.ToolCall{
		Index:                  toolCallIndex,
		ID:                     tc.ID,
		Type:                   tc.Type,
		ResponseCustomToolCall: tc.ResponseCustomToolCall,
		Function: llm.FunctionCall{
			Name:      tc.Function.Name,
			Namespace: tc.Function.Namespace,
			Arguments: "",
		},
	}

	// A Responses function_call must include its name in output_item.added for
	// clients to route it. Some upstreams provide that identity only in a later
	// arguments delta or done event, so retain the call until it is known.
	if tc.ResponseCustomToolCall == nil && tc.Function.Name == "" {
		return nil
	}

	return s.startToolCallItem(toolCallIndex)
}

func (s *responsesInboundStream) startToolCallItem(toolCallIndex int) error {
	if s.toolCallItemStarted[toolCallIndex] {
		return nil
	}

	tc := s.toolCalls[toolCallIndex]

	itemID := tc.ID
	if itemID == "" {
		itemID = generateItemID()
	}

	switch {
	case tc.ResponseCustomToolCall != nil:
		item := &Item{
			ID:     itemID,
			Type:   "custom_tool_call",
			Status: lo.ToPtr("in_progress"),
			CallID: tc.ResponseCustomToolCall.CallID,
			Name:   tc.ResponseCustomToolCall.Name,
			Input:  lo.ToPtr(""),
		}

		err := s.enqueueEvent(&StreamEvent{
			Type:        StreamEventTypeOutputItemAdded,
			OutputIndex: s.outputIndex,
			Item:        item,
		})
		if err != nil {
			return fmt.Errorf("failed to enqueue output_item.added event: %w", err)
		}

	default:
		item := &Item{
			ID:        itemID,
			Type:      "function_call",
			Status:    lo.ToPtr("in_progress"),
			CallID:    tc.ID,
			Name:      tc.Function.Name,
			Namespace: tc.Function.Namespace,
		}

		err := s.enqueueEvent(&StreamEvent{
			Type:        StreamEventTypeOutputItemAdded,
			OutputIndex: s.outputIndex,
			Item:        item,
		})
		if err != nil {
			return fmt.Errorf("failed to enqueue output_item.added event: %w", err)
		}
	}

	s.toolCallItemStarted[toolCallIndex] = true
	s.toolCallOutputIndex[toolCallIndex] = s.outputIndex
	s.currentItemID = itemID
	s.outputIndex++

	return nil
}

func (s *responsesInboundStream) handleFunctionCallDelta(tc llm.ToolCall) error {
	toolCallIndex := tc.Index
	storedToolCall := s.toolCalls[toolCallIndex]
	if tc.ID != "" {
		storedToolCall.ID = tc.ID
	}
	if tc.Type != "" {
		storedToolCall.Type = tc.Type
	}
	if tc.Function.Name != "" {
		storedToolCall.Function.Name = tc.Function.Name
	}
	if tc.Function.Namespace != "" {
		storedToolCall.Function.Namespace = tc.Function.Namespace
	}
	storedToolCall.Function.Arguments += tc.Function.Arguments

	argumentsToEmit := tc.Function.Arguments
	if !s.toolCallItemStarted[toolCallIndex] {
		if storedToolCall.Function.Name == "" {
			return nil
		}

		if err := s.startToolCallItem(toolCallIndex); err != nil {
			return err
		}

		// Arguments received before the identity became available have not been
		// emitted. Replay the complete buffered payload after output_item.added.
		argumentsToEmit = storedToolCall.Function.Arguments
	}

	if argumentsToEmit != "" {
		itemID := storedToolCall.ID
		if itemID == "" {
			itemID = s.currentItemID
		}

		err := s.enqueueEvent(&StreamEvent{
			Type:         StreamEventTypeFunctionCallArgumentsDelta,
			ItemID:       &itemID,
			OutputIndex:  s.toolCallOutputIndex[toolCallIndex],
			ContentIndex: lo.ToPtr(0),
			Delta:        argumentsToEmit,
		})
		if err != nil {
			return fmt.Errorf("failed to enqueue function_call_arguments.delta event: %w", err)
		}
	}

	return nil
}

func (s *responsesInboundStream) handleCustomToolCallDelta(tc llm.ToolCall) error {
	toolCallIndex := tc.Index
	s.toolCalls[toolCallIndex].ResponseCustomToolCall.Input += tc.ResponseCustomToolCall.Input

	if tc.ResponseCustomToolCall.Input != "" {
		itemID := s.toolCalls[toolCallIndex].ID
		if itemID == "" {
			itemID = s.currentItemID
		}

		err := s.enqueueEvent(&StreamEvent{
			Type:        StreamEventTypeCustomToolCallInputDelta,
			ItemID:      &itemID,
			OutputIndex: s.toolCallOutputIndex[toolCallIndex],
			Delta:       tc.ResponseCustomToolCall.Input,
		})
		if err != nil {
			return fmt.Errorf("failed to enqueue custom_tool_call_input.delta event: %w", err)
		}
	}

	return nil
}

func (s *responsesInboundStream) closeReasoningItem() error {
	if !s.hasReasoningItemStarted {
		return nil
	}

	s.hasReasoningItemStarted = false
	fullReasoning := s.accumulatedReasoning.String()
	hadSummaryPart := s.hasReasoningSummaryPart

	// Emit reasoning summary done events only if we started the summary part.
	if hadSummaryPart {
		// Emit reasoning_summary_text.done with accumulated text
		err := s.enqueueEvent(&StreamEvent{
			Type:         StreamEventTypeReasoningSummaryTextDone,
			ItemID:       &s.currentItemID,
			OutputIndex:  s.outputIndex,
			SummaryIndex: lo.ToPtr(0),
			Text:         fullReasoning,
		})
		if err != nil {
			return fmt.Errorf("failed to enqueue reasoning_summary_text.done event: %w", err)
		}

		// Emit reasoning_summary_part.done
		err = s.enqueueEvent(&StreamEvent{
			Type:         StreamEventTypeReasoningSummaryPartDone,
			ItemID:       &s.currentItemID,
			OutputIndex:  s.outputIndex,
			SummaryIndex: lo.ToPtr(0),
			Part: &StreamEventContentPart{
				Type: "summary_text",
				Text: fullReasoning,
			},
		})
		if err != nil {
			return fmt.Errorf("failed to enqueue reasoning_summary_part.done event: %w", err)
		}
	}

	s.hasReasoningSummaryPart = false

	// Emit output_item.done with complete reasoning item
	var encryptedContent *string

	if s.accumulatedReasoningSignature.Len() > 0 {
		encoded := s.accumulatedReasoningSignature.String()
		encryptedContent = lo.ToPtr(encoded)
	}

	var summary []ReasoningSummary
	if hadSummaryPart {
		summary = []ReasoningSummary{{
			Type: "summary_text",
			Text: fullReasoning,
		}}
	} else {
		summary = []ReasoningSummary{}
	}

	item := Item{
		ID:               s.currentItemID,
		Type:             "reasoning",
		Summary:          summary,
		EncryptedContent: encryptedContent,
	}

	err := s.enqueueEvent(&StreamEvent{
		Type:        StreamEventTypeOutputItemDone,
		OutputIndex: s.outputIndex,
		Item:        &item,
	})
	if err != nil {
		return fmt.Errorf("failed to enqueue output_item.done event: %w", err)
	}

	s.outputIndex++
	s.accumulatedReasoning.Reset()
	s.accumulatedReasoningSignature.Reset()
	s.currentReasoningSourceID = ""

	return nil
}

func (s *responsesInboundStream) closeMessageItem() error {
	if !s.hasMessageItemStarted {
		return nil
	}

	s.hasMessageItemStarted = false

	// Close content part first
	if err := s.closeCurrentContentPart(); err != nil {
		return err
	}

	// Emit output_item.done with complete message content
	contentItems := append([]Item(nil), s.messageContentItems...)

	item := Item{
		ID:      s.currentItemID,
		Type:    "message",
		Status:  lo.ToPtr("completed"),
		Role:    "assistant",
		Content: &Input{Items: contentItems},
	}
	item.Content.Items, _ = attachAnnotationsToFirstTextItem(item.Content.Items, s.pendingAnnotations)
	s.pendingAnnotations = nil

	err := s.enqueueEvent(&StreamEvent{
		Type:        StreamEventTypeOutputItemDone,
		OutputIndex: s.outputIndex,
		Item:        &item,
	})
	if err != nil {
		return fmt.Errorf("failed to enqueue output_item.done event: %w", err)
	}

	s.outputIndex++
	s.contentIndex = 0
	s.messageContentItems = nil

	return nil
}

func (s *responsesInboundStream) closeCurrentContentPart() error {
	if !s.hasContentPartStarted {
		return nil
	}

	s.hasContentPartStarted = false
	contentType := s.currentContentPartType
	s.currentContentPartType = ""
	content := s.currentContentPart.String()

	switch contentType {
	case "output_text":
		if err := s.enqueueEvent(&StreamEvent{
			Type: StreamEventTypeOutputTextDone, ItemID: &s.currentItemID, OutputIndex: s.outputIndex,
			ContentIndex: &s.contentIndex, Text: content,
		}); err != nil {
			return fmt.Errorf("failed to enqueue output_text.done event: %w", err)
		}
		contentPartItems, _ := attachAnnotationsToFirstTextItem([]Item{{
			Type: "output_text", Text: lo.ToPtr(content), Annotations: []Annotation{},
		}}, s.pendingAnnotations)
		if err := s.enqueueEvent(&StreamEvent{
			Type: StreamEventTypeContentPartDone, ItemID: &s.currentItemID, OutputIndex: s.outputIndex,
			ContentIndex: &s.contentIndex,
			Part:         &StreamEventContentPart{Type: "output_text", Text: content, Annotations: contentPartItems[0].Annotations},
		}); err != nil {
			return fmt.Errorf("failed to enqueue content_part.done event: %w", err)
		}
		s.messageContentItems = append(s.messageContentItems, Item{
			Type: "output_text", Text: lo.ToPtr(content), Annotations: []Annotation{},
		})
	case "refusal":
		if err := s.enqueueEvent(&StreamEvent{
			Type: StreamEventTypeRefusalDone, ItemID: &s.currentItemID, OutputIndex: s.outputIndex,
			ContentIndex: &s.contentIndex, Refusal: content,
		}); err != nil {
			return fmt.Errorf("failed to enqueue refusal.done event: %w", err)
		}
		if err := s.enqueueEvent(&StreamEvent{
			Type: StreamEventTypeContentPartDone, ItemID: &s.currentItemID, OutputIndex: s.outputIndex,
			ContentIndex: &s.contentIndex,
			Part:         &StreamEventContentPart{Type: "refusal", Refusal: lo.ToPtr(content)},
		}); err != nil {
			return fmt.Errorf("failed to enqueue refusal content_part.done event: %w", err)
		}
		s.messageContentItems = append(s.messageContentItems, Item{Type: "refusal", Refusal: lo.ToPtr(content)})
	}
	s.currentContentPart.Reset()
	s.contentIndex++

	return nil
}

func (s *responsesInboundStream) closeCurrentOutputItem() error {
	// Close message item if open
	if s.hasMessageItemStarted {
		if err := s.closeMessageItem(); err != nil {
			return err
		}
	}

	// Close reasoning item if open
	if s.hasReasoningItemStarted {
		if err := s.closeReasoningItem(); err != nil {
			return err
		}
	}

	// Close any open tool call items
	for idx, tc := range s.toolCalls {
		if !s.toolCallItemStarted[idx] {
			continue
		}

		itemID := tc.ID
		if itemID == "" {
			itemID = s.currentItemID
		}

		switch {
		case tc.ResponseCustomToolCall != nil:
			// Custom tool call - emit custom_tool_call_input.done then output_item.done
			fullInput := tc.ResponseCustomToolCall.Input

			err := s.enqueueEvent(&StreamEvent{
				Type:        StreamEventTypeCustomToolCallInputDone,
				ItemID:      &itemID,
				OutputIndex: s.toolCallOutputIndex[idx],
				Input:       fullInput,
			})
			if err != nil {
				return fmt.Errorf("failed to enqueue custom_tool_call_input.done event: %w", err)
			}

			item := Item{
				ID:     itemID,
				Type:   "custom_tool_call",
				Status: lo.ToPtr("completed"),
				CallID: tc.ResponseCustomToolCall.CallID,
				Name:   tc.ResponseCustomToolCall.Name,
				Input:  lo.ToPtr(fullInput),
			}

			err = s.enqueueEvent(&StreamEvent{
				Type:        StreamEventTypeOutputItemDone,
				OutputIndex: s.toolCallOutputIndex[idx],
				Item:        &item,
			})
			if err != nil {
				return fmt.Errorf("failed to enqueue output_item.done event: %w", err)
			}

		default:
			// Function call - emit function_call_arguments.done then output_item.done
			err := s.enqueueEvent(&StreamEvent{
				Type:        StreamEventTypeFunctionCallArgumentsDone,
				ItemID:      &itemID,
				OutputIndex: s.toolCallOutputIndex[idx],
				CallID:      tc.ID,
				Name:        tc.Function.Name,
				Namespace:   tc.Function.Namespace,
				Arguments:   tc.Function.Arguments,
			})
			if err != nil {
				return fmt.Errorf("failed to enqueue function_call_arguments.done event: %w", err)
			}

			item := Item{
				ID:        itemID,
				Type:      "function_call",
				Status:    lo.ToPtr("completed"),
				CallID:    tc.ID,
				Name:      tc.Function.Name,
				Namespace: tc.Function.Namespace,
				Arguments: tc.Function.Arguments,
			}

			err = s.enqueueEvent(&StreamEvent{
				Type:        StreamEventTypeOutputItemDone,
				OutputIndex: s.toolCallOutputIndex[idx],
				Item:        &item,
			})
			if err != nil {
				return fmt.Errorf("failed to enqueue output_item.done event: %w", err)
			}
		}

		s.toolCallItemStarted[idx] = false
	}

	return nil
}

func (s *responsesInboundStream) emitStreamErrorEvent(err error) error {
	code, message := classifyStreamError(err)
	detail := llm.ErrorDetail{Type: "server_error", Code: code, Message: message}
	var responseErr *llm.ResponseError
	statusCode := 0
	if errors.As(err, &responseErr) {
		statusCode = responseErr.StatusCode
		detail = responseErr.Detail
		if detail.Type == "" {
			detail.Type = "server_error"
		}
		if detail.Code == "" {
			detail.Code = "stream_error"
		}
		if detail.Message == "" {
			detail.Message = "upstream request failed"
		}
	}

	if s.hasResponseCreated {
		response := s.buildFailedResponse(detail)
		if err := s.enqueueEvent(&StreamEvent{
			Type:       StreamEventTypeResponseFailed,
			StatusCode: statusCode,
			Response:   response,
		}); err != nil {
			return err
		}
	} else {
		param := lo.EmptyableToPtr(detail.Param)
		if err := s.enqueueEvent(&StreamEvent{
			Type:       StreamEventTypeError,
			StatusCode: statusCode,
			Code:       detail.Code,
			Message:    detail.Message,
			Param:      param,
			RequestID:  detail.RequestID,
		}); err != nil {
			return err
		}
	}

	s.errorEventEmitted = true

	return nil
}

func classifyStreamError(err error) (code, message string) {
	code = "stream_error"
	message = err.Error()

	if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
		code = "upstream_eof"
		message = "upstream connection closed unexpectedly"
		return code, message
	}

	if errors.Is(err, context.Canceled) {
		code = "client_cancel"
		message = "client disconnected"
		return code, message
	}

	if errors.Is(err, context.DeadlineExceeded) {
		code = "timeout"
		message = "request timeout"
		return code, message
	}

	var httpErr *httpclient.Error
	if errors.As(err, &httpErr) {
		code = "api_error"
		message = string(httpErr.Body)
		if message == "" {
			message = httpErr.Status
		}
		return code, message
	}

	if errors.Is(err, ErrStreamIncomplete) {
		code = "incomplete_stream"
		message = "stream ended without terminal event"
		return code, message
	}

	return code, message
}

func (s *responsesInboundStream) buildFailedResponse(detail llm.ErrorDetail) *Response {
	response := &Response{
		Object:             "response",
		ID:                 s.responseID,
		Model:              s.model,
		CreatedAt:          s.createdAt,
		Status:             lo.ToPtr("failed"),
		Output:             []Item{},
		PreviousResponseID: s.previousResponseID,
		Error: &Error{
			Type:      detail.Type,
			Code:      detail.Code,
			Message:   detail.Message,
			Param:     lo.EmptyableToPtr(detail.Param),
			RequestID: detail.RequestID,
		},
	}
	if s.serviceTier != "" {
		response.ServiceTier = lo.ToPtr(s.serviceTier)
	}

	if s.aggregator != nil {
		aggregated := s.aggregator.buildResponse()
		response.Output = aggregated.Output
		response.Usage = aggregated.Usage
		if response.ServiceTier == nil {
			response.ServiceTier = aggregated.ServiceTier
		}
	}
	if s.usage != nil {
		response.Usage = ConvertLLMUsageToResponsesUsage(s.usage)
	}

	return response
}

func (s *responsesInboundStream) Current() *httpclient.StreamEvent {
	if s.queueIndex < len(s.eventQueue) {
		event := s.eventQueue[s.queueIndex]
		s.queueIndex++

		return event
	}

	return nil
}

func (s *responsesInboundStream) Err() error {
	// If we've already emitted an error event to the client, return nil
	// to avoid double error emission by the SSE writer
	if s.errorEventEmitted {
		return nil
	}

	if s.err != nil {
		return s.err
	}

	// A source error after a terminal response must not become a second outcome.
	if s.responseCompleted {
		return nil
	}

	return s.source.Err()
}

func (s *responsesInboundStream) Close() error {
	return s.source.Close()
}

// AggregateStreamChunks aggregates streaming chunks into a complete response body.
func (t *InboundTransformer) AggregateStreamChunks(
	ctx context.Context,
	chunks []*httpclient.StreamEvent,
) ([]byte, llm.ResponseMeta, error) {
	return AggregateStreamChunks(ctx, chunks)
}
