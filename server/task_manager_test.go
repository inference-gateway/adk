package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	assert "github.com/stretchr/testify/assert"

	zap "go.uber.org/zap"

	server "github.com/inference-gateway/adk/server"
	serverConfig "github.com/inference-gateway/adk/server/config"
	types "github.com/inference-gateway/adk/types"
)

func TestDefaultTaskManager_CreateTask(t *testing.T) {
	tests := []struct {
		name      string
		contextID string
		state     types.TaskState
		message   *types.Message
	}{
		{
			name:      "create task with submitted state",
			contextID: "context-1",
			state:     types.TaskStateSubmitted,
			message: &types.Message{
				MessageID: "msg-1",
				Role:      types.RoleAgent,
				Parts: []types.Part{
					types.CreateTextPart("Test message"),
				},
			},
		},
		{
			name:      "create task with working state",
			contextID: "context-2",
			state:     types.TaskStateWorking,
			message: &types.Message{
				MessageID: "msg-2",
				Role:      types.RoleAgent,
				Parts: []types.Part{
					types.CreateTextPart("Processing..."),
				},
			},
		},
		{
			name:      "create task with completed state",
			contextID: "context-3",
			state:     types.TaskStateCompleted,
			message: &types.Message{
				MessageID: "msg-3",
				Role:      types.RoleAgent,
				Parts: []types.Part{
					types.CreateTextPart("Task completed"),
				},
			},
		},
		{
			name:      "create task with failed state",
			contextID: "context-4",
			state:     types.TaskStateFailed,
			message: &types.Message{
				MessageID: "msg-4",
				Role:      types.RoleAgent,
				Parts: []types.Part{
					types.CreateTextPart("Task failed"),
				},
			},
		},
		{
			name:      "create task with nil message",
			contextID: "context-5",
			state:     types.TaskStateSubmitted,
			message:   nil,
		},
		{
			name:      "create task with empty context",
			contextID: "",
			state:     types.TaskStateSubmitted,
			message: &types.Message{
				MessageID: "msg-6",
				Role:      "user",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := zap.NewNop()
			taskManager := server.NewDefaultTaskManager(logger)

			task := taskManager.CreateTask(tt.contextID, tt.state, tt.message)

			assert.NotNil(t, task)
			assert.NotEmpty(t, task.ID)
			assert.Equal(t, tt.contextID, task.GetContextID())
			assert.Equal(t, tt.state, task.Status.State)
			assert.Equal(t, tt.message, task.Status.Message)
			assert.NotNil(t, task.Status.Timestamp)
		})
	}
}

func TestDefaultTaskManager_GetTask(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	message := &types.Message{
		MessageID: "test-msg",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("Test message"),
		},
	}

	createdTask := taskManager.CreateTask("test-context", types.TaskStateSubmitted, message)

	err := taskManager.GetStorage().EnqueueTask(context.Background(), createdTask, "test-request-id")
	assert.NoError(t, err)

	retrievedTask, exists := taskManager.GetTask(createdTask.ID)
	assert.True(t, exists)
	assert.NotNil(t, retrievedTask)
	assert.Equal(t, createdTask.ID, retrievedTask.ID)
	assert.Equal(t, createdTask.ContextID, retrievedTask.ContextID)
	assert.Equal(t, createdTask.Status.State, retrievedTask.Status.State)

	nonExistentTask, exists := taskManager.GetTask("non-existent-id")
	assert.False(t, exists)
	assert.Nil(t, nonExistentTask)

	emptyTask, exists := taskManager.GetTask("")
	assert.False(t, exists)
	assert.Nil(t, emptyTask)
}

func TestDefaultTaskManager_ListTasksEmptyMarshalsAsArray(t *testing.T) {
	taskManager := server.NewDefaultTaskManager(zap.NewNop())

	result, err := taskManager.ListTasks(types.ListTasksRequest{})
	assert.NoError(t, err)

	body, err := json.Marshal(result)
	assert.NoError(t, err)
	assert.Contains(t, string(body), `"tasks":[]`)
}

