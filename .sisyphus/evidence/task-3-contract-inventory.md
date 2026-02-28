# Contract Inventory: Externally Visible Surfaces

**Generated:** 2026-02-28
**Subsonic Version:** 5.3 (last open-source release)
**REST Protocol Version:** 1.13.0

---

## 1. URL Routing Map (web.xml)

| Pattern | Servlet | Purpose |
|---------|---------|---------|
| `*.view` | Spring Dispatcher (subsonic) | Web UI pages (JSP views) |
| `/rest/*` | Spring Dispatcher (subsonic) | REST API endpoints |
| `/ws/*` | CXF Servlet (cxfservlet) | Sonos SOAP/WSDL services |
| `/wap` | Spring Dispatcher (subsonic) | WAP mobile interface |
| `/stream/*` | Spring Dispatcher (subsonic) | Media streaming |
| `/hls/*` | Spring Dispatcher (subsonic) | HLS video streaming |
| `/share/*` | Spring Dispatcher (subsonic) | Shared media access |
| `/podcast` | Spring Dispatcher (subsonic) | Podcast feed endpoint |
| `/play.m3u` | Spring Dispatcher (subsonic) | M3U playlist download |
| `/dwr/*` | DWR Servlet (dwr-invoker) | Direct Web Remoting (AJAX) |

---

## 2. REST API Surface (/rest/*)

### 2.1 Protocol Version
- **Version:** 1.13.0 (per `subsonic-rest-api.xsd`)
- **Schema Namespace:** `http://subsonic.org/restapi`
- **Response Format:** XML (JAXB-serialized)

### 2.2 Authentication Parameters

All REST requests require these parameters (processed by `RESTRequestParameterProcessingFilter`):

| Parameter | Required | Description |
|-----------|----------|-------------|
| `u` | Yes | Username |
| `p` | Yes* | Password (plain text or `enc:` + UTF-8 hex-encoded) |
| `s` | Yes* | Salt (for token authentication) |
| `t` | Yes* | Token = `md5(password + salt)` (alternative to `p`) |
| `v` | Yes | Protocol version (e.g., `1.13.0`) |
| `c` | Yes | Client application name/identifier |

*Either `p` OR both `s` and `t` required for password-based or token-based auth respectively.

### 2.3 REST Endpoints (RESTController.java)

#### Browsing Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/ping.view` | GET | (none) | Empty response |
| `/rest/getLicense.view` | GET | (none) | `License` |
| `/rest/getMusicFolders.view` | GET | (none) | `MusicFolders` |
| `/rest/getIndexes.view` | GET | `musicFolderId?`, `ifModifiedSince?` | `Indexes` |
| `/rest/getMusicDirectory.view` | GET | `id` | `Directory` |
| `/rest/getGenres.view` | GET | (none) | `Genres` |
| `/rest/getArtists.view` | GET | (none) | `ArtistsID3` |
| `/rest/getArtist.view` | GET | `id` | `ArtistWithAlbumsID3` |
| `/rest/getAlbum.view` | GET | `id` | `AlbumWithSongsID3` |
| `/rest/getSong.view` | GET | `id` | `Child` |
| `/rest/getVideos.view` | GET | `size?`, `offset?` | `Videos` |

#### Album/Song Lists
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/getAlbumList.view` | GET | `type`, `size?`, `offset?`, `musicFolderId?`, `genre?`, `fromYear?`, `toYear?` | `AlbumList` |
| `/rest/getAlbumList2.view` | GET | `type`, `size?`, `offset?`, `musicFolderId?`, `genre?`, `fromYear?`, `toYear?` | `AlbumList2` |
| `/rest/getRandomSongs.view` | GET | `size?`, `genre?`, `fromYear?`, `toYear?`, `musicFolderId?` | `Songs` |
| `/rest/getSongsByGenre.view` | GET | `genre`, `count?`, `offset?`, `musicFolderId?` | `Songs` |
| `/rest/getNowPlaying.view` | GET | (none) | `NowPlaying` |

#### Search Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/search.view` | GET (DEPRECATED) | `any?`, `artist?`, `album?`, `title?`, `count?`, `offset?` | `SearchResult` |
| `/rest/search2.view` | GET | `query`, `artistCount?`, `artistOffset?`, `albumCount?`, `albumOffset?`, `songCount?`, `songOffset?`, `musicFolderId?` | `SearchResult2` |
| `/rest/search3.view` | GET | `query`, `artistCount?`, `artistOffset?`, `albumCount?`, `albumOffset?`, `songCount?`, `songOffset?`, `musicFolderId?` | `SearchResult3` |

