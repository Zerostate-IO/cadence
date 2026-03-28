# Feature Scope and Parity Matrix

**Status**: Active  
**Created**: 2026-03-26  
**Purpose**: Complete classification of all legacy REST and streaming surfaces into roadmap buckets for the Go rebuild.

---

## Classification Rationale

This matrix classifies every endpoint from `RESTController.java` and `StreamController.java` into one of four buckets:

| Bucket | Definition |
|--------|------------|
| `v1-core` | Essential endpoints required for a usable music server. Implemented in Wave 3 (Tasks 9-11). |
| `v1-late-wave` | Important but non-blocking endpoints. Implemented in Wave 3-5 (Tasks 10, 15). |
| `future` | Post-v1 capabilities that may be added later. Not blocking for initial cutover. |
| `dropped` | Explicitly excluded surfaces that will NOT be implemented in Go. |

**Classification Heuristics**:
- Browse/search/stream/download are `v1-core` (essential for any music server)
- User management, playlists, shares, bookmarks are `v1-core` (core user features)
- Podcasts, internet radio, lyrics are `v1-late-wave` (auxiliary but useful)
- Jukebox is `future` (requires local audio hardware, niche use case)
- DLNA/UPnP and Sonos are `dropped` (explicit plan exclusion)

---

## 1. System and License

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `ping` | GET/POST | `v1-core` | Y | N | N | Health check, essential for clients |
| `getLicense` | GET/POST | `v1-core` | Y | Y | N | Required for client compatibility |

---

## 2. Library Browsing (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getMusicFolders` | GET/POST | `v1-core` | Y | Y | N | Root library structure |
| `getIndexes` | GET/POST | `v1-core` | Y | Y | N | Artist/album index (legacy format) |
| `getMusicDirectory` | GET/POST | `v1-core` | Y | Y | N | Directory contents (legacy format) |
| `getGenres` | GET/POST | `v1-core` | Y | Y | N | Genre listing |
| `getSongsByGenre` | GET/POST | `v1-core` | Y | Y | N | Songs filtered by genre |
| `getArtists` | GET/POST | `v1-core` | Y | Y | N | ID3 artist index |
| `getArtist` | GET/POST | `v1-core` | Y | Y | N | ID3 artist details with albums |
| `getAlbum` | GET/POST | `v1-core` | Y | Y | N | ID3 album details with songs |
| `getSong` | GET/POST | `v1-core` | Y | Y | N | Single song metadata |

---

## 3. Search (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `search` | GET/POST | `v1-core` | Y | Y | N | Legacy search (deprecated but clients use it) |
| `search2` | GET/POST | `v1-core` | Y | Y | N | Structured search (artist/album/song) |
| `search3` | GET/POST | `v1-core` | Y | Y | N | ID3 search (artist/album/song) |

---

## 4. Album Lists (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getAlbumList` | GET/POST | `v1-core` | Y | Y | N | Legacy album list (newest/random/starred etc.) |
| `getAlbumList2` | GET/POST | `v1-core` | Y | Y | N | ID3 album list |
| `getRandomSongs` | GET/POST | `v1-core` | Y | Y | N | Random song selection |
| `getVideos` | GET/POST | `v1-core` | Y | Y | N | Video library listing |

---

## 5. Now Playing and Scrobbling (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getNowPlaying` | GET/POST | `v1-core` | Y | Y | N | Current play status across users |
| `scrobble` | GET/POST | `v1-core` | Y | Y | N | Submit play status, increment play count |

---

## 6. Streaming and Download (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `stream` | GET/POST | `v1-core` | Y | N | Y | Media streaming with transcoding support |
| `download` | GET/POST | `v1-core` | Y | N | Y | File download (no transcoding) |
| `hls` | GET/POST | `v1-core` | Y | N | Y | HLS video segmentation |
| `getCoverArt` | GET/POST | `v1-core` | Y | N | Y | Cover art images |
| `getAvatar` | GET/POST | `v1-core` | Y | N | Y | User avatar images |