func TestDefaultTaskManager_CleanupCompletedTasks(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	submittedTask := taskManager.CreateTask("context-1", types.TaskStateSubmitted, nil)
	workingTask := taskManager.CreateTask("context-2", types.TaskStateWorking, nil)
	completedTask := taskManager.CreateTask("context-3", types.TaskStateCompleted, nil)
	failedTask := taskManager.CreateTask("context-4", types.TaskStateFailed, nil)

	storage := taskManager.GetStorage()
	err := storage.EnqueueTask(context.Background(), submittedTask, "req-1")
	assert.NoError(t, err)
	err = storage.EnqueueTask(context.Background(), workingTask, "req-2")
	assert.NoError(t, err)
	err = storage.EnqueueTask(context.Background(), completedTask, "req-3")
	assert.NoError(t, err)
	err = storage.EnqueueTask(context.Background(), failedTask, "req-4")
	assert.NoError(t, err)

	_, exists := taskManager.GetTask(submittedTask.ID)
	assert.True(t, exists)
	_, exists = taskManager.GetTask(workingTask.ID)
	assert.True(t, exists)
	_, exists = taskManager.GetTask(completedTask.ID)
	assert.True(t, exists)
	_, exists = taskManager.GetTask(failedTask.ID)
	assert.True(t, exists)

	err = taskManager.UpdateTask(completedTask)
	assert.NoError(t, err)
	err = taskManager.UpdateTask(failedTask)
	assert.NoError(t, err)

	taskManager.CleanupCompletedTasks()

	_, exists = taskManager.GetTask(submittedTask.ID)
	assert.True(t, exists, "submitted task should remain")
	_, exists = taskManager.GetTask(workingTask.ID)
	assert.True(t, exists, "working task should remain")

	_, exists = taskManager.GetTask(completedTask.ID)
	assert.False(t, exists, "completed task should be cleaned up")
	_, exists = taskManager.GetTask(failedTask.ID)
	assert.False(t, exists, "failed task should be cleaned up")
}

func TestDefaultTaskManager_ConcurrentAccess(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	numGoroutines := 10
	tasksChan := make(chan *types.Task, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			message := &types.Message{
				MessageID: "concurrent-msg",
				Role:      "user",
			}
			task := taskManager.CreateTask("concurrent-context", types.TaskStateSubmitted, message)
			tasksChan <- task
		}(i)
	}

	createdTasks := make([]*types.Task, 0, numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		task := <-tasksChan
		createdTasks = append(createdTasks, task)
	}

	taskIDs := make(map[string]bool)
	for _, task := range createdTasks {
		assert.NotEmpty(t, task.ID)
		assert.False(t, taskIDs[task.ID], "Task ID should be unique: %s", task.ID)
		taskIDs[task.ID] = true
	}

	assert.Len(t, taskIDs, numGoroutines, "All tasks should have unique IDs")
}

func TestNewDefaultTaskManager(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	assert.NotNil(t, taskManager)
}

func TestNewDefaultTaskManager_WithNilLogger(t *testing.T) {
	assert.NotPanics(t, func() {
		taskManager := server.NewDefaultTaskManager(nil)
		assert.NotNil(t, taskManager)
	})
}

