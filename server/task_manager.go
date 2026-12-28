package server

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	uuid "github.com/google/uuid"
	zap "go.uber.org/zap"

	serverConfig "github.com/inference-gateway/adk/server/config"
	types "github.com/inference-gateway/adk/types"
)

// TaskManager defines task lifecycle management
type TaskManager interface {
	// CreateTask creates a new task and stores it
	CreateTask(contextID string, state types.TaskState, message *types.Message) *types.Task

	// CreateTaskWithHistory creates a new task with existing conversation history
	CreateTaskWithHistory(contextID string, state types.TaskState, message *types.Message, history []types.Message) *types.Task

	// UpdateState updates a task's state
	UpdateState(taskID string, state types.TaskState) error

	// UpdateTask updates a complete task (including history, state, and message)
	UpdateTask(task *types.Task) error

	// UpdateError updates a task to failed state with an error message
	UpdateError(taskID string, message *types.Message) error

	// GetTask retrieves a task by ID
	GetTask(taskID string) (*types.Task, bool)

	// ListTasks retrieves a list of tasks based on the provided parameters
	ListTasks(params types.ListTasksRequest) (*types.ListTasksResponse, error)

	// CancelTask cancels a task
	CancelTask(taskID string) error

	// CleanupCompletedTasks removes old completed tasks from memory
	CleanupCompletedTasks()

	// PollTaskStatus periodically checks the status of a task until it reaches a terminal or interrupted (input-required or auth-required) state, or the timeout elapses
	PollTaskStatus(taskID string, interval time.Duration, timeout time.Duration) (*types.Task, error)

	// GetConversationHistory retrieves conversation history for a context ID
	GetConversationHistory(contextID string) []types.Message

	// UpdateConversationHistory updates conversation history for a context ID
	UpdateConversationHistory(contextID string, messages []types.Message)

	// SetTaskPushNotificationConfig sets push notification configuration for a task
	SetTaskPushNotificationConfig(config types.TaskPushNotificationConfig) (*types.TaskPushNotificationConfig, error)

	// GetTaskPushNotificationConfig gets push notification configuration for a task
	GetTaskPushNotificationConfig(params types.GetTaskPushNotificationConfigRequest) (*types.TaskPushNotificationConfig, error)

	// ListTaskPushNotificationConfigs lists all push notification configurations for a task
	ListTaskPushNotificationConfigs(params types.ListTaskPushNotificationConfigsRequest) ([]types.TaskPushNotificationConfig, error)

	// DeleteTaskPushNotificationConfig deletes a push notification configuration
	DeleteTaskPushNotificationConfig(params types.DeleteTaskPushNotificationConfigRequest) error

	// PauseTaskForInput pauses a task waiting for additional input from the client
	PauseTaskForInput(taskID string, message *types.Message) error

	// ResumeTaskWithInput resumes a paused task with new input from the client
	ResumeTaskWithInput(taskID string, message *types.Message) error

	// IsTaskPaused checks if a task is currently paused (in input-required state)
	IsTaskPaused(taskID string) (bool, error)

	// SetRetentionConfig sets the task retention configuration and starts automatic cleanup
	SetRetentionConfig(retentionConfig serverConfig.TaskRetentionConfig)

	// StopCleanup stops the automatic cleanup process
	StopCleanup()
}

// DefaultTaskManager implements the TaskManager interface
type DefaultTaskManager struct {
	logger                    *zap.Logger
	storage                   Storage
	pushNotificationConfigs   map[string]map[string]*types.TaskPushNotificationConfig
	notificationSender        PushNotificationSender
	pushNotificationConfigsMu sync.RWMutex
	cleanupTicker             *time.Ticker
	stopCleanup               chan struct{}
	cleanupMu                 sync.Mutex
	runningTasks              map[string]context.CancelFunc
	runningTasksMu            sync.RWMutex
}

// NewDefaultTaskManager creates a new default task manager
func NewDefaultTaskManager(logger *zap.Logger) *DefaultTaskManager {
	return &DefaultTaskManager{
		logger:                  logger,
		storage:                 NewInMemoryStorage(logger, 0),
		pushNotificationConfigs: make(map[string]map[string]*types.TaskPushNotificationConfig),
		notificationSender:      nil,
		runningTasks:            make(map[string]context.CancelFunc),
	}
}