**StreamController Behaviors to Preserve**:
- HTTP range request handling (`Range: bytes=0-1023`)
- Content-Type negotiation based on `suffix`/`format` parameters
- Transcoding pipeline integration (`maxBitRate`, `format`)
- HLS segment generation for video
- ShoutCast metadata injection (ICY headers)
- Video transcoding settings (`size`, `timeOffset`, `duration`)
- Podcast playlist streaming

---

## 7. Playlists (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getPlaylists` | GET/POST | `v1-core` | Y | Y | N | List user playlists |
| `getPlaylist` | GET/POST | `v1-core` | Y | Y | N | Playlist with songs |
| `createPlaylist` | GET/POST | `v1-core` | Y | Y | N | Create or update playlist |
| `updatePlaylist` | GET/POST | `v1-core` | Y | Y | N | Modify playlist metadata/songs |
| `deletePlaylist` | GET/POST | `v1-core` | Y | Y | N | Delete playlist |

---

## 8. Play Queue (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getPlayQueue` | GET/POST | `v1-core` | Y | Y | N | Saved play queue state |
| `savePlayQueue` | GET/POST | `v1-core` | Y | Y | N | Persist play queue state |

---

## 9. Starred/Rating (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `star` | GET/POST | `v1-core` | Y | Y | N | Star artists/albums/songs |
| `unstar` | GET/POST | `v1-core` | Y | Y | N | Unstar artists/albums/songs |
| `getStarred` | GET/POST | `v1-core` | Y | Y | N | Get starred items (legacy format) |
| `getStarred2` | GET/POST | `v1-core` | Y | Y | N | Get starred items (ID3 format) |
| `setRating` | GET/POST | `v1-core` | Y | Y | N | Rate media file (1-5 stars) |

---

## 10. Bookmarks (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getBookmarks` | GET/POST | `v1-core` | Y | Y | N | List user bookmarks |
| `createBookmark` | GET/POST | `v1-core` | Y | Y | N | Create playback position bookmark |
| `deleteBookmark` | GET/POST | `v1-core` | Y | Y | N | Remove bookmark |

---

## 11. Shares (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getShares` | GET/POST | `v1-core` | Y | Y | N | List user shares |
| `createShare` | GET/POST | `v1-core` | Y | Y | N | Create public share link |
| `updateShare` | GET/POST | `v1-core` | Y | Y | N | Modify share settings |
| `deleteShare` | GET/POST | `v1-core` | Y | Y | N | Remove share |

---

## 12. User Management (v1-core)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getUser` | GET/POST | `v1-core` | Y | Y | N | Get user details |
| `getUsers` | GET/POST | `v1-core` | Y | Y | N | List all users (admin) |
| `createUser` | GET/POST | `v1-core` | Y | Y | N | Create new user (admin) |
| `updateUser` | GET/POST | `v1-core` | Y | Y | N | Modify user settings (admin) |
| `deleteUser` | GET/POST | `v1-core` | Y | Y | N | Delete user (admin) |
| `changePassword` | GET/POST | `v1-core` | Y | Y | N | Change user password |

---

## 13. Podcasts (v1-late-wave)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getPodcasts` | GET/POST | `v1-late-wave` | Y | Y | N | List podcast channels/episodes |
| `getNewestPodcasts` | GET/POST | `v1-late-wave` | Y | Y | N | Recent episodes across channels |
| `refreshPodcasts` | GET/POST | `v1-late-wave` | Y | Y | N | Refresh all podcast feeds |
| `createPodcastChannel` | GET/POST | `v1-late-wave` | Y | Y | N | Add new podcast feed |
| `deletePodcastChannel` | GET/POST | `v1-late-wave` | Y | Y | N | Remove podcast channel |
| `deletePodcastEpisode` | GET/POST | `v1-late-wave` | Y | Y | N | Remove podcast episode |
| `downloadPodcastEpisode` | GET/POST | `v1-late-wave` | Y | Y | N | Trigger episode download |