#### Playlist Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/getPlaylists.view` | GET | `username?` | `Playlists` |
| `/rest/getPlaylist.view` | GET | `id` | `PlaylistWithSongs` |
| `/rest/createPlaylist.view` | GET/POST | `playlistId?`, `name?`, `songId[]` | Empty |
| `/rest/updatePlaylist.view` | GET/POST | `playlistId`, `name?`, `comment?`, `public?`, `songIdToAdd[]`, `songIndexToRemove[]` | Empty |
| `/rest/deletePlaylist.view` | GET | `id` | Empty |

#### Media Retrieval Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/stream.view` | GET | `id`, `maxBitRate?`, `format?`, `timeOffset?` | Audio stream |
| `/rest/download.view` | GET | `id` | File download |
| `/rest/hls.view` | GET | `id`, `bitRate?` | HLS manifest |
| `/rest/getCoverArt.view` | GET | `id`, `size?` | Image |
| `/rest/getAvatar.view` | GET | `username` | Image |

#### Starred/Rating Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/star.view` | GET | `id[]`, `albumId[]`, `artistId[]` | Empty |
| `/rest/unstar.view` | GET | `id[]`, `albumId[]`, `artistId[]` | Empty |
| `/rest/getStarred.view` | GET | `musicFolderId?` | `Starred` |
| `/rest/getStarred2.view` | GET | `musicFolderId?` | `Starred2` |
| `/rest/setRating.view` | GET | `id`, `rating` (1-5, 0=remove) | Empty |
| `/rest/getLyrics.view` | GET | `artist?`, `title?` | `Lyrics` |

#### Artist Info Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/getArtistInfo.view` | GET | `id`, `count?`, `includeNotPresent?` | `ArtistInfo` |
| `/rest/getArtistInfo2.view` | GET | `id`, `count?`, `includeNotPresent?` | `ArtistInfo2` |
| `/rest/getSimilarSongs.view` | GET | `id`, `count?` | `SimilarSongs` |
| `/rest/getSimilarSongs2.view` | GET | `id`, `count?` | `SimilarSongs2` |
| `/rest/getTopSongs.view` | GET | `artist`, `count?` | `TopSongs` |

#### Podcast Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/getPodcasts.view` | GET | `includeEpisodes?`, `id?` | `Podcasts` |
| `/rest/getNewestPodcasts.view` | GET | `count?` | `NewestPodcasts` |
| `/rest/refreshPodcasts.view` | GET | (none) | Empty |
| `/rest/createPodcastChannel.view` | GET | `url` | Empty |
| `/rest/deletePodcastChannel.view` | GET | `id` | Empty |
| `/rest/deletePodcastEpisode.view` | GET | `id` | Empty |
| `/rest/downloadPodcastEpisode.view` | GET | `id` | Empty |

#### Jukebox Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/jukeboxControl.view` | GET | `action` (start/stop/skip/add/set/clear/remove/shuffle/setGain/get/status), `id[]?`, `index?`, `offset?`, `gain?` | `JukeboxStatus` or `JukeboxPlaylist` |

#### Share Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/getShares.view` | GET | (none) | `Shares` |
| `/rest/createShare.view` | GET | `id[]`, `description?`, `expires?` | `Shares` |
| `/rest/updateShare.view` | GET | `id`, `description?`, `expires?` | Empty |
| `/rest/deleteShare.view` | GET | `id` | Empty |

#### User Management Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/getUser.view` | GET | `username` | `User` |
| `/rest/getUsers.view` | GET | (none) | `Users` |
| `/rest/createUser.view` | GET | `username`, `password`, `email`, `ldapAuthenticated?`, `adminRole?`, `commentRole?`, `coverArtRole?`, `downloadRole?`, `streamRole?`, `uploadRole?`, `jukeboxRole?`, `podcastRole?`, `settingsRole?`, `shareRole?`, `musicFolderId[]?` | Empty |
| `/rest/updateUser.view` | GET | `username`, `password?`, `email?`, `ldapAuthenticated?`, `adminRole?`, `commentRole?`, `coverArtRole?`, `downloadRole?`, `streamRole?`, `uploadRole?`, `jukeboxRole?`, `podcastRole?`, `settingsRole?`, `shareRole?`, `maxBitRate?`, `musicFolderId[]?` | Empty |
| `/rest/deleteUser.view` | GET | `username` | Empty |
| `/rest/changePassword.view` | GET | `username`, `password` | Empty |

