# MVP 3: CRUD Category & Profile

## User Story

As a user, I want to be able to manage my todo list categories separately from todo items. I also want to manage my profile, with some data viewable by others (public) and some data that is private (sensitive).

Data that SHOWS in UI (public): nickname, profile photo
Data that DOES NOT show in UI (sensitive/private): full name, date of birth, address

## API Endpoints

### Category
| Method | Endpoint | Description | Auth Required? |
|--------|----------|-------------|----------------|
| POST | `/categories` | Create new category | Yes |
| GET | `/categories` | View all categories owned by user | Yes |
| GET | `/categories/:id` | View single category detail | Yes |
| PUT | `/categories/:id` | Update category name | Yes |
| DELETE | `/categories/:id` | Delete category | Yes |

### Profile
| Method | Endpoint | Description | Auth Required? |
|--------|----------|-------------|----------------|
| POST | `/profile` | Create new profile | Yes |
| GET | `/profile` | View profile of logged-in user | Yes |
| PUT | `/profile` | Update profile | Yes |

## Code Explanation (per File)

### `internal/model/category.go`
```go
type Category struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    UserID    uint      `gorm:"index;not null" json:"user_id"`
    Name      string    `gorm:"not null" json:"name"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```
- `UserID` — owner of this category
- `Name` — category name (example: "Work", "Shopping", "Health")

### `internal/model/profile.go`
```go
type Profile struct {
    ID              uint      `gorm:"primaryKey" json:"id"`
    UserID          uint      `gorm:"uniqueIndex;not null" json:"user_id"`
    Nickname        string    `json:"nickname"`                    // SHOWS in UI
    BirthDate       *time.Time `json:"birth_date,omitempty"`        // DOES NOT show in public UI (sensitive)
    Address         string    `json:"address,omitempty"`           // DOES NOT show in public UI (sensitive)
    ProfilePhotoURL string    `json:"profile_photo_url"`            // SHOWS in UI
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}
```
- `Nickname` — nickname, allowed to be displayed in public UI
- `ProfilePhotoURL` — profile photo URL, allowed to be displayed in public UI
- `BirthDate` — date of birth, sensitive data, not displayed in public UI
- `Address` — address, sensitive data, not displayed in public UI

### `internal/repository/category_repository.go`
- `Create(category)` — saves new category
- `GetByID(id, userID)` — finds category by ID and user ID
- `GetAllByUser(userID)` — gets all categories owned by user
- `Update(category)` — updates category name
- `Delete(id, userID)` — deletes category (related todos will become NULL/Uncategorized)

### `internal/repository/profile_repository.go`
- `Create(profile)` — saves new profile
- `GetByUserID(userID)` — finds profile by user ID
- `Update(profile)` — updates profile data

### `internal/service/category_service.go`
- `Create(userID, name)` — creates new category for user
- `GetByID(id, userID)` — gets category detail, verifies ownership
- `GetAll(userID)` — gets all categories owned by user
- `Update(id, userID, name)` — updates category name
- `Delete(id, userID)` — deletes category after verifying ownership

### `internal/service/profile_service.go`
- `Create(userID, nickname, address, birthDate, profilePhotoURL)` — creates new profile
- `GetByUserID(userID)` — gets profile by user ID
- `Update(userID, nickname, address, profilePhotoURL)` — updates profile

### `internal/handler/category_handler.go`
- `Create(c)` — receives JSON `name`, calls service.Create
- `GetByID(c)` — receives `id` from URL param, calls service.GetByID
- `GetAll(c)` — gets all categories owned by user
- `Update(c)` — updates category name
- `Delete(c)` — deletes category

### `internal/handler/profile_handler.go`
- `Create(c)` — receives JSON profile, calls service.Create
- `GetByUserID(c)` — gets profile of logged-in user from context
- `Update(c)` — updates profile data

## Workflow (Flow)

### Managing Categories
```
1. Create category
   → Request: name (example: "Work")
   → Service: create Category struct, save to DB
   → Response: new category with ID

2. View all categories
   → Service: get all Category where user_id = logged-in user
   → Response: category list

3. Delete category
   → Request: category ID
   → Service: verify ownership, delete from DB
   → Todos using this category will have category_id = NULL (Uncategorized)
```

### Managing Profile
```
1. Create profile
   → Request: nickname, address, profile_photo_url
   → Service: create Profile struct, save to DB
   → Response: new profile

2. View profile
   → Service: get Profile where user_id = logged-in user
   → Response: profile (including sensitive data because it's their own)

3. Update profile
   → Request: fields to change
   → Service: find profile by user_id, update fields, save to DB
   → Response: updated profile
```

## Public vs Sensitive Data Separation

| Field | Shows in Public UI? | Reason |
|-------|---------------------|--------|
| Nickname | ✅ Yes | Nickname is safe to display |
| ProfilePhotoURL | ✅ Yes | Profile photo is usually public |
| FullName (in users table) | ❌ No | Sensitive data, only for identity verification |
| BirthDate | ❌ No | Sensitive data (PII) |
| Address | ❌ No | Sensitive data, private location |