---

## 14. Internet Radio (v1-late-wave)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getInternetRadioStations` | GET/POST | `v1-late-wave` | Y | Y | N | List configured radio stations |

---

## 15. Chat (v1-late-wave)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getChatMessages` | GET/POST | `v1-late-wave` | Y | Y | N | List chat messages |
| `addChatMessage` | GET/POST | `v1-late-wave` | Y | Y | N | Post chat message |

---

## 16. Lyrics (v1-late-wave)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getLyrics` | GET/POST | `v1-late-wave` | Y | Y | N | Fetch lyrics (external service) |

---

## 17. Last.fm Integration (v1-late-wave)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `getArtistInfo` | GET/POST | `v1-late-wave` | Y | Y | N | Artist biography, similar artists |
| `getArtistInfo2` | GET/POST | `v1-late-wave` | Y | Y | N | ID3 artist info |
| `getSimilarSongs` | GET/POST | `v1-late-wave` | Y | Y | N | Similar songs via Last.fm |
| `getSimilarSongs2` | GET/POST | `v1-late-wave` | Y | Y | N | ID3 similar songs |
| `getTopSongs` | GET/POST | `v1-late-wave` | Y | Y | N | Top songs for artist |

---

## 18. Video Player (v1-late-wave)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `videoPlayer` | GET/POST | `v1-late-wave` | Y | N | Y | Embedded video player page |

---

## 19. Jukebox (future)

| Endpoint | Method | Classification | API | Data | Streaming | Notes |
|----------|--------|----------------|-----|------|-----------|-------|
| `jukeboxControl` | GET/POST | `future` | Y | Y | N | Local audio hardware control |

**Rationale**: Jukebox mode requires direct access to local audio hardware on the server machine. This is a niche use case that doesn't fit the containerized deployment model. Can be revisited post-v1 if requested.

---

## 20. Dropped Surfaces

The following surfaces are **explicitly excluded** from the Go rebuild per the modernization plan:

### 20.1 DLNA/UPnP (dropped)

| Component | Path | Notes |
|-----------|------|-------|
| `UPnPService.java` | `subsonic-main/src/main/java/.../service/` | UPnP router discovery |
| `FolderBasedContentDirectory.java` | `subsonic-main/src/main/java/.../service/upnp/` | DLNA content directory |
| `SubsonicContentDirectory.java` | `subsonic-main/src/main/java/.../service/upnp/` | DLNA content mapping |
| `ClingRouter.java` | `subsonic-main/src/main/java/.../service/upnp/` | Cling UPnP library |
| `MSMediaReceiverRegistrarService.java` | `subsonic-main/src/main/java/.../service/upnp/` | Windows Media Center |
| `DLNASettingsController.java` | `subsonic-main/src/main/java/.../controller/` | DLNA settings UI |
| `dlnaSettings.jsp` | `subsonic-main/src/main/webapp/WEB-INF/jsp/` | DLNA settings page |

**Rationale**: DLNA/UPnP is a complex protocol with declining client support. Modern clients use the Subsonic REST API directly.

### 20.2 Sonos (dropped)

| Component | Path | Notes |
|-----------|------|-------|
| `SonosService.java` | `subsonic-main/src/main/java/.../service/` | Sonos integration service |
| `SonosHelper.java` | `subsonic-main/src/main/java/.../service/sonos/` | Sonos API adapter |
| `SonosSoapFault.java` | `subsonic-main/src/main/java/.../service/sonos/` | SOAP error handling |
| `SonosServiceRegistration.java` | `subsonic-main/src/main/java/.../service/sonos/` | Sonos device registration |
| `SonosFaultInterceptor.java` | `subsonic-main/src/main/java/.../service/sonos/` | SOAP fault handling |
| `AlbumList.java` | `subsonic-main/src/main/java/.../service/sonos/` | Sonos album listing |
| `SonosSettingsController.java` | `subsonic-main/src/main/java/.../controller/` | Sonos settings UI |
| `sonosSettings.jsp` | `subsonic-main/src/main/webapp/WEB-INF/jsp/` | Sonos settings page |
| `sonos/*.xml` | `subsonic-main/src/main/webapp/sonos/` | Sonos presentation maps |
| `SonosGoldenFixtureTest.java` | `subsonic-main/src/test/java/.../contract/` | Sonos contract tests |
| `subsonic-sonos-api/` | Module | Sonos SOAP API definitions |