#### Bookmark/PlayQueue Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/getBookmarks.view` | GET | (none) | `Bookmarks` |
| `/rest/createBookmark.view` | GET | `id`, `position`, `comment?` | Empty |
| `/rest/deleteBookmark.view` | GET | `id` | Empty |
| `/rest/getPlayQueue.view` | GET | (none) | `PlayQueue` |
| `/rest/savePlayQueue.view` | GET | `id[]`, `current?`, `position?`, `c` (client) | Empty |

#### Chat/Scrobbling Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/getChatMessages.view` | GET | `since?` | `ChatMessages` |
| `/rest/addChatMessage.view` | GET | `message` | Empty |
| `/rest/scrobble.view` | GET | `id[]`, `time[]?`, `submission?` | Empty |

#### Internet Radio Endpoints
| Endpoint | Method | Parameters | Response Type |
|----------|--------|------------|---------------|
| `/rest/getInternetRadioStations.view` | GET | (none) | `InternetRadioStations` |

### 2.4 REST Response Schema

Response envelope structure (XSD):
```xml
<subsonic-response status="ok|failed" version="X.Y.Z">
  <!-- One of many response types -->
</subsonic-response>
```

Error response structure:
```xml
<subsonic-response status="failed" version="X.Y.Z">
  <error code="N" message="..."/>
</subsonic-response>
```

Error codes (RESTController.ErrorCode):
| Code | Name | Description |
|------|------|-------------|
| 0 | GENERIC | A generic error |
| 10 | MISSING_PARAMETER | Required parameter is missing |
| 20 | PROTOCOL_MISMATCH_CLIENT_TOO_OLD | Client must upgrade |
| 30 | PROTOCOL_MISMATCH_SERVER_TOO_OLD | Server must upgrade |
| 40 | NOT_AUTHENTICATED | Wrong username or password |
| 50 | NOT_AUTHORIZED | User is not authorized |
| 60 | NOT_LICENSED | Trial period expired |
| 70 | NOT_FOUND | Requested data was not found |

---

## 3. Sonos SOAP API Surface (/ws/*)

### 3.1 WSDL Definition
- **Location:** `subsonic-sonos-api/src/main/resources/sonos-1.1.wsdl`
- **Namespace:** `http://www.sonos.com/Services/1.1`
- **Protocol:** SOAP 1.1 over HTTP
- **Endpoint:** `/ws/*` (CXF Servlet)

### 3.2 SOAP Operations

| Operation | Purpose | Input | Output |
|-----------|---------|-------|--------|
| `getSessionId` | Authenticate user | username, password | sessionId |
| `getMetadata` | Browse content tree | id, index, count, recursive? | mediaList |
| `getExtendedMetadata` | Get detailed item info | id | extendedMetadata |
| `getExtendedMetadataText` | Get text metadata | id, type | text |
| `getMediaMetadata` | Get track metadata | id | mediaMetadata |
| `getMediaURI` | Get streaming URL | id, action?, secondsSinceExplicit? | URI, httpHeaders?, uriTimeout? |
| `getLastUpdate` | Poll for changes | (none) | lastUpdate (catalog, favorites) |
| `search` | Search content | id, term, index, count | mediaList |
| `getScrollIndices` | Get alphabetical index | id | comma-separated index list |
| `rateItem` | Rate content | id, rating | itemRating |
| `createItem` | Add to favorites | favorite (id) | id |
| `deleteItem` | Remove from favorites | favorite (id) | (empty) |
| `reportStatus` | Report playback error | id, errorCode, message | (empty) |
| `setPlayedSeconds` | Report play time | id, seconds | (empty) |
| `reportPlaySeconds` | Report play time (with interval) | id, seconds | reportPlaySecondsResult |
| `reportPlayStatus` | Report playback status | id, status | (empty) |
| `reportAccountAction` | Account event notification | type | (empty) |
| `getDeviceLinkCode` | Device pairing | householdId | regUrl, linkCode, showLinkCode |
| `getDeviceAuthToken` | Complete device pairing | householdId, linkCode, linkDeviceId? | authToken, privateKey |
| `getStreamingMetadata` | Live stream metadata | id, startTime, duration | segmentMetadataList |
| `getContentKey` | DRM content key | id, uri? | contentKey |
| `createContainer` | Create playlist | containerType, title, parentId, seedId | createContainerResult |
| `addToContainer` | Add to playlist | id, parentId, index, updateId | addToContainerResult |
| `renameContainer` | Rename playlist | id, title | renameContainerResult |
| `deleteContainer` | Delete playlist | id | deleteContainerResult |
| `removeFromContainer` | Remove from playlist | id, indices, updateId | removeFromContainerResult |
| `reorderContainer` | Reorder playlist | id, from, to, updateId | reorderContainerResult |

