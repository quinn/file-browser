# Action and Task Refactoring Summary

## Overview
Refactored the domain model to disambiguate between **Actions** (types of operations) and **Tasks** (queued work items).

## Key Changes

### 1. Domain Model Separation

#### Action (New)
- **File**: `internal/models/action.go`
- **Purpose**: Represents a type of action that can be performed on files/folders
- **Primary Key**: `Code` (string) - e.g., "copy", "move", "delete"
- **Fields**: 
  - Code (PRIMARY KEY, unique identifier, e.g., "copy", "move", "delete")
  - Name (display name)
  - Description
  - Icon (emoji/icon)
  - Enabled (whether the action is currently available)
  - Order (display order in UI)
- **Features**: 
  - Stored in database with CRUD operations
  - Default actions seeded on first run
  - Can be managed via web UI at `/actions/manage`
  - Uses Code as primary key instead of auto-increment ID

#### Task (Renamed from QueuedAction)
- **File**: `internal/models/task.go` (was `action_queue.go`)
- **Purpose**: Represents a queued task for processing on a file/folder
- **Fields**:
  - ID (auto-increment primary key)
  - Path, Name, IsDir (target file/folder info)
  - ActionCode (FOREIGN KEY referencing Action.Code)
  - Action (GORM association/preload field)
  - Status (pending, processing, completed, failed)
  - Metadata, Error
- **Foreign Key**: `ActionCode` → `actions.code` (establishes referential integrity)

### 2. Database Layer Updates

**File**: `internal/repo/db/db.go`

**Action CRUD Methods Added**:
- `GetAllActions()` - Retrieve all actions
- `GetEnabledActions()` - Get only enabled actions
- `GetActionByCode(code)` - Get action by code (primary key)
- `CreateAction(action)` - Create new action
- `UpdateAction(action)` - Update existing action
- `DeleteAction(code)` - Delete action by code (soft delete)

**Task Methods (Renamed)**:
- `EnqueueTask()` - (was EnqueueAction)
- `GetPendingTasks()` - (was GetPendingActions)
- `UpdateTaskStatus()` - (was UpdateActionStatus)
- `GetAllTasks()` - (was GetAllActions)
- `GetTaskForPath()` - (was GetActionForPath)
- `GetTasksPaginated()` - (was GetActionsPaginated)

**Migration**: 
- Auto-migrates both `Action` and `Task` tables
- Seeds default actions (copy, move, delete, archive, rename) on first run

### 3. Server Routes and Handlers

**File**: `internal/server/server.go`

**Task Routes** (renamed from action routes):
- `GET /tasks` - View queued tasks page
- `POST /api/tasks/enqueue` - Enqueue a new task

**Action Management Routes** (new):
- `GET /actions/manage` - Action management UI
- `POST /api/actions` - Create action
- `PUT /api/actions/:code` - Update action (identified by code)
- `DELETE /api/actions/:code` - Delete action (identified by code)
- `POST /api/actions/:code/toggle` - Toggle action enabled/disabled (identified by code)

**File**: `internal/server/actions.go`

**Handlers Updated**:
- `enqueueTaskHandler()` - (was enqueueActionHandler)
- `tasksPageHandler()` - (was actionsPageHandler)

**New Handlers**:
- `actionsManagementPageHandler()` - Renders action management UI
- `createActionHandler()` - Creates new action
- `updateActionHandler()` - Updates existing action
- `deleteActionHandler()` - Deletes action
- `toggleActionHandler()` - Toggles action enabled state

### 4. View Components and Pages

**Pages**:
- `internal/views/pages/actions.go` → Renamed functions to use "Tasks"
  - `Tasks()` - (was Actions)
  - `tasksNav()`, `tasksTable()`, `taskRow()` - All renamed
- `internal/views/pages/actions_management.go` - **NEW** - CRUD UI for actions

**Components**:
- `internal/views/components/action_status.go` → Renamed to task status
  - `TaskStatusBadge()` - (was ActionStatusBadge)
- `internal/views/components/action_row.go` - **NEW** - Action row component for management UI
- `internal/views/components/filelist.go` - Updated to use Task instead of Action

**API Changes in Forms**:
- Form field `action` renamed to `action_code`
- API endpoint `/api/actions/enqueue` → `/api/tasks/enqueue`

### 5. Model Updates

**File**: `internal/models/file_entry.go`
- Field `Action *QueuedAction` → `Task *Task`

**File**: `internal/repo/files.go`
- Updated to use `GetTaskForPath()` and set `fileEntry.Task`

## URLs

### Task Management (Queue)
- **View Tasks**: `/tasks`
- **Filter by status**: `/tasks?status=pending|processing|completed|failed`

### Action Management (CRUD)
- **Manage Actions**: `/actions/manage`

## API Endpoints

### Tasks
- `POST /api/tasks/enqueue` - Enqueue a task
  - Form fields: `path`, `name`, `is_dir`, `action_code`

### Actions
- `POST /api/actions` - Create action
- `PUT /api/actions/:code` - Update action (code is PK, cannot be changed)
- `DELETE /api/actions/:code` - Delete action
- `POST /api/actions/:code/toggle` - Toggle enabled

## Benefits

1. **Clear Domain Separation**: Actions are configuration, Tasks are work items
2. **Manageable Actions**: Actions can now be added/edited/removed via UI
3. **Better Naming**: "Task" is clearer than "QueuedAction" for work items
4. **Extensible**: Easy to add new action types without code changes
5. **Database-Driven**: Actions stored in database, not hardcoded
6. **Semantic Primary Key**: Using `code` as PK makes URLs and APIs more readable (`/api/actions/copy` vs `/api/actions/1`)
7. **Referential Integrity**: Foreign key constraint ensures tasks always reference valid actions
8. **Self-Documenting Data**: Task records directly show which action type ("copy", "move") without joins

## Database Schema

### `actions` table
- **code** (PRIMARY KEY, string), created_at, updated_at, deleted_at
- name, description, icon
- enabled (boolean), order (int)

### `tasks` table (was `queued_actions`)
- **id** (PRIMARY KEY, auto-increment), created_at, updated_at, deleted_at
- path, name, is_dir
- **action_code** (FOREIGN KEY → actions.code, indexed)
- status, metadata, error

**Foreign Key Constraint**: `tasks.action_code` REFERENCES `actions.code`
- Ensures tasks can only reference valid actions
- Database enforces referential integrity

## Testing Recommendations

1. Test action CRUD operations at `/actions/manage`
2. Test task enqueueing from file browser
3. Verify default actions are seeded correctly
4. Test task status filtering
5. Verify disabled actions don't appear in dropdowns (if implemented)