func TestDefaultTaskManager_ConversationContextPreservation(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	contextID := "test-conversation-context"

	firstMessage := &types.Message{
		MessageID: "msg-1",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("Hello, what's the weather like?"),
		},
	}

	task1 := taskManager.CreateTask(contextID, types.TaskStateSubmitted, firstMessage)
	assert.NotNil(t, task1)
	assert.Equal(t, contextID, task1.GetContextID())
	assert.Len(t, task1.History, 1)
	assert.Equal(t, *firstMessage, task1.History[0])

	assistantResponse1 := &types.Message{
		MessageID: "msg-response-1",
		Role:      types.RoleAgent,
		Parts: []types.Part{
			types.CreateTextPart("It's sunny today with a temperature of 72°F."),
		},
	}

	task1.History = append(task1.History, *assistantResponse1)

	task1.Status.State = types.TaskStateCompleted
	err := taskManager.UpdateTask(task1)
	assert.NoError(t, err)

	completedHistory := taskManager.GetConversationHistory(contextID)
	assert.Len(t, completedHistory, 2)
	assert.Equal(t, *firstMessage, completedHistory[0])
	assert.Equal(t, *assistantResponse1, completedHistory[1])

	secondMessage := &types.Message{
		MessageID: "msg-2",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("What about tomorrow?"),
		},
	}

	task2 := taskManager.CreateTaskWithHistory(contextID, types.TaskStateSubmitted, secondMessage, completedHistory)
	assert.NotNil(t, task2)
	assert.Equal(t, contextID, task2.GetContextID())
	assert.NotEqual(t, task1.ID, task2.ID)

	assert.Len(t, task2.History, 3)
	assert.Equal(t, *firstMessage, task2.History[0])
	assert.Equal(t, *assistantResponse1, task2.History[1])
	assert.Equal(t, *secondMessage, task2.History[2])

	assistantResponse2 := &types.Message{
		MessageID: "msg-response-2",
		Role:      types.RoleAgent,
		Parts: []types.Part{
			types.CreateTextPart("Tomorrow will be partly cloudy with a high of 68°F."),
		},
	}

	task2.History = append(task2.History, *assistantResponse2)

	task2.Status.State = types.TaskStateCompleted
	err = taskManager.UpdateTask(task2)
	assert.NoError(t, err)

	finalHistory := taskManager.GetConversationHistory(contextID)
	assert.Len(t, finalHistory, 4)
	assert.Equal(t, *firstMessage, finalHistory[0])
	assert.Equal(t, *assistantResponse1, finalHistory[1])
	assert.Equal(t, *secondMessage, finalHistory[2])
	assert.Equal(t, *assistantResponse2, finalHistory[3])

	thirdMessage := &types.Message{
		MessageID: "msg-3",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("Should I bring an umbrella?"),
		},
	}

	task3 := taskManager.CreateTask(contextID, types.TaskStateSubmitted, thirdMessage)
	assert.NotNil(t, task3)
	assert.Equal(t, contextID, task3.GetContextID())

	assert.Len(t, task3.History, 1)
	assert.Equal(t, *thirdMessage, task3.History[0])
}

func TestDefaultTaskManager_ConversationHistoryIsolation(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	contextID1 := "context-1"
	contextID2 := "context-2"

	message1 := &types.Message{
		MessageID: "msg-1",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("Message for context 1"),
		},
	}

	message2 := &types.Message{
		MessageID: "msg-2",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("Message for context 2"),
		},
	}

	task1 := taskManager.CreateTask(contextID1, types.TaskStateSubmitted, message1)
	task2 := taskManager.CreateTask(contextID2, types.TaskStateSubmitted, message2)

	assert.Len(t, task1.History, 1)
	assert.Equal(t, *message1, task1.History[0])

	assert.Len(t, task2.History, 1)
	assert.Equal(t, *message2, task2.History[0])

	response1 := &types.Message{
		MessageID: "response-1",
		Role:      types.RoleAgent,
		Parts: []types.Part{
			types.CreateTextPart("Response to context 1"),
		},
	}

	task1.History = append(task1.History, *response1)

	task1.Status.State = types.TaskStateCompleted
	var err error
	err = taskManager.UpdateTask(task1)
	assert.NoError(t, err)

	task2.Status.State = types.TaskStateCompleted
	err = taskManager.UpdateTask(task2)
	assert.NoError(t, err)

	message3 := &types.Message{
		MessageID: "msg-3",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("Follow-up for context 1"),
		},
	}

	task3 := taskManager.CreateTask(contextID1, types.TaskStateSubmitted, message3)

	assert.Len(t, task3.History, 1)
	assert.Equal(t, *message3, task3.History[0])

	message4 := &types.Message{
		MessageID: "msg-4",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("Follow-up for context 2"),
		},
	}

	task4 := taskManager.CreateTask(contextID2, types.TaskStateSubmitted, message4)

	assert.Len(t, task4.History, 1)
	assert.Equal(t, *message4, task4.History[0])

	history1 := taskManager.GetConversationHistory(contextID1)
	assert.Len(t, history1, 2)
	assert.Equal(t, *message1, history1[0])
	assert.Equal(t, *response1, history1[1])

	history2 := taskManager.GetConversationHistory(contextID2)
	assert.Len(t, history2, 1)
	assert.Equal(t, *message2, history2[0])
}