// NewDefaultTaskManagerWithStorage creates a new default task manager with custom storage
func NewDefaultTaskManagerWithStorage(logger *zap.Logger, storage Storage) *DefaultTaskManager {
	return &DefaultTaskManager{
		logger:                  logger,
		storage:                 storage,
		pushNotificationConfigs: make(map[string]map[string]*types.TaskPushNotificationConfig),
		notificationSender:      nil,
		runningTasks:            make(map[string]context.CancelFunc),
	}
}

// NewDefaultTaskManagerWithNotifications creates a new default task manager with push notification support
func NewDefaultTaskManagerWithNotifications(logger *zap.Logger, notificationSender PushNotificationSender) *DefaultTaskManager {
	return &DefaultTaskManager{
		logger:                  logger,
		storage:                 NewInMemoryStorage(logger, 0),
		pushNotificationConfigs: make(map[string]map[string]*types.TaskPushNotificationConfig),
		notificationSender:      notificationSender,
		runningTasks:            make(map[string]context.CancelFunc),
	}
}

// SetNotificationSender sets the push notification sender
func (tm *DefaultTaskManager) SetNotificationSender(sender PushNotificationSender) {
	tm.notificationSender = sender
}

// GetStorage returns the storage interface used by this task manager
func (tm *DefaultTaskManager) GetStorage() Storage {
	return tm.storage
}

// RegisterTaskCancelFunc registers a cancel function for a running task
func (tm *DefaultTaskManager) RegisterTaskCancelFunc(taskID string, cancelFunc context.CancelFunc) {
	tm.runningTasksMu.Lock()
	defer tm.runningTasksMu.Unlock()
	tm.runningTasks[taskID] = cancelFunc
	tm.logger.Debug("registered cancel function for task", zap.String("task_id", taskID))
}

// UnregisterTaskCancelFunc removes the cancel function for a completed task
func (tm *DefaultTaskManager) UnregisterTaskCancelFunc(taskID string) {
	tm.runningTasksMu.Lock()
	defer tm.runningTasksMu.Unlock()
	delete(tm.runningTasks, taskID)
	tm.logger.Debug("unregistered cancel function for task", zap.String("task_id", taskID))
}

// CreateTask creates a new task with message history managed within the task
func (tm *DefaultTaskManager) CreateTask(contextID string, state types.TaskState, message *types.Message) *types.Task {
	var history []types.Message

	if message != nil {
		history = append(history, *message)
	}

	now := time.Now().UTC()
	task := &types.Task{
		ID: uuid.New().String(),
		Status: types.TaskStatus{
			State:     state,
			Message:   message,
			Timestamp: &now,
		},
		ContextID: &contextID,
		History:   history,
	}

	if state.IsTerminal() {
		if err := tm.storage.StoreDeadLetterTask(task); err != nil {
			tm.logger.Error("failed to store task in dead letter queue", zap.Error(err))
		}
	} else if err := tm.storage.CreateActiveTask(task); err != nil {
		tm.logger.Error("failed to store created task", zap.Error(err))
	}

	tm.logger.Debug("task created and stored",
		zap.String("task_id", task.ID),
		zap.String("context_id", contextID),
		zap.String("state", string(state)),
		zap.Int("history_count", len(history)))

	return task
}

// CreateTaskWithHistory creates a new task with existing conversation history
func (tm *DefaultTaskManager) CreateTaskWithHistory(contextID string, state types.TaskState, message *types.Message, history []types.Message) *types.Task {
	taskHistory := make([]types.Message, len(history))
	copy(taskHistory, history)

	if message != nil {
		taskHistory = append(taskHistory, *message)
	}

	now := time.Now().UTC()
	task := &types.Task{
		ID: uuid.New().String(),
		Status: types.TaskStatus{
			State:     state,
			Message:   message,
			Timestamp: &now,
		},
		ContextID: &contextID,
		History:   taskHistory,
	}

	if state.IsTerminal() {
		if err := tm.storage.StoreDeadLetterTask(task); err != nil {
			tm.logger.Error("failed to store task in dead letter queue", zap.Error(err))
		}
	} else if err := tm.storage.CreateActiveTask(task); err != nil {
		tm.logger.Error("failed to store created task", zap.Error(err))
	}

	tm.logger.Debug("task created with history and stored",
		zap.String("task_id", task.ID),
		zap.String("context_id", contextID),
		zap.String("state", string(state)),
		zap.Int("history_count", len(taskHistory)))

	return task
}

