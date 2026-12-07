package server_test

import (
	"context"
	"testing"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"

	mocks "github.com/inference-gateway/adk/server/mocks"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	zap "go.uber.org/zap"
	zapcore "go.uber.org/zap/zapcore"
	observer "go.uber.org/zap/zaptest/observer"

	server "github.com/inference-gateway/adk/server"
	types "github.com/inference-gateway/adk/types"
)

// undecodableEvent builds an event whose payload is not valid JSON, so DataAs fails.
func undecodableEvent(eventType string) cloudevents.Event {
	event := cloudevents.NewEvent()
	event.SetID("undecodable-" + eventType)
	event.SetType(eventType)
	event.SetSource("test")
	_ = event.SetData(cloudevents.ApplicationJSON, []byte("{not-json"))
	return event
}

// terminalCompletedEvent builds a decodable terminal status event used to prove
// the event loop keeps processing later events after an undecodable one.
func terminalCompletedEvent() cloudevents.Event {
	event := cloudevents.NewEvent()
	event.SetID("status-completed")
	event.SetType(types.EventTaskStatusChanged)
	event.SetSource("test")
	_ = event.SetData(cloudevents.ApplicationJSON, types.TaskStatus{State: types.TaskStateCompleted})
	return event
}

// streamOf delivers the given events on a closed channel.
func streamOf(events ...cloudevents.Event) <-chan cloudevents.Event {
	stream := make(chan cloudevents.Event, len(events))
	for _, event := range events {
		stream <- event
	}
	close(stream)
	return stream
}

// assertDecodeWarning requires exactly one decode warning naming the event type.
func assertDecodeWarning(t *testing.T, logs *observer.ObservedLogs, eventType string) {
	t.Helper()
	warnings := logs.FilterMessage("skipping undecodable event data").
		FilterField(zap.String("event_type", eventType))
	require.Equal(t, 1, warnings.Len(), "exactly one warning naming the event type should be logged")
}

func TestDecodeEventDataWarning_BackgroundHandler(t *testing.T) {
	tests := []struct {
		name      string
		eventType string
	}{
		{"status change", types.EventTaskStatusChanged},
		{"iteration completed", types.EventIterationCompleted},
		{"input required", types.EventInputRequired},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core, logs := observer.New(zapcore.DebugLevel)
			agent := &mocks.FakeOpenAICompatibleAgent{}
			agent.RunWithStreamStub = func(_ context.Context, _ []types.Message) (<-chan cloudevents.Event, error) {
				return streamOf(undecodableEvent(tt.eventType), terminalCompletedEvent()), nil
			}

			handler := server.NewDefaultBackgroundTaskHandler(zap.New(core), agent)
			contextID := "test-context"
			task := &types.Task{
				ID:        "test-task",
				ContextID: &contextID,
				Status:    types.TaskStatus{State: types.TaskStateSubmitted},
				History:   []types.Message{},
			}
			message := &types.Message{
				MessageID: "in-1",
				Role:      types.RoleUser,
				Parts:     []types.Part{types.CreateTextPart("hi")},
			}

			result, err := handler.HandleTask(context.Background(), task, message)
			require.NoError(t, err)
			assert.Equal(t, types.TaskStateCompleted, result.Status.State,
				"the loop should keep processing later events after the undecodable one")
			assertDecodeWarning(t, logs, tt.eventType)
		})
	}
}

func TestDecodeEventDataWarning_MessageStream(t *testing.T) {
	tests := []struct {
		name      string
		eventType string
	}{
		{"delta", types.EventDelta},
		{"artifact update", types.EventTaskArtifactUpdated},
		{"iteration completed", types.EventIterationCompleted},
		{"status change", types.EventTaskStatusChanged},
		{"input required", types.EventInputRequired},
		{"task interrupted", types.EventTaskInterrupted},
		{"stream failed", types.EventStreamFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core, logs := observer.New(zapcore.DebugLevel)
			logger := zap.New(core)

			createdTask := &types.Task{
				ID:      "stream-task",
				Status:  types.TaskStatus{State: types.TaskStateSubmitted},
				History: []types.Message{},
			}
			taskManager := &mocks.FakeTaskManager{}
			taskManager.CreateTaskReturns(createdTask)

			streamingHandler := &mocks.FakeStreamableTaskHandler{}
			streamingHandler.HandleStreamingTaskReturns(
				streamOf(undecodableEvent(tt.eventType), terminalCompletedEvent()), nil)

			handler := server.NewDefaultA2AProtocolHandler(
				logger,
				&mocks.FakeStorage{},
				taskManager,
				server.NewDefaultResponseSender(logger),
			)

			c, w := newRequestContext(t, "{}")
			reqID := any("req-1")
			req := types.JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      &reqID,
				Method:  "SendStreamingMessage",
				Params: &types.Struct{
					"message": map[string]any{
						"role": "user",
						"parts": []any{
							map[string]any{"kind": "text", "text": "hi"},
						},
					},
				},
			}

			handler.HandleMessageStream(c, req, streamingHandler)

			assertDecodeWarning(t, logs, tt.eventType)
			assert.Contains(t, w.Body.String(), `"state":"TASK_STATE_COMPLETED"`,
				"the loop should keep processing later events after the undecodable one")
		})
	}
}