func TestDefaultTaskManager_GetConversationHistory(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	contextID := "test-context"

	history := taskManager.GetConversationHistory(contextID)
	assert.Empty(t, history)

	message := &types.Message{
		MessageID: "msg-1",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("Test message"),
		},
	}

	task := taskManager.CreateTask(contextID, types.TaskStateSubmitted, message)

	response := &types.Message{
		MessageID: "response-1",
		Role:      types.RoleAgent,
		Parts: []types.Part{
			types.CreateTextPart("Test response"),
		},
	}

	task.History = append(task.History, *response)

	task.Status.State = types.TaskStateCompleted
	err := taskManager.UpdateTask(task)
	assert.NoError(t, err)

	history = taskManager.GetConversationHistory(contextID)
	assert.Len(t, history, 2)
	assert.Equal(t, *message, history[0])
	assert.Equal(t, *response, history[1])

	history[0].Parts = []types.Part{
		types.CreateTextPart("Modified message"),
	}

	freshHistory := taskManager.GetConversationHistory(contextID)
	assert.Len(t, freshHistory, 2)
	assert.NotNil(t, freshHistory[0].Parts[0].Text)
	assert.Equal(t, "Test message", *freshHistory[0].Parts[0].Text)
}

func TestDefaultTaskManager_UpdateConversationHistory(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	contextID := "test-context"

	messages := []types.Message{
		{
			MessageID: "msg-1",
			Role:      types.RoleUser,
			Parts: []types.Part{
				types.CreateTextPart("First message"),
			},
		},
		{
			MessageID: "msg-2",
			Role:      types.RoleAgent,
			Parts: []types.Part{
				types.CreateTextPart("First response"),
			},
		},
	}

	taskManager.UpdateConversationHistory(contextID, messages)

	history := taskManager.GetConversationHistory(contextID)
	assert.Len(t, history, 2)
	assert.Equal(t, messages[0], history[0])
	assert.Equal(t, messages[1], history[1])

	messages[0].Parts = []types.Part{
		types.CreateTextPart("Modified message"),
	}

	freshHistory := taskManager.GetConversationHistory(contextID)
	assert.NotNil(t, freshHistory[0].Parts[0].Text)
	assert.Equal(t, "First message", *freshHistory[0].Parts[0].Text)
}

func TestDefaultTaskManager_TaskRetention(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	contextID := "test-context"

	for i := 0; i < 5; i++ {
		message := &types.Message{
			MessageID: fmt.Sprintf("completed-msg-%d", i),
			Role:      "user",
			Parts:     []types.Part{types.CreateTextPart(fmt.Sprintf("Completed message %d", i))},
		}
		task := taskManager.CreateTask(contextID, types.TaskStateCompleted, message)
		assert.NotNil(t, task)
	}

	for i := 0; i < 3; i++ {
		message := &types.Message{
			MessageID: fmt.Sprintf("failed-msg-%d", i),
			Role:      "user",
			Parts:     []types.Part{types.CreateTextPart(fmt.Sprintf("Failed message %d", i))},
		}
		task := taskManager.CreateTask(contextID, types.TaskStateFailed, message)
		assert.NotNil(t, task)
	}

	retentionConfig := serverConfig.TaskRetentionConfig{
		MaxCompletedTasks: 2,
		MaxFailedTasks:    1,
		CleanupInterval:   0,
	}
	taskManager.SetRetentionConfig(retentionConfig)

	storage := taskManager.GetStorage()
	removedCount := storage.CleanupTasksWithRetention(retentionConfig.MaxCompletedTasks, retentionConfig.MaxFailedTasks)

	assert.Equal(t, 5, removedCount)

	allTasks, err := taskManager.ListTasks(types.ListTasksRequest{
		ContextID: &contextID,
		PageSize:  new(100),
	})
	assert.NoError(t, err)

	completedCount := 0
	failedCount := 0
	for _, task := range allTasks.Tasks {
		switch task.Status.State {
		case types.TaskStateCompleted:
			completedCount++
		case types.TaskStateFailed:
			failedCount++
		}
	}

	assert.Equal(t, 2, completedCount, "should keep only 2 completed tasks")
	assert.Equal(t, 1, failedCount, "should keep only 1 failed task")
}

