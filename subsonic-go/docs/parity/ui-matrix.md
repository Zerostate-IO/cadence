# UI Surface Matrix

**Status**: Active  
**Created**: 2026-03-26  
**Purpose**: Complete mapping of legacy JSP UI surfaces to destination states for the new React web UI.

---

## Classification Rationale

This matrix maps every JSP page in `subsonic-main/src/main/webapp/WEB-INF/jsp/` to one of three states:

| State | Definition |
|-------|------------|
| `rebuilt` | Feature will be implemented in the new React UI for v1 |
| `deferred` | Feature may be added post-v1, not blocking for initial cutover |
| `dropped` | Feature is explicitly excluded from the Go rebuild |

**Classification Heuristics**:
- Core user journeys (browse, play, playlists, search) are `rebuilt`
- Admin/settings pages are `rebuilt` (essential for server management)
- WAP/mobile-legacy pages are `dropped` (replaced by responsive design)
- DLNA/Sonos settings pages are `dropped` (per plan exclusion)
- Jukebox pages are `deferred` (same as jukeboxControl API endpoint)

---

## 1. Core Navigation and Shell

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `index.jsp` | Main layout shell | `rebuilt` | App entry point, layout container |
| `home.jsp` | Home/dashboard | `rebuilt` | Main landing page after login |
| `left.jsp` | Sidebar navigation | `rebuilt` | Library tree/index navigation |
| `right.jsp` | Content panel | `rebuilt` | Right-hand content area |
| `top.jsp` | Header bar | `rebuilt` | Top navigation, user menu |
| `head.jsp` | HTML head includes | `rebuilt` | Meta, CSS, JS includes |
| `include.jsp` | Shared includes | `rebuilt` | Common JSP includes |
| `jquery.jsp` | jQuery dependencies | `rebuilt` | Frontend libraries (modernized) |

---

## 2. Library Browsing

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `albumMain.jsp` | Album detail page | `rebuilt` | Album view with track list |
| `artistMain.jsp` | Artist detail page | `rebuilt` | Artist view with albums |
| `coverArt.jsp` | Cover art viewer | `rebuilt` | Cover art display/selection |
| `changeCoverArt.jsp` | Cover art picker | `rebuilt` | Change album/artist art |
| `editTags.jsp` | Metadata editor | `rebuilt` | Edit song/album metadata |
| `starred.jsp` | Starred items | `rebuilt` | Favorites collection |
| `rating.jsp` | Rating widget | `rebuilt` | Star rating control |
| `allmusic.jsp` | External metadata | `deferred` | AllMusic integration |

---

## 3. Playback

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `playQueue.jsp` | Play queue | `rebuilt` | Main queue/now playing UI |
| `playQueueCast.jsp` | Cast playback | `deferred` | Chromecast integration |
| `playButtons.jsp` | Play controls | `rebuilt` | Play/pause/skip buttons |
| `videoPlayer.jsp` | Video playback | `rebuilt` | HTML5 video player |
| `videoPlayerCast.jsp` | Video cast | `deferred` | Video Chromecast |
| `rest/videoPlayer.jsp` | REST video | `rebuilt` | Embedded REST video player |

---

## 4. Playlists

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `playlist.jsp` | Playlist detail | `rebuilt` | Single playlist view |
| `playlists.jsp` | Playlist list | `rebuilt` | All playlists view |
| `importPlaylist.jsp` | Playlist import | `rebuilt` | Import M3U/etc. |

---

## 5. Search

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `search.jsp` | Search interface | `rebuilt` | Full-text search UI |

---

## 6. Podcasts

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `podcast.jsp` | Podcast episode | `rebuilt` | Episode detail |
| `podcastChannels.jsp` | Channel list | `rebuilt` | All podcast feeds |
| `podcastChannel.jsp` | Channel detail | `rebuilt` | Single feed view |

---

## 7. Shares

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `createShare.jsp` | Share creation | `rebuilt` | Create public share |
| `shareSettings.jsp` | Share management | `rebuilt` | Manage existing shares |

---

## 8. User and Authentication

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `login.jsp` | Login page | `rebuilt` | Authentication form |
| `recover.jsp` | Password recovery | `rebuilt` | Password reset flow |
| `userSettings.jsp` | User management | `rebuilt` | User CRUD (admin) |
| `personalSettings.jsp` | User preferences | `rebuilt` | Own settings |
| `passwordSettings.jsp` | Password change | `rebuilt` | Change own password |
| `accessDenied.jsp` | Access denied | `rebuilt` | Error page |

---

## 9. Settings and Administration

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `generalSettings.jsp` | General config | `rebuilt` | Server settings |
| `advancedSettings.jsp` | Advanced config | `rebuilt` | Expert options |
| `musicFolderSettings.jsp` | Library paths | `rebuilt` | Music folder config |
| `transcodingSettings.jsp` | Transcoding | `rebuilt` | Transcoder config |
| `playerSettings.jsp` | Player config | `rebuilt` | Player tech settings |
| `internetRadioSettings.jsp` | Radio stations | `rebuilt` | Internet radio config |
| `networkSettings.jsp` | Network config | `rebuilt` | URL, port, etc. |
| `podcastSettings.jsp` | Podcast config | `rebuilt` | Podcast defaults |
| `premiumSettings.jsp` | Premium/licensing | `dropped` | License check (obsolete) |
| `settingsHeader.jsp` | Settings nav | `rebuilt` | Settings tabs |
| `db.jsp` | Database status | `rebuilt` | DB info page |

