package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/legend/subsonic-go/internal/auth"
	"github.com/legend/subsonic-go/internal/coreapi/response"
	"github.com/legend/subsonic-go/internal/ids"
	"github.com/legend/subsonic-go/internal/repo"
)

type mockUserGetter struct {
	users []repo.User
}

func (m *mockUserGetter) GetByID(ctx context.Context, id int64) (*repo.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return &u, nil
		}
	}
	return nil, nil
}

func (m *mockUserGetter) GetByUsername(ctx context.Context, username string) (*repo.User, error) {
	for _, u := range m.users {
		if u.Username == username {
			return &u, nil
		}
	}
	return nil, nil
}

func (m *mockUserGetter) GetAll(ctx context.Context) ([]repo.User, error) {
	return m.users, nil
}

type mockUserMutator struct {
	users     []repo.User
	userRoles map[int64][]string
	nextID    int64
}

func newMockUserMutator() *mockUserMutator {
	return &mockUserMutator{
		users:     []repo.User{},
		userRoles: make(map[int64][]string),
		nextID:    1,
	}
}

func (m *mockUserMutator) Create(ctx context.Context, u *repo.User) (int64, error) {
	u.ID = m.nextID
	m.nextID++
	m.users = append(m.users, *u)
	return u.ID, nil
}

func (m *mockUserMutator) Update(ctx context.Context, u *repo.User) error {
	for i, user := range m.users {
		if user.ID == u.ID {
			m.users[i] = *u
			return nil
		}
	}
	return nil
}

func (m *mockUserMutator) UpdatePassword(ctx context.Context, username string, passwordHash string) error {
	for i, u := range m.users {
		if u.Username == username {
			m.users[i].PasswordHash = passwordHash
			return nil
		}
	}
	return nil
}

func (m *mockUserMutator) Delete(ctx context.Context, id int64) error {
	for i, u := range m.users {
		if u.ID == id {
			m.users = append(m.users[:i], m.users[i+1:]...)
			return nil
		}
	}
	return nil
}

func (m *mockUserMutator) GetRoles(ctx context.Context, userID int64) ([]string, error) {
	return m.userRoles[userID], nil
}

func (m *mockUserMutator) SetRoles(ctx context.Context, userID int64, roles []string) error {
	m.userRoles[userID] = roles
	return nil
}

type mockAuthorizer struct {
	isAdmin   bool
	canModify bool
	canView   bool
	canChange bool
}

func (m *mockAuthorizer) IsAdmin(ctx context.Context, username string) (bool, error) {
	return m.isAdmin, nil
}

func (m *mockAuthorizer) CanViewOtherUsers(ctx context.Context, username string) (bool, error) {
	return m.canView || m.isAdmin, nil
}

func (m *mockAuthorizer) CanModifyOtherUsers(ctx context.Context, username string) (bool, error) {
	return m.canModify || m.isAdmin, nil
}

func (m *mockAuthorizer) CanChangePassword(ctx context.Context, targetUsername, authUsername string) (bool, error) {
	if m.isAdmin {
		return true, nil
	}
	return targetUsername == authUsername, nil
}

func (m *mockAuthorizer) GetMediaFoldersForUser(ctx context.Context, username string) ([]int64, error) {
	return []int64{}, nil
}

type mockFolderAccess struct{}

func (m *mockFolderAccess) GetMediaFoldersForUser(ctx context.Context, username string) ([]int64, error) {
	return []int64{}, nil
}

func mockPathLookup(path string) (int64, error) {
	return 0, nil
}

func newTestHandler(userGetter *mockUserGetter, userMutator *mockUserMutator, authz *mockAuthorizer) *Handler {
	translator := ids.NewTranslator(mockPathLookup)
	return &Handler{
		userRepo:     userGetter,
		userMutator:  userMutator,
		authz:        authz,
		folderAccess: &mockFolderAccess{},
		idTranslator: translator,
	}
}

func TestNewHandler(t *testing.T) {
	translator := ids.NewTranslator(mockPathLookup)
	h := NewHandler(nil, nil, translator)
	if h == nil {
		t.Error("expected non-nil handler")
	}
}