func TestDefaultTaskManager_ConversationHistoryLimitViaCreateTask(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	contextID := "test-context"

	message1 := &types.Message{
		MessageID: "msg-1",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("First message"),
		},
	}
	task1 := taskManager.CreateTask(contextID, types.TaskStateSubmitted, message1)

	task1.Status.State = types.TaskStateCompleted
	err := taskManager.UpdateTask(task1)
	assert.NoError(t, err)

	message2 := &types.Message{
		MessageID: "msg-2",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("Second message"),
		},
	}
	task2 := taskManager.CreateTask(contextID, types.TaskStateSubmitted, message2)

	message3 := &types.Message{
		MessageID: "msg-3",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("Third message"),
		},
	}
	task3 := taskManager.CreateTask(contextID, types.TaskStateSubmitted, message3)

	assert.Len(t, task1.History, 1)
	assert.Equal(t, "msg-1", task1.History[0].MessageID)

	assert.Len(t, task2.History, 1)
	assert.Equal(t, "msg-2", task2.History[0].MessageID)

	assert.Len(t, task3.History, 1)
	assert.Equal(t, "msg-3", task3.History[0].MessageID)
}

func TestDefaultTaskManager_CancelTask_StateValidation(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	tests := []struct {
		name          string
		initialState  types.TaskState
		shouldSucceed bool
		errorMsg      string
	}{
		{
			name:          "can cancel submitted task",
			initialState:  types.TaskStateSubmitted,
			shouldSucceed: true,
		},
		{
			name:          "can cancel working task",
			initialState:  types.TaskStateWorking,
			shouldSucceed: true,
		},
		{
			name:          "can cancel input-required task",
			initialState:  types.TaskStateInputRequired,
			shouldSucceed: true,
		},
		{
			name:          "can cancel auth-required task",
			initialState:  types.TaskStateAuthRequired,
			shouldSucceed: true,
		},
		{
			name:          "can cancel unknown task",
			initialState:  types.TaskStateUnspecified,
			shouldSucceed: true,
		},
		{
			name:          "cannot cancel completed task",
			initialState:  types.TaskStateCompleted,
			shouldSucceed: false,
			errorMsg:      "cannot be canceled: current state is TASK_STATE_COMPLETED",
		},
		{
			name:          "cannot cancel failed task",
			initialState:  types.TaskStateFailed,
			shouldSucceed: false,
			errorMsg:      "cannot be canceled: current state is TASK_STATE_FAILED",
		},
		{
			name:          "cannot cancel already canceled task",
			initialState:  types.TaskStateCanceled,
			shouldSucceed: false,
			errorMsg:      "cannot be canceled: current state is TASK_STATE_CANCELED",
		},
		{
			name:          "cannot cancel rejected task",
			initialState:  types.TaskStateRejected,
			shouldSucceed: false,
			errorMsg:      "cannot be canceled: current state is TASK_STATE_REJECTED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := taskManager.CreateTask("test-context", tt.initialState, &types.Message{
				MessageID: "test-msg",
				Role:      "user",
				Parts: []types.Part{
					types.CreateTextPart("Test message"),
				},
			})

			err := taskManager.GetStorage().EnqueueTask(context.Background(), task, "test-request-id")
			assert.NoError(t, err)

			err = taskManager.CancelTask(task.ID)

			if tt.shouldSucceed {
				assert.NoError(t, err)

				retrievedTask, exists := taskManager.GetTask(task.ID)
				assert.True(t, exists)
				assert.Equal(t, types.TaskStateCanceled, retrievedTask.Status.State)
			} else {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)

				retrievedTask, exists := taskManager.GetTask(task.ID)
				assert.True(t, exists)
				assert.Equal(t, tt.initialState, retrievedTask.Status.State)
			}
		})
	}
}