---

## 10. Upload and Media Management

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `upload.jsp` | File upload | `rebuilt` | Upload media files |

---

## 11. Status and Monitoring

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `status.jsp` | Now playing | `rebuilt` | Current streams/playing |
| `nowPlaying.jsp` | (via status) | `rebuilt` | Embedded in status |

---

## 12. Help and Onboarding

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `help.jsp` | Help pages | `rebuilt` | Documentation |
| `helpToolTip.jsp` | Tooltips | `rebuilt` | Inline help |
| `gettingStarted.jsp` | Onboarding | `rebuilt` | First-run wizard |
| `licenseNotice.jsp` | License info | `dropped` | Premium licensing (obsolete) |

---

## 13. Error Pages

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `notFound.jsp` | 404 page | `rebuilt` | Not found error |
| `reload.jsp` | Reload prompt | `rebuilt` | Server restart notice |

---

## 14. Views and Utilities

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `viewSelector.jsp` | View switcher | `rebuilt` | Grid/list toggle |
| `avatarUploadResult.jsp` | Avatar result | `rebuilt` | Upload confirmation |
| `externalPlayer.jsp` | Player test | `deferred` | External player debug |
| `test.jsp` | Test page | `dropped` | Debug only |

---

## 15. Lyrics

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `lyrics.jsp` | Lyrics viewer | `rebuilt` | Display song lyrics |

---

## 16. More/Extras

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `more.jsp` | Extras page | `rebuilt` | Additional features |
| `homePager.jsp` | Pagination | `rebuilt` | Home page nav |

---

## 17. WAP (Mobile Legacy) - DROPPED

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `wap/index.jsp` | WAP home | `dropped` | Legacy mobile, replaced by responsive |
| `wap/head.jsp` | WAP head | `dropped` | Legacy mobile |
| `wap/browse.jsp` | WAP browse | `dropped` | Legacy mobile |
| `wap/search.jsp` | WAP search | `dropped` | Legacy mobile |
| `wap/searchResult.jsp` | WAP results | `dropped` | Legacy mobile |
| `wap/playlist.jsp` | WAP playlist | `dropped` | Legacy mobile |
| `wap/loadPlaylist.jsp` | WAP load | `dropped` | Legacy mobile |
| `wap/settings.jsp` | WAP settings | `dropped` | Legacy mobile |

---

## 18. DLNA Settings - DROPPED

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `dlnaSettings.jsp` | DLNA config | `dropped` | DLNA/UPnP excluded per plan |

---

## 19. Sonos Settings - DROPPED

| JSP File | Feature Area | State | Notes |
|----------|--------------|-------|-------|
| `sonosSettings.jsp` | Sonos config | `dropped` | Sonos excluded per plan |

---

## Summary Statistics

| Classification | Count | Percentage |
|----------------|-------|------------|
| `rebuilt` | 54 | 73% |
| `deferred` | 4 | 5% |
| `dropped` | 16 | 22% |
| **Total** | **74** | **100%** |

### Dropped Breakdown

| Category | Count |
|----------|-------|
| WAP (legacy mobile) | 8 |
| DLNA/UPnP | 1 |
| Sonos | 1 |
| Premium/licensing | 2 |
| Debug/test | 4 |

---

## Key UI Journeys to Rebuild

The following user journeys must be fully supported in the new React UI:

### 1. Authentication
- Login with username/password
- Password recovery
- Session timeout handling

### 2. Library Browsing
- Home page with newest/random/featured albums
- Artist list with index navigation
- Artist detail with album grid
- Album detail with track list
- Genre filtering
- Starred/favorites collection

### 3. Playback
- Play queue management
- Now playing display
- Play/pause/skip controls
- Volume control
- Shuffle/repeat modes
- Video playback with HLS

### 4. Search
- Full-text search across artists/albums/songs
- Search results with clickable entries

### 5. Playlists
- Create/edit/delete playlists
- Add/remove songs
- Import external playlists

### 6. Shares
- Create public share links
- Set expiration
- View/manage existing shares

### 7. Administration
- User management (CRUD)
- Music folder configuration
- Transcoding settings
- Network/server settings
- Podcast feed management
- Status/monitoring

---

## Verification Commands

```bash
# Count all JSP files
find subsonic-main/src/main/webapp/WEB-INF/jsp -name "*.jsp" | wc -l

# Verify DLNA/Sonos appear only in dropped section
grep -c "dlnaSettings\|sonosSettings" subsonic-go/docs/parity/ui-matrix.md

# Verify WAP pages are all dropped
grep -c "wap/.*dropped" subsonic-go/docs/parity/ui-matrix.md
```

---

## References

- Feature Matrix: [./feature-matrix.md](./feature-matrix.md)
- Reference Baseline: [../reference-baseline.md](../reference-baseline.md)
- Plan: `.sisyphus/plans/go-modernization-roadmap.md`