**Rationale**: Sonos integration is complex, requires ongoing maintenance for protocol changes, and modern Sonos devices can use generic media servers or the Subsonic API via third-party skills.

---

## Summary Statistics

| Classification | Count | Percentage |
|----------------|-------|------------|
| `v1-core` | 50 | 74% |
| `v1-late-wave` | 17 | 25% |
| `future` | 1 | 1% |
| `dropped` | 2 (endpoint families) | — |
| **Total API Endpoints** | **68** | **100%** |

**Classification Note**: The RESTController has 69 public methods handling HTTP requests. One is excluded:
- `error()` - Helper method for error responses, not a client-callable endpoint

**Dropped Surfaces**: DLNA/UPnP and Sonos integrations (see §20) are explicitly excluded per plan and documented in the dropped section.

---

## Verification

The following script automates endpoint inventory verification:

```bash
#!/bin/bash
# verify-parity-matrix.sh - Automated verification of feature-matrix coverage
# Usage: bash subsonic-go/docs/parity/verify-parity-matrix.sh

cd /Users/legend/projects/subsonic

# 1. Count actual API endpoints from RESTController (public handlers with HTTP params)
CONTROLLER_COUNT=$(grep "HttpServletRequest request, HttpServletResponse response" \
  subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java | \
  grep -v "private void" | \
  grep -v "public void error(" | \
  wc -l | tr -d ' ')

# 2. Count classified API endpoints in matrix (table rows only, not script comments)
# Match lines like: | `endpointName` | GET/POST | ... | (endpoint names may include digits like search2)
MATRIX_COUNT=$(grep -cE "^\| \`[a-zA-Z0-9]+\` \| GET/POST \|" subsonic-go/docs/parity/feature-matrix.md)

# 3. Verify DLNA/Sonos appear only in dropped section
DROPPED_ONLY=true
if grep -qE "DLNA|UPnP|Sonos" subsonic-go/docs/parity/feature-matrix.md | grep -v "dropped"; then
  DROPPED_ONLY=false
fi

echo "=== Parity Matrix Verification ==="
echo "Controller endpoints:  $CONTROLLER_COUNT"
echo "Matrix endpoints:      $MATRIX_COUNT"
echo "DLNA/Sonos dropped:    $DROPPED_ONLY"

# 4. Fail if mismatch
if [ "$CONTROLLER_COUNT" != "$MATRIX_COUNT" ]; then
  echo "FAIL: Endpoint count mismatch! (expected: $CONTROLLER_COUNT, got: $MATRIX_COUNT)"
  exit 1
fi

# 5. Verify dropped surfaces don't appear as retained
if grep -E "DLNA|UPnP|Sonos" subsonic-go/docs/parity/feature-matrix.md | \
   grep -qE "\`v1-core\`|\`v1-late-wave\`|\`future\`"; then
  echo "FAIL: Dropped surfaces appear in retained classifications!"
  exit 1
fi

echo "PASS: Parity matrix verification complete"
```

Run with:
```bash
bash -c "$(sed -n '/^```bash$/,/^```$/p' subsonic-go/docs/parity/feature-matrix.md | sed '1d;\$d')"
```

---

## References

- Reference Baseline: [../reference-baseline.md](../reference-baseline.md)
- Plan: `.sisyphus/plans/go-modernization-roadmap.md`
- XSD Schema: `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd`
