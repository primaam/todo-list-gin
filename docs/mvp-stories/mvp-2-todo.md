# MVP 2: CRUD To-Do List

## User Story

As a logged-in user, I want to be able to create, read, update, and delete my todo list items. I also want to be able to mark todos as completed or not completed.

If I create a todo without selecting a category, it will automatically go to the "Uncategorized" list (without category).

## API Endpoints

| Method | Endpoint | Description | Auth Required? |
|--------|----------|-------------|----------------|
| POST | `/todos` | Create new todo | Yes |
| GET | `/todos` | View all todos owned by user | Yes |
| GET | `/todos/:id` | View single todo detail | Yes |
| PUT | `/todos/:id` | Update todo | Yes |
| DELETE | `/todos/:id` | Delete todo | Yes |

## Code Explanation (per File)

### `internal/model/todo.go`
```go
type Todo struct {
    ID           uint      `gorm:"primaryKey" json:"id"`
    UserID       uint      `gorm:"index;not null" json:"user_id"`
    CategoryID   *uint     `gorm:"index" json:"category_id"`  // pointer = nullable (can be NULL)
    Title        string    `gorm:"not null" json:"title"`
    Description  string    `gorm:"type:text" json:"description"`
    IsCompleted  bool      `gorm:"default:false" json:"is_completed"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
```
- `UserID` — owner of this todo (cannot access other people's todos)
- `CategoryID` — `*uint` means can be NULL. If NULL, todo goes to "Uncategorized"
- `Title` — todo title, required
- `Description` — full description, `text` type in database
- `IsCompleted` — completed/not completed status, default false

### `internal/repository/todo_repository.go`
- `Create(todo)` — saves new todo to database
- `GetByID(id, userID)` — finds todo by ID **and** user ID (ensures self access)
- `GetAllByUser(userID)` — gets all todos owned by user, with `Preload("Category")` to load category data
- `Update(todo)` — updates todo data
- `Delete(id, userID)` — deletes todo by ID and user ID

### `internal/service/todo_service.go`
- `Create(userID, title, description, categoryID)` — verifies category ownership if given, creates new todo
- `GetByID(id, userID)` — gets todo detail, ensures it belongs to logged-in user
- `GetAll(userID)` — gets all todos owned by user
- `Update(id, userID, title, description, isCompleted, categoryID)` — updates all todo fields
- `Delete(id, userID)` — deletes todo after verifying ownership

### `internal/handler/todo_handler.go`
- `Create(c)` — receives JSON `title`, `description`, `category_id`, calls service.Create
- `GetByID(c)` — receives `id` from URL param, calls service.GetByID
- `GetAll(c)` — gets all todos owned by user from context
- `Update(c)` — receives `id` from URL param + JSON body, calls service.Update
- `Delete(c)` — receives `id` from URL param, calls service.Delete

## Workflow (Flow)

```
1. Create new todo
   → Request: title, description, category_id (optional)
   → Service: if category_id exists, verify ownership; create Todo struct; save to DB
   → Response: new todo with ID

2. View all todos
   → Service: get all todos with Preload("Category") so category name appears
   → Response: complete todo list with categories

3. View todo detail
   → Request: todo ID
   → Service: find todo by ID + user_id; ensure it belongs to logged-in user
   → Response: complete todo detail

4. Update todo
   → Request: todo ID + fields to change (title, description, is_completed, category_id)
   → Service: find todo, verify ownership, update fields, save to DB
   → Response: updated todo

5. Delete todo
   → Request: todo ID
   → Service: verify ownership, delete from DB
   → Response: deletion confirmation message

## Note: Uncategorized

If `category_id` is NULL (not sent or null), the todo is not linked to any category.
On the frontend/UI side, this todo will be displayed as "Uncategorized".