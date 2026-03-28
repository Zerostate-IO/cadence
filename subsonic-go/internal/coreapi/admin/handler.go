package admin

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/legend/subsonic-go/internal/auth"
	"github.com/legend/subsonic-go/internal/authz"
	"github.com/legend/subsonic-go/internal/coreapi/response"
	"github.com/legend/subsonic-go/internal/ids"
	"github.com/legend/subsonic-go/internal/repo"
	"golang.org/x/crypto/bcrypt"
)

type UserGetter interface {
	GetByID(ctx context.Context, id int64) (*repo.User, error)
	GetByUsername(ctx context.Context, username string) (*repo.User, error)
	GetAll(ctx context.Context) ([]repo.User, error)
}

type UserMutator interface {
	Create(ctx context.Context, u *repo.User) (int64, error)
	Update(ctx context.Context, u *repo.User) error
	UpdatePassword(ctx context.Context, username string, passwordHash string) error
	Delete(ctx context.Context, id int64) error
	GetRoles(ctx context.Context, userID int64) ([]string, error)
	SetRoles(ctx context.Context, userID int64, roles []string) error
}

type FolderAccessGetter interface {
	GetMediaFoldersForUser(ctx context.Context, username string) ([]int64, error)
}

type Authorizer interface {
	IsAdmin(ctx context.Context, username string) (bool, error)
	CanViewOtherUsers(ctx context.Context, username string) (bool, error)
	CanModifyOtherUsers(ctx context.Context, username string) (bool, error)
	CanChangePassword(ctx context.Context, targetUsername, authUsername string) (bool, error)
}

type Handler struct {
	userRepo     UserGetter
	userMutator  UserMutator
	authz        Authorizer
	folderAccess FolderAccessGetter
	idTranslator *ids.Translator
}