func TestGetUser_Self(t *testing.T) {
	userGetter := &mockUserGetter{
		users: []repo.User{
			{ID: 1, Username: "user1", Email: "user1@example.com"},
		},
	}
	userMutator := newMockUserMutator()
	authz := &mockAuthorizer{isAdmin: false}

	h := newTestHandler(userGetter, userMutator, authz)

	req := httptest.NewRequest("GET", "/rest/getUser?u=user1&p=pass&v=1.13.0&c=test", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.GetUser(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok', got: %s", body)
	}
}

func TestGetUser_AdminViewingOther(t *testing.T) {
	userGetter := &mockUserGetter{
		users: []repo.User{
			{ID: 1, Username: "admin", Email: "admin@example.com"},
			{ID: 2, Username: "user2", Email: "user2@example.com"},
		},
	}
	userMutator := newMockUserMutator()
	authz := &mockAuthorizer{isAdmin: true}

	h := newTestHandler(userGetter, userMutator, authz)

	req := httptest.NewRequest("GET", "/rest/getUser?u=admin&p=pass&v=1.13.0&c=test&username=user2", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "admin")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.GetUser(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok', got: %s", body)
	}
}

func TestGetUser_NonAdminCannotViewOther(t *testing.T) {
	userGetter := &mockUserGetter{
		users: []repo.User{
			{ID: 1, Username: "user1", Email: "user1@example.com"},
			{ID: 2, Username: "user2", Email: "user2@example.com"},
		},
	}
	userMutator := newMockUserMutator()
	authz := &mockAuthorizer{isAdmin: false}

	h := newTestHandler(userGetter, userMutator, authz)

	req := httptest.NewRequest("GET", "/rest/getUser?u=user1&p=pass&v=1.13.0&c=test&username=user2", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.GetUser(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Errorf("expected status='failed' for non-admin viewing other user, got: %s", body)
	}
}

func TestGetUsers_AdminOnly(t *testing.T) {
	userGetter := &mockUserGetter{
		users: []repo.User{
			{ID: 1, Username: "admin", Email: "admin@example.com"},
			{ID: 2, Username: "user2", Email: "user2@example.com"},
		},
	}
	userMutator := newMockUserMutator()

	h := newTestHandler(userGetter, userMutator, &mockAuthorizer{isAdmin: true})

	req := httptest.NewRequest("GET", "/rest/getUsers?u=admin&p=pass&v=1.13.0&c=test", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "admin")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.GetUsers(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok', got: %s", body)
	}
}

func TestGetUsers_NonAdminDenied(t *testing.T) {
	userGetter := &mockUserGetter{
		users: []repo.User{{ID: 1, Username: "user1"}},
	}
	userMutator := newMockUserMutator()

	h := newTestHandler(userGetter, userMutator, &mockAuthorizer{isAdmin: false})

	req := httptest.NewRequest("GET", "/rest/getUsers?u=user1&p=pass&v=1.13.0&c=test", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.GetUsers(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Errorf("expected status='failed' for non-admin getUsers, got: %s", body)
	}
}

func TestCreateUser_AdminOnly(t *testing.T) {
	userGetter := &mockUserGetter{users: []repo.User{}}
	userMutator := newMockUserMutator()

	h := newTestHandler(userGetter, userMutator, &mockAuthorizer{isAdmin: true})

	req := httptest.NewRequest("POST", "/rest/createUser?u=admin&p=pass&v=1.13.0&c=test&username=newuser&password=newpass", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "admin")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.CreateUser(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	if len(userMutator.users) != 1 {
		t.Errorf("expected 1 user created, got %d", len(userMutator.users))
	}
}

func TestCreateUser_NonAdminDenied(t *testing.T) {
	userGetter := &mockUserGetter{users: []repo.User{}}
	userMutator := newMockUserMutator()

	h := newTestHandler(userGetter, userMutator, &mockAuthorizer{isAdmin: false})

	req := httptest.NewRequest("POST", "/rest/createUser?u=user1&p=pass&v=1.13.0&c=test&username=newuser&password=newpass", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.CreateUser(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Errorf("expected status='failed' for non-admin createUser, got: %s", body)
	}
}

func TestDeleteUser_CannotDeleteSelf(t *testing.T) {
	userGetter := &mockUserGetter{
		users: []repo.User{{ID: 1, Username: "admin"}},
	}
	userMutator := newMockUserMutator()
	userMutator.users = append(userMutator.users, repo.User{ID: 1, Username: "admin"})

	h := newTestHandler(userGetter, userMutator, &mockAuthorizer{isAdmin: true})

	req := httptest.NewRequest("POST", "/rest/deleteUser?u=admin&p=pass&v=1.13.0&c=test&username=admin", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "admin")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.DeleteUser(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Errorf("expected status='failed' when deleting self, got: %s", body)
	}
}

func TestChangePassword_Self(t *testing.T) {
	userGetter := &mockUserGetter{
		users: []repo.User{{ID: 1, Username: "user1", PasswordHash: "oldhash"}},
	}
	userMutator := newMockUserMutator()
	userMutator.users = append(userMutator.users, repo.User{ID: 1, Username: "user1", PasswordHash: "oldhash"})

	h := newTestHandler(userGetter, userMutator, &mockAuthorizer{isAdmin: false})

	req := httptest.NewRequest("POST", "/rest/changePassword?u=user1&p=pass&v=1.13.0&c=test&username=user1&password=newpass", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.ChangePassword(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestChangePassword_AdminCanChangeOther(t *testing.T) {
	userGetter := &mockUserGetter{
		users: []repo.User{
			{ID: 1, Username: "admin", PasswordHash: "adminhash"},
			{ID: 2, Username: "user2", PasswordHash: "oldhash"},
		},
	}
	userMutator := newMockUserMutator()
	userMutator.users = append(userMutator.users,
		repo.User{ID: 1, Username: "admin", PasswordHash: "adminhash"},
		repo.User{ID: 2, Username: "user2", PasswordHash: "oldhash"},
	)

	h := newTestHandler(userGetter, userMutator, &mockAuthorizer{isAdmin: true})

	req := httptest.NewRequest("POST", "/rest/changePassword?u=admin&p=pass&v=1.13.0&c=test&username=user2&password=newpass", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "admin")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.ChangePassword(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestParseRolesFromRequest(t *testing.T) {
	h := &Handler{}

	tests := []struct {
		name     string
		url      string
		expected []string
	}{
		{"admin role", "?adminRole=true", []string{"admin"}},
		{"multiple roles", "?adminRole=true&streamRole=true&downloadRole=true", []string{"admin", "stream", "download"}},
		{"no roles", "?name=test", []string(nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/rest/createUser"+tt.url, nil)
			roles := h.parseRolesFromRequest(req)
			if len(roles) != len(tt.expected) {
				t.Errorf("expected %d roles, got %d: %v", len(tt.expected), len(roles), roles)
			}
		})
	}
}

func TestUserToResponse(t *testing.T) {
	userGetter := &mockUserGetter{users: []repo.User{}}
	userMutator := newMockUserMutator()
	userMutator.users = append(userMutator.users, repo.User{ID: 1, Username: "testuser", Email: "test@example.com"})
	userMutator.SetRoles(context.Background(), 1, []string{"admin", "stream"})

	h := newTestHandler(userGetter, userMutator, &mockAuthorizer{})

	user := &repo.User{ID: 1, Username: "testuser", Email: "test@example.com"}
	resp := h.userToResponse(context.Background(), user)

	if resp.Username != "testuser" {
		t.Errorf("expected username 'testuser', got %q", resp.Username)
	}
	if !resp.AdminRole {
		t.Error("expected AdminRole to be true")
	}
	if !resp.StreamRole {
		t.Error("expected StreamRole to be true")
	}
}

func TestUnauthenticatedGetUser(t *testing.T) {
	userGetter := &mockUserGetter{users: []repo.User{}}
	userMutator := newMockUserMutator()

	h := newTestHandler(userGetter, userMutator, &mockAuthorizer{})

	req := httptest.NewRequest("GET", "/rest/getUser?p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetUser(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Errorf("expected status='failed' for unauthenticated request, got: %s", body)
	}
}

func TestResponseTypes(t *testing.T) {
	userResp := response.UserResponse{
		BaseResponse: response.NewSuccessResponse(),
		User: &response.User{
			Username:   "test",
			AdminRole:  true,
			StreamRole: true,
		},
	}

	if userResp.User.Username != "test" {
		t.Errorf("expected username 'test', got %q", userResp.User.Username)
	}

	usersResp := response.UsersResponse{
		BaseResponse: response.NewSuccessResponse(),
		Users: &response.Users{
			Users: []response.User{
				{Username: "user1"},
				{Username: "user2"},
			},
		},
	}

	if len(usersResp.Users.Users) != 2 {
		t.Errorf("expected 2 users, got %d", len(usersResp.Users.Users))
	}
}