### 3.3 SOAP Headers

All operations receive standard headers:
- **credentials**: Contains sessionId OR login (username/password) OR loginToken (token/key/householdId)
- **context**: Contains timeZone?, zones?, location?

### 3.4 Sonos Item Types

| Type | Description |
|------|-------------|
| `artist` | Artist container |
| `album` | Album container |
| `genre` | Genre container |
| `playlist` | User playlist |
| `track` | Audio track |
| `search` | Search container |
| `stream` | Live stream |
| `show` | Podcast show |
| `program` | Radio program |
| `favorites` | User favorites root |
| `favorite` | Single favorite item |
| `collection` | Generic collection |
| `container` | Generic container |
| `albumList` | Album list |
| `trackList` | Track list |
| `streamList` | Stream list |
| `artistTrackList` | Artist track list |
| `other` | Other type |

---

## 4. WAP Mobile Interface (/wap)

### 4.1 WAP Controller Endpoints (WapController.java)

| Endpoint | Purpose | Parameters |
|----------|---------|------------|
| `/wap` or `/wap/index.view` | Browse music index | `index?` (filter by letter) |
| `/wap/browse.view` | Browse directory | `path` |
| `/wap/playlist.view` | View/control playlist | `play?`, `add?`, `skip?`, `clear?`, `load?`, `random?`, `id?` |
| `/wap/loadPlaylist.view` | Load saved playlist | (none - lists available) |
| `/wap/search.view` | Search form | (none) |
| `/wap/searchResult.view` | Search results | `query` |
| `/wap/settings.view` | Player settings | (none) |
| `/wap/selectPlayer.view` | Select active player | `playerId` |

### 4.2 WAP Response Format
- JSP views in `/WEB-INF/views/wap/`
- Minimal HTML for mobile browsers
- Session-based player selection

---

## 5. Web UI Routes (*.view)

### 5.1 Controller Mappings

Web UI controllers handle `*.view` routes. Key controllers include:

| Controller | Routes | Purpose |
|------------|--------|---------|
| `HomeController` | `/home.view` | Main dashboard |
| `LeftController` | `/left.view` | Navigation tree |
| `RightController` | `/right.view` | Content pane |
| `PlayQueueController` | `/playQueue.view` | Play queue management |
| `SearchController` | `/search.view` | Search interface |
| `PlaylistController` | `/playlist.view` | Playlist editor |
| `PlaylistsController` | `/playlists.view` | Playlist list |
| `StarredController` | `/starred.view` | Starred items |
| `PodcastController` | `/podcast.view` | Podcast player |
| `PodcastChannelsController` | `/podcastChannels.view` | Podcast list |
| `PodcastChannelController` | `/podcastChannel.view` | Single podcast |
| `MoreController` | `/more.view` | Additional features |
| `SettingsController` | `/settings.view` | Settings pages |
| `StatusController` | `/status.view` | Server status |
| `HelpController` | `/help.view` | Help pages |
| `TopController` | `/top.view` | Top frame |
| `NowPlayingController` | `/nowPlaying.view` | Now playing |
| `VideoPlayerController` | `/videoPlayer.view` | Video player |
| `UploadController` | `/upload.view` | File upload |
| `DownloadController` | `/download.view` | File download |
| `CoverArtController` | `/coverArt.view` | Cover art images |
| `StreamController` | `/stream.view` | Media streaming |
| `HLSController` | `/hls.view` | HLS streaming |
| `DBController` | `/db.view` | Database info |

### 5.2 Settings Controllers (Admin)
| Controller | Route | Purpose |
|------------|-------|---------|
| `GeneralSettingsController` | `/generalSettings.view` | General config |
| `AdvancedSettingsController` | `/advancedSettings.view` | Advanced config |
| `PersonalSettingsController` | `/personalSettings.view` | User preferences |
| `UserSettingsController` | `/userSettings.view` | User management |
| `MusicFolderSettingsController` | `/musicFolderSettings.view` | Music folders |
| `NetworkSettingsController` | `/networkSettings.view` | Network config |
| `PlayerSettingsController` | `/playerSettings.view` | Player config |
| `TranscodingSettingsController` | `/transcodingSettings.view` | Transcoding |
| `InternetRadioSettingsController` | `/internetRadioSettings.view` | Radio stations |
| `PodcastSettingsController` | `/podcastSettings.view` | Podcast settings |
| `DLNASettingsController` | `/dlnaSettings.view` | DLNA/UPnP |
| `SonosSettingsController` | `/sonosSettings.view` | Sonos config |
| `PremiumSettingsController` | `/premiumSettings.view` | License/premium |
| `PasswordSettingsController` | `/passwordSettings.view` | Password change |
| `ShareSettingsController` | `/shareSettings.view` | Sharing config |
| `AvatarController` | `/avatar.view` | User avatars |
| `AvatarUploadController` | `/avatarUpload.view` | Avatar upload |