func TestDefaultTaskManager_PauseTaskForInput(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	t.Run("pause existing task successfully", func(t *testing.T) {
		task := taskManager.CreateTask("test-context", types.TaskStateWorking, &types.Message{
			MessageID: "initial-msg",
			Role:      types.RoleUser,
			Parts: []types.Part{
				types.CreateTextPart("Initial message"),
			},
		})

		err := taskManager.GetStorage().EnqueueTask(context.Background(), task, "test-request-id")
		assert.NoError(t, err)

		pauseMessage := &types.Message{
			MessageID: "pause-msg",
			Role:      types.RoleAgent,
			Parts: []types.Part{
				types.CreateTextPart("Please provide more information"),
			},
		}

		err = taskManager.PauseTaskForInput(task.ID, pauseMessage)
		assert.NoError(t, err)

		retrievedTask, exists := taskManager.GetTask(task.ID)
		assert.True(t, exists)
		assert.Equal(t, types.TaskStateInputRequired, retrievedTask.Status.State)
		assert.Equal(t, pauseMessage, retrievedTask.Status.Message)

		assert.Len(t, retrievedTask.History, 2)
		assert.Equal(t, pauseMessage.MessageID, retrievedTask.History[1].MessageID)
	})

	t.Run("pause with nil message", func(t *testing.T) {
		task := taskManager.CreateTask("test-context-2", types.TaskStateWorking, nil)

		err := taskManager.GetStorage().EnqueueTask(context.Background(), task, "test-request-id-2")
		assert.NoError(t, err)

		err = taskManager.PauseTaskForInput(task.ID, nil)
		assert.NoError(t, err)

		retrievedTask, exists := taskManager.GetTask(task.ID)
		assert.True(t, exists)
		assert.Equal(t, types.TaskStateInputRequired, retrievedTask.Status.State)
		assert.Nil(t, retrievedTask.Status.Message)
	})

	t.Run("pause non-existent task", func(t *testing.T) {
		err := taskManager.PauseTaskForInput("non-existent-id", nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "task not found")
	})
}

