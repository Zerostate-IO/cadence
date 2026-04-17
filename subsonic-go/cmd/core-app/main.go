package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/legend/subsonic-go/internal/auth"
	"github.com/legend/subsonic-go/internal/authz"
	"github.com/legend/subsonic-go/internal/config"
	"github.com/legend/subsonic-go/internal/coreapi/admin"
	"github.com/legend/subsonic-go/internal/coreapi/browse"
	"github.com/legend/subsonic-go/internal/coreapi/latemedia"
	"github.com/legend/subsonic-go/internal/coreapi/librarysocial"
	"github.com/legend/subsonic-go/internal/coreapi/search"
	"github.com/legend/subsonic-go/internal/coreapi/system"
	"github.com/legend/subsonic-go/internal/db"
	"github.com/legend/subsonic-go/internal/harmonia"
	"github.com/legend/subsonic-go/internal/ids"
	"github.com/legend/subsonic-go/internal/repo"
	"github.com/legend/subsonic-go/internal/websession"
)

type webUserLookup struct {
	userRepo *repo.UserRepository
}

func newWebUserLookup(userRepo *repo.UserRepository) *webUserLookup {
	return &webUserLookup{userRepo: userRepo}
}

func (l *webUserLookup) Authenticate(username, password string) (int64, error) {
	ctx := context.Background()
	user, err := l.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return 0, fmt.Errorf("lookup user: %w", err)
	}
	if user == nil {
		return 0, nil
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return 0, nil
	}
	return user.ID, nil
}

func (l *webUserLookup) GetUser(userID int64) (*websession.UserInfo, error) {
	ctx := context.Background()
	user, err := l.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return nil, nil
	}
	roles, err := l.userRepo.GetRoles(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get roles: %w", err)
	}
	return &websession.UserInfo{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Roles:    roles,
	}, nil
}

type spaHandler struct {
	mux      *http.ServeMux
	distPath string
}

func newSPAHandler(distPath string, mux *http.ServeMux) *spaHandler {
	return &spaHandler{
		mux:      mux,
		distPath: distPath,
	}
}

func (h *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	if strings.HasPrefix(path, "/api/") || path == "/health" || path == "/ready" {
		h.mux.ServeHTTP(w, r)
		return
	}
	if strings.HasPrefix(path, "/rest/") || strings.HasPrefix(path, "/stream") || strings.HasPrefix(path, "/internal/") {
		h.mux.ServeHTTP(w, r)
		return
	}

	if h.distPath == "" {
		h.mux.ServeHTTP(w, r)
		return
	}

	if strings.Contains(path, ".") {
		http.FileServer(http.Dir(h.distPath)).ServeHTTP(w, r)
		return
	}

	indexPath := filepath.Join(h.distPath, "index.html")
	http.ServeFile(w, r, indexPath)
}

func webSessionBridge(sessionManager *websession.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, _ := sessionManager.Get(r)
			if session != nil {
				ctx := r.Context()
				ctx = context.WithValue(ctx, auth.UsernameKey, session.Username)
				ctx = context.WithValue(ctx, auth.ClientKey, "web")
				r = r.WithContext(ctx)
			}
			next.ServeHTTP(w, r)
		})
	}
}

type apiUserLookup struct {
	userRepo *repo.UserRepository
}

func (l *apiUserLookup) GetUserPassword(username string) (string, error) {
	ctx := context.Background()
	user, err := l.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", nil
	}
	return user.PasswordHash, nil
}

func (l *apiUserLookup) ValidatePassword(username, password string) (bool, error) {
	ctx := context.Background()
	user, err := l.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return false, err
	}
	if user == nil {
		return false, nil
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return false, nil
	}
	return true, nil
}