---

## 6. DWR AJAX Surface (/dwr/*)

### 6.1 Purpose
Direct Web Remoting (DWR) allows JavaScript to call Java methods directly from the browser.

### 6.2 Configuration
- Servlet: `org.directwebremoting.servlet.DwrServlet`
- Cross-domain session security: disabled (`crossDomainSessionSecurity=false`)

### 6.3 DWR Services (from imports in RESTController)
| Service | Purpose |
|---------|---------|
| `ChatService` | Real-time chat messages |
| `LyricsService` | Lyrics retrieval |
| `PlayQueueService` | Play queue manipulation |

---

## 7. Special Endpoints

### 7.1 Media Streaming
| Endpoint | Purpose | Parameters |
|----------|---------|------------|
| `/stream/*` | Audio/video streaming | `id`, `maxBitRate?`, `format?`, `timeOffset?` |
| `/hls/*` | HLS video segments | `id`, `bitRate?` |
| `/play.m3u` | M3U playlist download | `playlist?`, `player?` |

### 7.2 Sharing
| Endpoint | Purpose | Parameters |
|----------|---------|------------|
| `/share/*` | Public shared media access | Share token in path |

### 7.3 Podcast
| Endpoint | Purpose |
|----------|---------|
| `/podcast` | RSS/Atom podcast feed |

---

## 8. Compatibility Constraints

### 8.1 REST API Constraints
1. **Protocol Version Compatibility**
   - Server major > client major → error 20 (CLIENT_TOO_OLD)
   - Server major < client major → error 30 (SERVER_TOO_OLD)
   - Server minor < client minor → error 30 (SERVER_TOO_OLD)
   
2. **Authentication Compatibility**
   - Must support both password (`p`) and token (`s`+`t`) authentication
   - Password can be hex-encoded with `enc:` prefix
   - Token auth: `t = md5(password + salt)`

3. **Backward Compatibility**
   - All existing REST endpoints must remain functional
   - Response XML schema must maintain backward compatibility
   - New optional fields can be added; required fields cannot be removed

4. **ID Format Compatibility**
   - Supports both numeric IDs and path-based hex-encoded IDs
   - `CoverArtController` special prefixes: `al-` (album), `ar-` (artist), `pl-` (playlist), `pod-` (podcast)

### 8.2 Sonos SOAP Constraints
1. **WSDL Contract**
   - Must conform to Sonos Music API 1.1 specification
   - All 26 SOAP operations must remain functional
   - Response structures defined by WSDL cannot change

2. **Credential Handling**
   - Supports sessionId, login (user/pass), and loginToken authentication
   - Device linking flow must be preserved

3. **Content Keys**
   - DRM support via `getContentKey` operation
   - AES/CBC/PKCS#7 encryption algorithm

### 8.3 WAP Interface Constraints
1. **Session-Based State**
   - Player selection stored in HTTP session
   - Session-based authentication required

2. **Minimal Browser Support**
   - Must support legacy WAP/mobile browsers
   - Simple HTML without JavaScript dependency

### 8.4 Web UI Constraints
1. **JSP View Dependencies**
   - All `*.view` routes mapped to JSP templates
   - View resolution via Spring MVC InternalResourceViewResolver

2. **Acegi Security Filter Chain**
   - All routes protected by `AcegiFilter` (FilterToBeanProxy)
   - Session-based authentication for web UI

3. **Filter Chain Order**
   1. BootstrapVerificationFilter
   2. ParameterDecodingFilter
   3. RESTFilter (for `/rest/*` only)
   4. RequestEncodingFilter (UTF-8)
   5. CacheFilter/NoCacheFilter (path-specific)
   6. AcegiFilter (authentication)

---

## 9. Summary

### External Surface Count
| Surface Type | Endpoint Count |
|--------------|----------------|
| REST API | ~65 endpoints |
| Sonos SOAP | 26 operations |
| WAP Mobile | 8 routes |
| Web UI | ~50+ routes |
| DWR AJAX | ~5 services |
| Special | 4 endpoints |

### Critical Compatibility Notes
1. **REST API version 1.13.0** - clients expect this exact version string
2. **Sonos WSDL 1.1** - Sonos devices require exact contract compliance
3. **No breaking changes** - any modification must maintain backward compatibility
4. **Authentication flow** - both password and token auth must work for all clients