// UpdateState updates a task's state
func (tm *DefaultTaskManager) UpdateState(taskID string, state types.TaskState) error {
	task, err := tm.storage.GetActiveTask(taskID)
	if err != nil {
		contexts := tm.storage.GetContexts()
		var found bool
		for _, contextID := range contexts {
			tasks, err := tm.storage.ListTasksByContext(contextID, TaskFilter{})
			if err != nil {
				continue
			}
			for _, deadTask := range tasks {
				if deadTask.ID == taskID {
					task = deadTask
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		if !found {
			return NewTaskNotFoundError(taskID)
		}
	}

	task.Status.State = state
	now := time.Now().UTC()
	task.Status.Timestamp = &now

	if state.IsTerminal() {
		tm.UnregisterTaskCancelFunc(taskID)

		err := tm.storage.StoreDeadLetterTask(task)
		if err != nil {
			tm.logger.Error("failed to store task in dead letter queue", zap.Error(err))
			return err
		}
	} else {
		err := tm.storage.UpdateActiveTask(task)
		if err != nil {
			tm.logger.Error("failed to update active task", zap.Error(err))
			return err
		}
	}

	tm.logger.Debug("task state updated",
		zap.String("task_id", taskID),
		zap.Stringp("context_id", task.ContextID),
		zap.String("state", string(state)))

	if tm.notificationSender != nil {
		go tm.sendPushNotifications(taskID, task)
	}

	return nil
}

// UpdateTask updates a complete task (including history, state, and message)
func (tm *DefaultTaskManager) UpdateTask(task *types.Task) error {
	if task == nil {
		return fmt.Errorf("task cannot be nil")
	}

	now := time.Now().UTC()
	task.Status.Timestamp = &now

	if task.Status.State.IsTerminal() {
		tm.UnregisterTaskCancelFunc(task.ID)

		err := tm.storage.StoreDeadLetterTask(task)
		if err != nil {
			tm.logger.Error("failed to store task in dead letter queue", zap.Error(err))
			return err
		}
	} else {
		err := tm.storage.UpdateActiveTask(task)
		if err != nil {
			tm.logger.Error("failed to update active task", zap.Error(err))
			return err
		}
	}

	tm.logger.Debug("task updated completely",
		zap.String("task_id", task.ID),
		zap.Stringp("context_id", task.ContextID),
		zap.String("state", string(task.Status.State)),
		zap.Int("history_count", len(task.History)))

	if tm.notificationSender != nil {
		go tm.sendPushNotifications(task.ID, task)
	}

	return nil
}

// UpdateError updates a task to failed state with an error message
func (tm *DefaultTaskManager) UpdateError(taskID string, message *types.Message) error {
	task, exists := tm.GetTask(taskID)
	if !exists {
		return NewTaskNotFoundError(taskID)
	}

	task.Status.State = types.TaskStateFailed
	task.Status.Message = message
	now := time.Now().UTC()
	task.Status.Timestamp = &now

	tm.UnregisterTaskCancelFunc(taskID)

	err := tm.storage.StoreDeadLetterTask(task)
	if err != nil {
		tm.logger.Error("failed to store failed task in dead letter queue", zap.Error(err))
		return err
	}
	tm.logger.Debug("task error updated",
		zap.String("task_id", taskID),
		zap.Stringp("context_id", task.ContextID),
		zap.String("state", string(types.TaskStateFailed)),
		zap.Int("history_count", len(task.History)))

	if tm.notificationSender != nil {
		go tm.sendPushNotifications(taskID, task)
	}

	return nil
}

// sendPushNotifications sends push notifications for a task update
func (tm *DefaultTaskManager) sendPushNotifications(taskID string, task *types.Task) {
	configs, err := tm.ListTaskPushNotificationConfigs(types.ListTaskPushNotificationConfigsRequest{
		TaskID: taskID,
	})
	if err != nil {
		tm.logger.Error("failed to retrieve push notification configs",
			zap.String("task_id", taskID),
			zap.Error(err))
		return
	}

	if len(configs) == 0 {
		tm.logger.Debug("no push notification configs found for task",
			zap.String("task_id", taskID))
		return
	}

	ctx := context.Background()
	for _, config := range configs {
		if err := tm.notificationSender.SendTaskUpdate(ctx, config, task); err != nil {
			tm.logger.Error("failed to send push notification",
				zap.String("task_id", taskID),
				zap.String("webhook_url", loggableURL(config.URL)),
				zap.Error(err))
		} else {
			tm.logger.Debug("push notification sent successfully",
				zap.String("task_id", taskID),
				zap.String("webhook_url", loggableURL(config.URL)),
				zap.String("state", string(task.Status.State)))
		}
	}
}

// GetTask retrieves a task by ID
func (tm *DefaultTaskManager) GetTask(taskID string) (*types.Task, bool) {
	task, err := tm.storage.GetActiveTask(taskID)
	if err == nil {
		return task, true
	}

	task, found := tm.storage.GetTask(taskID)
	if found {
		return task, true
	}

	return nil, false
}

// ListTasks retrieves a page of tasks. PageToken is the opaque offset of the page;
// NextPageToken is set on the response while more tasks remain.
func (tm *DefaultTaskManager) ListTasks(params types.ListTasksRequest) (*types.ListTasksResponse, error) {
	offset, err := parsePageToken(params.PageToken)
	if err != nil {
		return nil, err
	}

	filter := TaskFilter{
		State:     params.Status,
		ContextID: params.ContextID,
		Limit:     derefInt(params.PageSize),
		Offset:    offset,
	}

	if filter.Limit <= 0 {
		filter.Limit = 50
	} else if filter.Limit > 100 {
		filter.Limit = 100
	}

	allTasks, err := tm.storage.ListTasks(filter)
	if err != nil {
		tm.logger.Error("failed to list tasks", zap.Error(err))
		return nil, err
	}

	totalFilter := filter
	totalFilter.Limit = 0
	totalFilter.Offset = 0
	totalTasks, err := tm.storage.ListTasks(totalFilter)
	if err != nil {
		tm.logger.Error("failed to count total tasks", zap.Error(err))
		return nil, err
	}

	resultTasks := make([]types.Task, 0, len(allTasks))
	for _, taskPtr := range allTasks {
		resultTasks = append(resultTasks, taskPtr.WithHistoryLength(params.HistoryLength))
	}

	result := &types.ListTasksResponse{
		Tasks:     resultTasks,
		TotalSize: len(totalTasks),
		PageSize:  filter.Limit,
	}
	if next := filter.Offset + len(resultTasks); next < len(totalTasks) {
		result.NextPageToken = strconv.Itoa(next)
	}

	tm.logger.Debug("listed tasks",
		zap.Int("total_count", len(totalTasks)),
		zap.Int("returned_count", len(resultTasks)),
		zap.Int("offset", filter.Offset),
		zap.Int("limit", filter.Limit))

	return result, nil
}

// CancelTask cancels a task
func (tm *DefaultTaskManager) CancelTask(taskID string) error {
	task, exists := tm.GetTask(taskID)
	if !exists {
		return NewTaskNotFoundError(taskID)
	}

	if !isTaskCancelable(task.Status.State) {
		return NewTaskNotCancelableError(taskID, task.Status.State)
	}

	tm.runningTasksMu.RLock()
	cancelFunc, isRunning := tm.runningTasks[taskID]
	tm.runningTasksMu.RUnlock()

	if isRunning {
		tm.logger.Info("canceling running task execution", zap.String("task_id", taskID))
		cancelFunc()
		tm.UnregisterTaskCancelFunc(taskID)
	}

	task.Status.State = types.TaskStateCanceled
	now := time.Now().UTC()
	task.Status.Timestamp = &now

	err := tm.storage.StoreDeadLetterTask(task)
	if err != nil {
		tm.logger.Error("failed to store canceled task in dead letter queue", zap.Error(err))
		return err
	}

	tm.logger.Info("task canceled", zap.String("task_id", taskID))

	if tm.notificationSender != nil {
		go tm.sendPushNotifications(taskID, task)
	}

	return nil
}

// isTaskCancelable reports whether a task in this state can still be canceled;
// an unrecognized state is not cancelable.
func isTaskCancelable(state types.TaskState) bool {
	if state.IsTerminal() {
		return false
	}
	switch state {
	case types.TaskStateSubmitted, types.TaskStateWorking, types.TaskStateUnspecified:
		return true
	}
	return state.IsInterrupted()
}

// CleanupCompletedTasks removes old completed tasks from memory
func (tm *DefaultTaskManager) CleanupCompletedTasks() {
	removedCount := tm.storage.CleanupCompletedTasks()
	if removedCount > 0 {
		tm.logger.Info("cleaned up completed tasks", zap.Int("count", removedCount))
	}
}

// PollTaskStatus periodically checks the status of a task until it reaches a terminal or interrupted (input-required or auth-required) state, or the timeout elapses
func (tm *DefaultTaskManager) PollTaskStatus(taskID string, interval time.Duration, timeout time.Duration) (*types.Task, error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	timeoutTimer := time.NewTimer(timeout)
	defer timeoutTimer.Stop()

	for {
		select {
		case <-ticker.C:
			task, exists := tm.GetTask(taskID)
			if !exists {
				return nil, NewTaskNotFoundError(taskID)
			}

			if isTerminalOrInterrupted(task.Status.State) {
				return task, nil
			}

		case <-timeoutTimer.C:
			return nil, fmt.Errorf("polling timed out for task %s", taskID)
		}
	}
}

// GetConversationHistory retrieves conversation history for a context ID
func (tm *DefaultTaskManager) GetConversationHistory(contextID string) []types.Message {
	var allMessages []types.Message

	tm.logger.Debug("getting conversation history from task-based storage",
		zap.String("context_id", contextID))

	filter := TaskFilter{
		ContextID: &contextID,
		SortBy:    TaskSortFieldCreatedAt,
		SortOrder: SortOrderDesc,
	}

	existingTasks, err := tm.storage.ListTasksByContext(contextID, filter)
	if err == nil && len(existingTasks) > 0 {
		allMessages = make([]types.Message, len(existingTasks[0].History))
		copy(allMessages, existingTasks[0].History)
	} else {
		allTasks, err := tm.storage.ListTasks(filter)
		if err == nil {
			for _, task := range allTasks {
				if task.GetContextID() == contextID {
					allMessages = make([]types.Message, len(task.History))
					copy(allMessages, task.History)
					break
				}
			}
		}
	}

	return allMessages
}

// UpdateConversationHistory updates conversation history for a context ID
func (tm *DefaultTaskManager) UpdateConversationHistory(contextID string, messages []types.Message) {
	tm.logger.Debug("updating conversation history in task-based storage",
		zap.String("context_id", contextID),
		zap.Int("message_count", len(messages)))

	historyCopy := make([]types.Message, len(messages))
	copy(historyCopy, messages)

	now := time.Now().UTC()
	task := &types.Task{
		ID: uuid.New().String(),
		Status: types.TaskStatus{
			State:     types.TaskStateCompleted,
			Message:   nil,
			Timestamp: &now,
		},
		ContextID: &contextID,
		History:   historyCopy,
	}

	err := tm.storage.StoreDeadLetterTask(task)
	if err != nil {
		tm.logger.Error("failed to store conversation history task", zap.Error(err))
	}
}

// SetTaskPushNotificationConfig sets push notification configuration for a task
func (tm *DefaultTaskManager) SetTaskPushNotificationConfig(config types.TaskPushNotificationConfig) (*types.TaskPushNotificationConfig, error) {
	tm.pushNotificationConfigsMu.Lock()
	defer tm.pushNotificationConfigsMu.Unlock()

	taskID := derefString(config.TaskID)
	if _, ok := tm.pushNotificationConfigs[taskID]; !ok {
		tm.pushNotificationConfigs[taskID] = make(map[string]*types.TaskPushNotificationConfig)
	}

	configID := config.ID
	if configID == nil || *configID == "" {
		id := uuid.New().String()
		config.ID = &id
		configID = &id
	}

	tm.pushNotificationConfigs[taskID][*configID] = &config

	tm.logger.Debug("push notification config set",
		zap.String("task_id", taskID),
		zap.String("config_id", *configID))

	return &config, nil
}

// GetTaskPushNotificationConfig gets push notification configuration for a task
func (tm *DefaultTaskManager) GetTaskPushNotificationConfig(params types.GetTaskPushNotificationConfigRequest) (*types.TaskPushNotificationConfig, error) {
	tm.pushNotificationConfigsMu.RLock()
	defer tm.pushNotificationConfigsMu.RUnlock()

	taskID := params.TaskID
	configs, ok := tm.pushNotificationConfigs[taskID]
	if !ok {
		return nil, fmt.Errorf("no push notification configs found for task %s", taskID)
	}
	if config, ok := configs[params.ID]; ok {
		return config, nil
	}
	for _, config := range configs {
		return config, nil
	}

	return nil, fmt.Errorf("no push notification configs found for task %s", taskID)
}

// ListTaskPushNotificationConfigs lists all push notification configurations for a task
func (tm *DefaultTaskManager) ListTaskPushNotificationConfigs(params types.ListTaskPushNotificationConfigsRequest) ([]types.TaskPushNotificationConfig, error) {
	tm.pushNotificationConfigsMu.RLock()
	defer tm.pushNotificationConfigsMu.RUnlock()

	taskID := params.TaskID
	if configs, ok := tm.pushNotificationConfigs[taskID]; ok {
		var result []types.TaskPushNotificationConfig
		for _, config := range configs {
			result = append(result, *config)
		}
		return result, nil
	}

	return []types.TaskPushNotificationConfig{}, nil
}

// DeleteTaskPushNotificationConfig deletes a push notification configuration; deleting an absent
// config succeeds, keeping delete idempotent.
func (tm *DefaultTaskManager) DeleteTaskPushNotificationConfig(params types.DeleteTaskPushNotificationConfigRequest) error {
	tm.pushNotificationConfigsMu.Lock()
	defer tm.pushNotificationConfigsMu.Unlock()

	taskID := params.TaskID
	if configs, ok := tm.pushNotificationConfigs[taskID]; ok {
		for configID := range configs {
			if params.ID != "" && configID != params.ID {
				continue
			}
			delete(configs, configID)
			tm.logger.Info("push notification config deleted",
				zap.String("task_id", taskID),
				zap.String("config_id", configID))
			return nil
		}
	}

	tm.logger.Debug("push notification config already absent", zap.String("task_id", taskID), zap.String("config_id", params.ID))
	return nil
}

// derefString returns the pointed-to string, or "" when p is nil.
func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// TaskNotFoundError represents an error when a task is not found
type TaskNotFoundError struct {
	TaskID string
}

func (e *TaskNotFoundError) Error() string {
	return "task not found: " + e.TaskID
}

// NewTaskNotFoundError creates a new TaskNotFoundError
func NewTaskNotFoundError(taskID string) error {
	return &TaskNotFoundError{TaskID: taskID}
}

// TaskNotCancelableError represents an error when a task cannot be canceled due to its current state
type TaskNotCancelableError struct {
	TaskID string
	State  types.TaskState
}

func (e *TaskNotCancelableError) Error() string {
	return fmt.Sprintf("task %s cannot be canceled: current state is %s", e.TaskID, e.State)
}

// NewTaskNotCancelableError creates a new TaskNotCancelableError
func NewTaskNotCancelableError(taskID string, state types.TaskState) error {
	return &TaskNotCancelableError{TaskID: taskID, State: state}
}

// PauseTaskForInput pauses a task waiting for additional input from the client
func (tm *DefaultTaskManager) PauseTaskForInput(taskID string, message *types.Message) error {
	task, exists := tm.GetTask(taskID)
	if !exists {
		return NewTaskNotFoundError(taskID)
	}

	task.Status.State = types.TaskStateInputRequired
	task.Status.Message = message
	now := time.Now().UTC()
	task.Status.Timestamp = &now

	if message != nil {
		task.History = append(task.History, *message)
		tm.UpdateConversationHistory(task.GetContextID(), task.History)
	}

	err := tm.storage.UpdateActiveTask(task)
	if err != nil {
		tm.logger.Error("failed to update paused task in storage", zap.Error(err))
		return err
	}

	tm.logger.Info("task paused for input",
		zap.String("task_id", taskID),
		zap.Stringp("context_id", task.ContextID))

	if tm.notificationSender != nil {
		go tm.sendPushNotifications(taskID, task)
	}

	return nil
}

// ResumeTaskWithInput resumes a paused task with new input from the client
func (tm *DefaultTaskManager) ResumeTaskWithInput(taskID string, message *types.Message) error {
	task, exists := tm.GetTask(taskID)
	if !exists {
		return NewTaskNotFoundError(taskID)
	}

	if task.Status.State == types.TaskStateCompleted {
		return fmt.Errorf("task %s is already completed and cannot be resumed, current state: %s", taskID, task.Status.State)
	}

	task.Status.State = types.TaskStateWorking
	task.Status.Message = message
	now := time.Now().UTC()
	task.Status.Timestamp = &now

	if message != nil {
		task.History = append(task.History, *message)
		tm.UpdateConversationHistory(task.GetContextID(), task.History)
	}

	err := tm.storage.UpdateActiveTask(task)
	if err != nil {
		tm.logger.Error("failed to update resumed task in storage", zap.Error(err))
		return err
	}

	tm.logger.Info("task resumed with input",
		zap.String("task_id", taskID),
		zap.Stringp("context_id", task.ContextID))

	if tm.notificationSender != nil {
		go tm.sendPushNotifications(taskID, task)
	}

	return nil
}

// IsTaskPaused checks if a task is currently paused (in input-required state)
func (tm *DefaultTaskManager) IsTaskPaused(taskID string) (bool, error) {
	task, exists := tm.GetTask(taskID)
	if !exists {
		return false, NewTaskNotFoundError(taskID)
	}

	return task.Status.State == types.TaskStateInputRequired, nil
}

// SetRetentionConfig sets the task retention configuration and starts automatic cleanup
func (tm *DefaultTaskManager) SetRetentionConfig(retentionConfig serverConfig.TaskRetentionConfig) {
	tm.cleanupMu.Lock()
	defer tm.cleanupMu.Unlock()

	// Stop existing cleanup if running
	tm.stopCleanupLocked()

	// Start automatic cleanup if interval is configured
	if retentionConfig.CleanupInterval > 0 {
		stop := make(chan struct{})
		ticker := time.NewTicker(retentionConfig.CleanupInterval)
		tm.stopCleanup = stop
		tm.cleanupTicker = ticker

		go func() {
			for {
				select {
				case <-ticker.C:
					tm.cleanupWithRetention(retentionConfig)
				case <-stop:
					return
				}
			}
		}()

		tm.logger.Info("started automatic task retention cleanup",
			zap.Int("max_completed_tasks", retentionConfig.MaxCompletedTasks),
			zap.Int("max_failed_tasks", retentionConfig.MaxFailedTasks),
			zap.Duration("cleanup_interval", retentionConfig.CleanupInterval))
	}
}

// StopCleanup stops the automatic cleanup process
func (tm *DefaultTaskManager) StopCleanup() {
	tm.cleanupMu.Lock()
	defer tm.cleanupMu.Unlock()
	tm.stopCleanupLocked()
}

// stopCleanupLocked stops the automatic cleanup process, the caller must hold cleanupMu
func (tm *DefaultTaskManager) stopCleanupLocked() {
	if tm.cleanupTicker != nil {
		tm.cleanupTicker.Stop()
		tm.cleanupTicker = nil
	}

	if tm.stopCleanup != nil {
		close(tm.stopCleanup)
		tm.stopCleanup = nil
	}
}

// cleanupWithRetention removes tasks based on retention configuration
func (tm *DefaultTaskManager) cleanupWithRetention(retentionConfig serverConfig.TaskRetentionConfig) {
	if retentionConfig.MaxCompletedTasks <= 0 && retentionConfig.MaxFailedTasks <= 0 {
		return // No retention limits configured
	}

	removedCount := tm.storage.CleanupTasksWithRetention(
		retentionConfig.MaxCompletedTasks,
		retentionConfig.MaxFailedTasks,
	)

	if removedCount > 0 {
		tm.logger.Info("cleaned up tasks based on retention policy",
			zap.Int("removed_count", removedCount),
			zap.Int("max_completed_tasks", retentionConfig.MaxCompletedTasks),
			zap.Int("max_failed_tasks", retentionConfig.MaxFailedTasks))
	}
}

// parsePageToken decodes the offset carried by a ListTasks page token; an empty token is the first page.
func parsePageToken(token *string) (int, error) {
	if token == nil || *token == "" {
		return 0, nil
	}
	offset, err := strconv.Atoi(*token)
	if err != nil || offset < 0 {
		return 0, fmt.Errorf("invalid page token %q", *token)
	}
	return offset, nil
}

func derefInt(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}