func main() {
	log.Println("subsonic-go core-app starting...")

	configPath := os.Getenv("SUBSONIC_CONFIG")
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	if err := cfg.Database.Validate(); err != nil {
		log.Fatalf("configuration validation failed: %v", err)
	}

	log.Printf("configuration loaded: database=%s:%d/%s, listen=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.Name, cfg.CoreApp.ListenAddr)

	ctx := context.Background()
	dbPool, err := db.Connect(ctx, cfg.Database.DSN())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer dbPool.Close()

	if err := dbPool.Migrate(ctx); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	userRepo := repo.NewUserRepository(dbPool.Pool)
	mediaFolderRepo := repo.NewMediaFolderRepository(dbPool.Pool)
	artistRepo := repo.NewArtistRepository(dbPool.Pool)
	albumRepo := repo.NewAlbumRepository(dbPool.Pool)
	mediaFileRepo := repo.NewMediaFileRepository(dbPool.Pool)
	genreRepo := repo.NewGenreRepository(dbPool.Pool)
	indexRepo := repo.NewIndexRepository(dbPool.Pool)
	searchRepo := repo.NewSearchRepository(dbPool.Pool)
	playlistRepo := repo.NewPlaylistRepository(dbPool.Pool)
	shareRepo := repo.NewShareRepository(dbPool.Pool)
	bookmarkRepo := repo.NewBookmarkRepository(dbPool.Pool)
	playQueueRepo := repo.NewPlayQueueRepository(dbPool.Pool)
	ratingRepo := repo.NewRatingRepository(dbPool.Pool)

	idTranslator := ids.NewTranslator(nil)
	authorizer := authz.NewAuthorizer(dbPool.Pool)

	systemHandler := system.NewHandler()
	browseHandler := browse.NewHandler(
		mediaFolderRepo,
		artistRepo,
		albumRepo,
		mediaFileRepo,
		genreRepo,
		indexRepo,
		idTranslator,
	)
	searchHandler := search.NewHandler(
		searchRepo,
		artistRepo,
		albumRepo,
		mediaFileRepo,
		idTranslator,
	)
	librarySocialHandler := librarysocial.NewHandler(
		playlistRepo,
		shareRepo,
		bookmarkRepo,
		playQueueRepo,
		ratingRepo,
		mediaFileRepo,
		artistRepo,
		albumRepo,
		authorizer,
		idTranslator,
	)
	adminHandler := admin.NewHandler(userRepo, authorizer, idTranslator)
	lateMediaHandler := latemedia.NewHandler()

	lookup := newWebUserLookup(userRepo)
	sessionStore := websession.NewMemoryStore()
	sessionManager := websession.NewManager(websession.ManagerConfig{
		Store:    sessionStore,
		Duration: 24 * time.Hour,
		Secure:   os.Getenv("SECURE_COOKIE") == "true",
	})

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"healthy","service":"core-app"}`)
	})

	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := dbPool.HealthCheck(ctx); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, `{"status":"unhealthy","error":%q}`, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ready","service":"core-app"}`)
	})

	sessionHandler := websession.NewSessionHandler(sessionManager, lookup)
	sessionHandler.RegisterRoutes(mux)

	stopCleanup := websession.CleanupTicker(sessionStore, 10*time.Minute)
	defer func() { close(stopCleanup) }()

	var harmoniaService *harmonia.Service
	if cfg.Harmonia.Enabled {
		harmoniaService = harmonia.NewService(cfg.Harmonia)
		harmoniaService.StartHealthCheck(ctx)
		defer harmoniaService.Stop()
		harmoniaHandler := harmonia.NewHandler(harmoniaService)
		harmoniaHandler.RegisterRoutes(mux)
		log.Printf("harmonia integration enabled: base_url=%s", cfg.Harmonia.BaseURL)
	} else {
		log.Printf("harmonia integration disabled")
	}

	restAuth := auth.Middleware(auth.MiddlewareConfig{
		UserLookup: &apiUserLookup{userRepo: userRepo},
		SkipAuth: map[string]bool{
			"ping": true,
		},
	})

	restMux := http.NewServeMux()
	registerSystemRoutes(restMux, systemHandler)

	restMux.HandleFunc("/rest/getMusicFolders", browseHandler.GetMusicFolders)
	restMux.HandleFunc("/rest/getMusicFolders.view", browseHandler.GetMusicFolders)
	restMux.HandleFunc("/rest/getIndexes", browseHandler.GetIndexes)
	restMux.HandleFunc("/rest/getIndexes.view", browseHandler.GetIndexes)
	restMux.HandleFunc("/rest/getMusicDirectory", browseHandler.GetMusicDirectory)
	restMux.HandleFunc("/rest/getMusicDirectory.view", browseHandler.GetMusicDirectory)
	restMux.HandleFunc("/rest/getGenres", browseHandler.GetGenres)
	restMux.HandleFunc("/rest/getGenres.view", browseHandler.GetGenres)
	restMux.HandleFunc("/rest/getArtists", browseHandler.GetArtists)
	restMux.HandleFunc("/rest/getArtists.view", browseHandler.GetArtists)
	restMux.HandleFunc("/rest/getArtist", browseHandler.GetArtist)
	restMux.HandleFunc("/rest/getArtist.view", browseHandler.GetArtist)
	restMux.HandleFunc("/rest/getAlbum", browseHandler.GetAlbum)
	restMux.HandleFunc("/rest/getAlbum.view", browseHandler.GetAlbum)
	restMux.HandleFunc("/rest/getSong", browseHandler.GetSong)
	restMux.HandleFunc("/rest/getSong.view", browseHandler.GetSong)
	restMux.HandleFunc("/rest/getSongsByGenre", browseHandler.GetSongsByGenre)
	restMux.HandleFunc("/rest/getSongsByGenre.view", browseHandler.GetSongsByGenre)

	restMux.HandleFunc("/rest/search", searchHandler.Search)
	restMux.HandleFunc("/rest/search.view", searchHandler.Search)
	restMux.HandleFunc("/rest/search2", searchHandler.Search2)
	restMux.HandleFunc("/rest/search2.view", searchHandler.Search2)
	restMux.HandleFunc("/rest/search3", searchHandler.Search3)
	restMux.HandleFunc("/rest/search3.view", searchHandler.Search3)

	restMux.HandleFunc("/rest/getPlaylists", librarySocialHandler.GetPlaylists)
	restMux.HandleFunc("/rest/getPlaylists.view", librarySocialHandler.GetPlaylists)
	restMux.HandleFunc("/rest/getPlaylist", librarySocialHandler.GetPlaylist)
	restMux.HandleFunc("/rest/getPlaylist.view", librarySocialHandler.GetPlaylist)
	restMux.HandleFunc("/rest/createPlaylist", librarySocialHandler.CreatePlaylist)
	restMux.HandleFunc("/rest/createPlaylist.view", librarySocialHandler.CreatePlaylist)
	restMux.HandleFunc("/rest/updatePlaylist", librarySocialHandler.UpdatePlaylist)
	restMux.HandleFunc("/rest/updatePlaylist.view", librarySocialHandler.UpdatePlaylist)
	restMux.HandleFunc("/rest/deletePlaylist", librarySocialHandler.DeletePlaylist)
	restMux.HandleFunc("/rest/deletePlaylist.view", librarySocialHandler.DeletePlaylist)

	restMux.HandleFunc("/rest/star", librarySocialHandler.Star)
	restMux.HandleFunc("/rest/star.view", librarySocialHandler.Star)
	restMux.HandleFunc("/rest/unstar", librarySocialHandler.Unstar)
	restMux.HandleFunc("/rest/unstar.view", librarySocialHandler.Unstar)
	restMux.HandleFunc("/rest/getStarred", librarySocialHandler.GetStarred)
	restMux.HandleFunc("/rest/getStarred.view", librarySocialHandler.GetStarred)
	restMux.HandleFunc("/rest/getStarred2", librarySocialHandler.GetStarred2)
	restMux.HandleFunc("/rest/getStarred2.view", librarySocialHandler.GetStarred2)

	restMux.HandleFunc("/rest/getShares", librarySocialHandler.GetShares)
	restMux.HandleFunc("/rest/getShares.view", librarySocialHandler.GetShares)
	restMux.HandleFunc("/rest/createShare", librarySocialHandler.CreateShare)
	restMux.HandleFunc("/rest/createShare.view", librarySocialHandler.CreateShare)
	restMux.HandleFunc("/rest/updateShare", librarySocialHandler.UpdateShare)
	restMux.HandleFunc("/rest/updateShare.view", librarySocialHandler.UpdateShare)
	restMux.HandleFunc("/rest/deleteShare", librarySocialHandler.DeleteShare)
	restMux.HandleFunc("/rest/deleteShare.view", librarySocialHandler.DeleteShare)

	restMux.HandleFunc("/rest/getBookmarks", librarySocialHandler.GetBookmarks)
	restMux.HandleFunc("/rest/getBookmarks.view", librarySocialHandler.GetBookmarks)
	restMux.HandleFunc("/rest/createBookmark", librarySocialHandler.CreateBookmark)
	restMux.HandleFunc("/rest/createBookmark.view", librarySocialHandler.CreateBookmark)
	restMux.HandleFunc("/rest/deleteBookmark", librarySocialHandler.DeleteBookmark)
	restMux.HandleFunc("/rest/deleteBookmark.view", librarySocialHandler.DeleteBookmark)
	restMux.HandleFunc("/rest/getPlayQueue", librarySocialHandler.GetPlayQueue)
	restMux.HandleFunc("/rest/getPlayQueue.view", librarySocialHandler.GetPlayQueue)
	restMux.HandleFunc("/rest/savePlayQueue", librarySocialHandler.SavePlayQueue)
	restMux.HandleFunc("/rest/savePlayQueue.view", librarySocialHandler.SavePlayQueue)
	restMux.HandleFunc("/rest/setRating", librarySocialHandler.SetRating)
	restMux.HandleFunc("/rest/setRating.view", librarySocialHandler.SetRating)

	restMux.HandleFunc("/rest/getUser", adminHandler.GetUser)
	restMux.HandleFunc("/rest/getUser.view", adminHandler.GetUser)
	restMux.HandleFunc("/rest/getUsers", adminHandler.GetUsers)
	restMux.HandleFunc("/rest/getUsers.view", adminHandler.GetUsers)
	restMux.HandleFunc("/rest/createUser", adminHandler.CreateUser)
	restMux.HandleFunc("/rest/createUser.view", adminHandler.CreateUser)
	restMux.HandleFunc("/rest/updateUser", adminHandler.UpdateUser)
	restMux.HandleFunc("/rest/updateUser.view", adminHandler.UpdateUser)
	restMux.HandleFunc("/rest/deleteUser", adminHandler.DeleteUser)
	restMux.HandleFunc("/rest/deleteUser.view", adminHandler.DeleteUser)
	restMux.HandleFunc("/rest/changePassword", adminHandler.ChangePassword)
	restMux.HandleFunc("/rest/changePassword.view", adminHandler.ChangePassword)

	restMux.HandleFunc("/rest/getPodcasts", lateMediaHandler.GetPodcasts)
	restMux.HandleFunc("/rest/getPodcasts.view", lateMediaHandler.GetPodcasts)
	restMux.HandleFunc("/rest/getNewestPodcasts", lateMediaHandler.GetNewestPodcasts)
	restMux.HandleFunc("/rest/getNewestPodcasts.view", lateMediaHandler.GetNewestPodcasts)
	restMux.HandleFunc("/rest/refreshPodcasts", lateMediaHandler.RefreshPodcasts)
	restMux.HandleFunc("/rest/refreshPodcasts.view", lateMediaHandler.RefreshPodcasts)
	restMux.HandleFunc("/rest/createPodcastChannel", lateMediaHandler.CreatePodcastChannel)
	restMux.HandleFunc("/rest/createPodcastChannel.view", lateMediaHandler.CreatePodcastChannel)
	restMux.HandleFunc("/rest/deletePodcastChannel", lateMediaHandler.DeletePodcastChannel)
	restMux.HandleFunc("/rest/deletePodcastChannel.view", lateMediaHandler.DeletePodcastChannel)
	restMux.HandleFunc("/rest/deletePodcastEpisode", lateMediaHandler.DeletePodcastEpisode)
	restMux.HandleFunc("/rest/deletePodcastEpisode.view", lateMediaHandler.DeletePodcastEpisode)
	restMux.HandleFunc("/rest/downloadPodcastEpisode", lateMediaHandler.DownloadPodcastEpisode)
	restMux.HandleFunc("/rest/downloadPodcastEpisode.view", lateMediaHandler.DownloadPodcastEpisode)

	restMux.HandleFunc("/rest/getInternetRadioStations", lateMediaHandler.GetInternetRadioStations)
	restMux.HandleFunc("/rest/getInternetRadioStations.view", lateMediaHandler.GetInternetRadioStations)

	restMux.HandleFunc("/rest/getLyrics", lateMediaHandler.GetLyrics)
	restMux.HandleFunc("/rest/getLyrics.view", lateMediaHandler.GetLyrics)

	webBridge := webSessionBridge(sessionManager)
	mux.Handle("/rest/", webBridge(restAuth(restMux)))

	distPath := cfg.CoreApp.FrontendDistPath
	if distPath == "" {
		if _, err := os.Stat("/app/dist/index.html"); err == nil {
			distPath = "/app/dist"
		} else {
			distPath = "./web/dist"
		}
	}

	handler := newSPAHandler(distPath, mux)

	addr := cfg.CoreApp.ListenAddr
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("core-app listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func registerSystemRoutes(mux *http.ServeMux, systemHandler *system.Handler) {
	mux.HandleFunc("/rest/ping", systemHandler.Ping)
	mux.HandleFunc("/rest/ping.view", systemHandler.Ping)
	mux.HandleFunc("/rest/getLicense", systemHandler.GetLicense)
	mux.HandleFunc("/rest/getLicense.view", systemHandler.GetLicense)
}