func TestDefaultTaskManager_ResumeTaskWithInput(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	t.Run("resume paused task successfully", func(t *testing.T) {
		task := taskManager.CreateTask("test-context", types.TaskStateWorking, nil)

		err := taskManager.GetStorage().EnqueueTask(context.Background(), task, "test-request-id")
		assert.NoError(t, err)

		err = taskManager.PauseTaskForInput(task.ID, nil)
		assert.NoError(t, err)

		resumeMessage := &types.Message{
			MessageID: "resume-msg",
			Role:      "user",
			Parts: []types.Part{
				types.CreateTextPart("Here is the additional information"),
			},
		}

		err = taskManager.ResumeTaskWithInput(task.ID, resumeMessage)
		assert.NoError(t, err)

		retrievedTask, exists := taskManager.GetTask(task.ID)
		assert.True(t, exists)
		assert.Equal(t, types.TaskStateWorking, retrievedTask.Status.State)
		assert.Equal(t, resumeMessage, retrievedTask.Status.Message)

		assert.Len(t, retrievedTask.History, 1)
		assert.Equal(t, resumeMessage.MessageID, retrievedTask.History[0].MessageID)
	})

	t.Run("resume task in non-completed state should succeed", func(t *testing.T) {
		task := taskManager.CreateTask("test-context-2", types.TaskStateWorking, nil)

		err := taskManager.GetStorage().EnqueueTask(context.Background(), task, "test-request-id-2")
		assert.NoError(t, err)

		err = taskManager.ResumeTaskWithInput(task.ID, nil)
		assert.NoError(t, err)

		retrievedTask, exists := taskManager.GetTask(task.ID)
		assert.True(t, exists)
		assert.Equal(t, types.TaskStateWorking, retrievedTask.Status.State)
	})

	t.Run("resume completed task should fail", func(t *testing.T) {
		task := taskManager.CreateTask("test-context-3", types.TaskStateCompleted, nil)

		err := taskManager.GetStorage().EnqueueTask(context.Background(), task, "test-request-id-3")
		assert.NoError(t, err)

		err = taskManager.ResumeTaskWithInput(task.ID, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already completed and cannot be resumed")
		assert.Contains(t, err.Error(), "current state: TASK_STATE_COMPLETED")
	})

	t.Run("resume non-existent task", func(t *testing.T) {
		err := taskManager.ResumeTaskWithInput("non-existent-id", nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "task not found")
	})
}

func TestDefaultTaskManager_IsTaskPaused(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	t.Run("check paused task", func(t *testing.T) {
		task := taskManager.CreateTask("test-context", types.TaskStateWorking, nil)

		err := taskManager.GetStorage().EnqueueTask(context.Background(), task, "test-request-id")
		assert.NoError(t, err)

		isPaused, err := taskManager.IsTaskPaused(task.ID)
		assert.NoError(t, err)
		assert.False(t, isPaused)

		err = taskManager.PauseTaskForInput(task.ID, nil)
		assert.NoError(t, err)

		isPaused, err = taskManager.IsTaskPaused(task.ID)
		assert.NoError(t, err)
		assert.True(t, isPaused)
	})

	t.Run("check non-existent task", func(t *testing.T) {
		isPaused, err := taskManager.IsTaskPaused("non-existent-id")
		assert.Error(t, err)
		assert.False(t, isPaused)
		assert.Contains(t, err.Error(), "task not found")
	})
}

func TestDefaultTaskManager_PollTaskStatus_InputRequired(t *testing.T) {
	interruptedStates := []types.TaskState{types.TaskStateInputRequired, types.TaskStateAuthRequired}

	for _, state := range interruptedStates {
		t.Run("polling returns when task reaches "+string(state)+" state", func(t *testing.T) {
			logger := zap.NewNop()
			taskManager := server.NewDefaultTaskManager(logger)

			task := taskManager.CreateTask("test-context", types.TaskStateWorking, nil)

			err := taskManager.GetStorage().EnqueueTask(context.Background(), task, "test-request-id")
			assert.NoError(t, err)

			resultChan := make(chan *types.Task, 1)
			errorChan := make(chan error, 1)

			go func() {
				result, err := taskManager.PollTaskStatus(task.ID, 10*time.Millisecond, 1*time.Second)
				if err != nil {
					errorChan <- err
				} else {
					resultChan <- result
				}
			}()

			time.Sleep(50 * time.Millisecond)

			if state == types.TaskStateInputRequired {
				err = taskManager.PauseTaskForInput(task.ID, nil)
			} else {
				err = taskManager.UpdateState(task.ID, state)
			}
			assert.NoError(t, err)

			select {
			case result := <-resultChan:
				assert.Equal(t, state, result.Status.State)
			case err := <-errorChan:
				t.Fatalf("Polling failed with error: %v", err)
			case <-time.After(2 * time.Second):
				t.Fatal("Polling did not complete within timeout")
			}
		})
	}
}

func TestDefaultTaskManager_InputRequiredWorkflow(t *testing.T) {
	logger := zap.NewNop()
	taskManager := server.NewDefaultTaskManager(logger)

	initialMessage := &types.Message{
		MessageID: "initial-msg",
		Role:      types.RoleUser,
		Parts: []types.Part{
			types.CreateTextPart("Process this request"),
		},
	}
	task := taskManager.CreateTask("test-context", types.TaskStateWorking, initialMessage)

	err := taskManager.GetStorage().EnqueueTask(context.Background(), task, "test-request-id")
	assert.NoError(t, err)

	pauseMessage := &types.Message{
		MessageID: "pause-msg",
		Role:      types.RoleAgent,
		Parts: []types.Part{
			types.CreateTextPart("I need more information. What is your preference?"),
		},
	}
	err = taskManager.PauseTaskForInput(task.ID, pauseMessage)
	assert.NoError(t, err)

	isPaused, err := taskManager.IsTaskPaused(task.ID)
	assert.NoError(t, err)
	assert.True(t, isPaused)

	cancelErr := taskManager.CancelTask(task.ID)
	assert.NoError(t, cancelErr)

	task2 := taskManager.CreateTask("test-context-2", types.TaskStateWorking, initialMessage)

	err = taskManager.GetStorage().EnqueueTask(context.Background(), task2, "test-request-id-2")
	assert.NoError(t, err)

	err = taskManager.PauseTaskForInput(task2.ID, pauseMessage)
	assert.NoError(t, err)

	resumeMessage := &types.Message{
		MessageID: "resume-msg",
		Role:      "user",
		Parts: []types.Part{
			types.CreateTextPart("I prefer option A"),
		},
	}
	err = taskManager.ResumeTaskWithInput(task2.ID, resumeMessage)
	assert.NoError(t, err)

	isPaused, err = taskManager.IsTaskPaused(task2.ID)
	assert.NoError(t, err)
	assert.False(t, isPaused)

	retrievedTask, exists := taskManager.GetTask(task2.ID)
	assert.True(t, exists)
	assert.Equal(t, types.TaskStateWorking, retrievedTask.Status.State)
	assert.Len(t, retrievedTask.History, 3)

	assert.Equal(t, "initial-msg", retrievedTask.History[0].MessageID)
	assert.Equal(t, "pause-msg", retrievedTask.History[1].MessageID)
	assert.Equal(t, "resume-msg", retrievedTask.History[2].MessageID)
}