func NewHandler(
	userRepo *repo.UserRepository,
	authz *authz.Authorizer,
	idTranslator *ids.Translator,
) *Handler {
	return &Handler{
		userRepo:     userRepo,
		userMutator:  userRepo,
		authz:        authz,
		folderAccess: authz,
		idTranslator: idTranslator,
	}
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, authz.ErrNotAuthenticated)
		return
	}

	targetUsername := r.FormValue("username")
	if targetUsername == "" {
		targetUsername = username
	}

	canView, err := h.authz.CanViewOtherUsers(ctx, username)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("authorization check failed: %w", err))
		return
	}

	if targetUsername != username && !canView {
		auth.WriteError(w, r, authz.ErrNotAuthorized)
		return
	}

	user, err := h.userRepo.GetByUsername(ctx, targetUsername)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get user: %w", err))
		return
	}
	if user == nil {
		auth.WriteError(w, r, fmt.Errorf("user not found"))
		return
	}

	resp := response.UserResponse{
		BaseResponse: response.NewSuccessResponse(),
		User:         h.userToResponse(ctx, user),
	}

	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, authz.ErrNotAuthenticated)
		return
	}

	canView, err := h.authz.CanViewOtherUsers(ctx, username)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("authorization check failed: %w", err))
		return
	}
	if !canView {
		auth.WriteError(w, r, authz.ErrNotAuthorized)
		return
	}

	users, err := h.userRepo.GetAll(ctx)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get users: %w", err))
		return
	}

	resp := response.UsersResponse{
		BaseResponse: response.NewSuccessResponse(),
		Users:        &response.Users{},
	}

	for i := range users {
		resp.Users.Users = append(resp.Users.Users, *h.userToResponse(ctx, &users[i]))
	}

	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, authz.ErrNotAuthenticated)
		return
	}

	canModify, err := h.authz.CanModifyOtherUsers(ctx, username)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("authorization check failed: %w", err))
		return
	}
	if !canModify {
		auth.WriteError(w, r, authz.ErrNotAuthorized)
		return
	}

	newUsername := r.FormValue("username")
	if newUsername == "" {
		auth.WriteError(w, r, fmt.Errorf("username is required"))
		return
	}

	password := r.FormValue("password")
	if password == "" {
		auth.WriteError(w, r, fmt.Errorf("password is required"))
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to hash password: %w", err))
		return
	}

	email := r.FormValue("email")
	isLDAP := r.FormValue("ldapAuthenticated") == "true"

	newUser := &repo.User{
		Username:            newUsername,
		PasswordHash:        string(passwordHash),
		Email:               email,
		IsLDAPAuthenticated: isLDAP,
	}

	userID, err := h.userMutator.Create(ctx, newUser)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to create user: %w", err))
		return
	}

	roles := h.parseRolesFromRequest(r)
	if len(roles) > 0 {
		if err := h.userMutator.SetRoles(ctx, userID, roles); err != nil {
			auth.WriteError(w, r, fmt.Errorf("failed to set roles: %w", err))
			return
		}
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, authz.ErrNotAuthenticated)
		return
	}

	targetUsername := r.FormValue("username")
	if targetUsername == "" {
		auth.WriteError(w, r, fmt.Errorf("username is required"))
		return
	}

	canModify, err := h.authz.CanModifyOtherUsers(ctx, username)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("authorization check failed: %w", err))
		return
	}

	if targetUsername != username && !canModify {
		auth.WriteError(w, r, authz.ErrNotAuthorized)
		return
	}

	user, err := h.userRepo.GetByUsername(ctx, targetUsername)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get user: %w", err))
		return
	}
	if user == nil {
		auth.WriteError(w, r, fmt.Errorf("user not found"))
		return
	}

	if email := r.FormValue("email"); email != "" {
		user.Email = email
	}

	if ldapStr := r.FormValue("ldapAuthenticated"); ldapStr != "" {
		user.IsLDAPAuthenticated = ldapStr == "true"
	}

	if err := h.userMutator.Update(ctx, user); err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to update user: %w", err))
		return
	}

	if rolesStr := r.FormValue("roles"); rolesStr != "" && canModify {
		roles := h.parseRoles(rolesStr)
		if err := h.userMutator.SetRoles(ctx, user.ID, roles); err != nil {
			auth.WriteError(w, r, fmt.Errorf("failed to set roles: %w", err))
			return
		}
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, authz.ErrNotAuthenticated)
		return
	}

	targetUsername := r.FormValue("username")
	if targetUsername == "" {
		auth.WriteError(w, r, fmt.Errorf("username is required"))
		return
	}

	canModify, err := h.authz.CanModifyOtherUsers(ctx, username)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("authorization check failed: %w", err))
		return
	}
	if !canModify {
		auth.WriteError(w, r, authz.ErrNotAuthorized)
		return
	}

	if targetUsername == username {
		auth.WriteError(w, r, fmt.Errorf("cannot delete yourself"))
		return
	}

	user, err := h.userRepo.GetByUsername(ctx, targetUsername)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get user: %w", err))
		return
	}
	if user == nil {
		auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
		return
	}

	if err := h.userMutator.Delete(ctx, user.ID); err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to delete user: %w", err))
		return
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, authz.ErrNotAuthenticated)
		return
	}

	targetUsername := r.FormValue("username")
	if targetUsername == "" {
		targetUsername = username
	}

	password := r.FormValue("password")
	if password == "" {
		auth.WriteError(w, r, fmt.Errorf("password is required"))
		return
	}

	canChange, err := h.authz.CanChangePassword(ctx, targetUsername, username)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("authorization check failed: %w", err))
		return
	}
	if !canChange {
		auth.WriteError(w, r, authz.ErrNotAuthorized)
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to hash password: %w", err))
		return
	}

	if err := h.userMutator.UpdatePassword(ctx, targetUsername, string(passwordHash)); err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to update password: %w", err))
		return
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) userToResponse(ctx context.Context, user *repo.User) *response.User {
	roles, _ := h.userMutator.GetRoles(ctx, user.ID)
	folderIDs, _ := h.folderAccess.GetMediaFoldersForUser(ctx, user.Username)

	resp := &response.User{
		Username:          user.Username,
		Email:             user.Email,
		MaxBitRate:        0,
		ScrobblingEnabled: true,
	}

	roleSet := make(map[string]bool)
	for _, r := range roles {
		roleSet[r] = true
	}

	resp.AdminRole = roleSet["admin"]
	resp.SettingsRole = roleSet["settings"]
	resp.StreamRole = roleSet["stream"]
	resp.DownloadRole = roleSet["download"]
	resp.UploadRole = roleSet["upload"]
	resp.ShareRole = roleSet["share"]
	resp.JukeboxRole = roleSet["jukebox"]
	resp.PodcastRole = roleSet["podcast"]
	resp.CoverArtRole = roleSet["cover_art"]
	resp.CommentRole = roleSet["comment"]

	for _, fid := range folderIDs {
		resp.Folder = append(resp.Folder, fid)
	}

	return resp
}

func (h *Handler) parseRolesFromRequest(r *http.Request) []string {
	var roles []string

	if r.FormValue("adminRole") == "true" {
		roles = append(roles, "admin")
	}
	if r.FormValue("settingsRole") == "true" {
		roles = append(roles, "settings")
	}
	if r.FormValue("streamRole") == "true" {
		roles = append(roles, "stream")
	}
	if r.FormValue("downloadRole") == "true" {
		roles = append(roles, "download")
	}
	if r.FormValue("uploadRole") == "true" {
		roles = append(roles, "upload")
	}
	if r.FormValue("shareRole") == "true" {
		roles = append(roles, "share")
	}
	if r.FormValue("jukeboxRole") == "true" {
		roles = append(roles, "jukebox")
	}
	if r.FormValue("podcastRole") == "true" {
		roles = append(roles, "podcast")
	}
	if r.FormValue("coverArtRole") == "true" {
		roles = append(roles, "cover_art")
	}
	if r.FormValue("commentRole") == "true" {
		roles = append(roles, "comment")
	}

	return roles
}

func (h *Handler) parseRoles(rolesStr string) []string {
	parts := strings.Split(rolesStr, ",")
	var roles []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			roles = append(roles, p)
		}
	}
	return roles
}

func (h *Handler) parseID(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid id: %w", err)
	}
	return id, nil
}
