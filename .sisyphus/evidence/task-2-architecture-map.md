# Subsonic Architecture Map

**Generated:** 2026-02-28  
**Evidence Source:** Static analysis of Spring XML configuration and Java source files

---

## 1. Module Inventory

| Module | Type | Purpose | Key Contents |
|--------|------|---------|--------------|
| `subsonic-main` | WAR | Main web application | Controllers, Services, DAOs, Domain, Filters, AJAX |
| `subsonic-rest-api` | XSD | REST API schema | JAXB-generated types in `org.subsonic.restapi` |
| `subsonic-sonos-api` | WSDL | Sonos SOAP API | Generated SOAP types |
| `subsonic-booter` | JAR | Application bootstrap | Standalone launcher |
| `subsonic-assembly` | POM | Distribution assembly | Package configuration |
| `subsonic-installer-*` | - | Platform installers | Debian, RPM, Windows, Mac |
| `subsonic-transcode` | - | Transcoding binaries | FFmpeg, lame, etc. |
| `subsonic-tools` | - | Build tools | Development utilities |

### Code Distribution (Java Files)

| Package | File Count | Description |
|---------|------------|-------------|
| `controller/` | 64 | Spring MVC Controllers |
| `service/` | 44 | Business Logic Services |
| `dao/` | 44 | Data Access Objects + Schema migrations |
| `domain/` | 41 | Domain Entities |
| `ajax/` | 21 | DWR AJAX Services |
| `filter/` | 5 | Servlet Filters |

---

## 2. Request Flow

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                              HTTP REQUEST                                        │
└─────────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────────┐
│  FILTER CHAIN (web.xml:100-222)                                                  │
│  ┌──────────────────┐ ┌───────────────────┐ ┌─────────────────┐                 │
│  │BootstrapVerify   │→│ParameterDecoding  │→│RESTFilter       │                 │
│  │(/*)              │ │(/*)               │ │(/rest/*)        │                 │
│  └──────────────────┘ └───────────────────┘ └─────────────────┘                 │
│  ┌──────────────────┐ ┌───────────────────┐ ┌─────────────────┐                 │
│  │RequestEncoding   │→│CacheFilter/       │→│AcegiFilter      │                 │
│  │(/*)              │ │NoCacheFilter      │ │(/*)             │                 │
│  └──────────────────┘ └───────────────────┘ └─────────────────┘                 │
└─────────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────────┐
│  SERVLET DISPATCH (web.xml:26-88)                                                │
│                                                                                  │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ subsonic (DispatcherServlet)                                            │   │
│  │   ├── *.view          → Spring MVC Controllers                          │   │
│  │   ├── /podcast        → podcastController                               │   │
│  │   ├── /wap            → wapController                                   │   │
│  │   ├── /play.m3u       → m3uController                                   │   │
│  │   ├── /stream/*       → streamController                                │   │
│  │   ├── /rest/*         → restController                                  │   │
│  │   ├── /hls/*          → hlsController                                   │   │
│  │   └── /share/*        → externalPlayerController                        │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                  │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ cxfservlet (CXFServlet)                                                 │   │
│  │   └── /ws/*           → Sonos SOAP endpoints                            │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                  │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ dwr-invoker (DwrServlet)                                                │   │
│  │   └── /dwr/*          → AJAX services                                   │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────────┐
│  CONTROLLER LAYER (subsonic-servlet.xml:7-401)                                   │
│                                                                                  │
│  URL Handler Mapping (subsonic-servlet.xml:415-490)                             │
│  ┌───────────────────────────────────────────────────────────────────────────┐ │
│  │ SimpleUrlHandlerMapping                                                   │ │
│  │   /main.view          → mainController                                   │ │
│  │   /rest/**            → restController (CENTRAL HUB)                     │ │
│  │   /stream/**          → streamController                                 │ │
│  │   /download.view      → downloadController                               │ │
│  │   /playQueue.view     → playQueueController                              │ │
│  │   /search.view        → searchController                                 │ │
│  │   ... (64 controllers total)                                             │ │
│  └───────────────────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────────┐
│  SERVICE LAYER (applicationContext-service.xml:74-228)                          │
│                                                                                  │
│  Core Services (wired via Spring property injection):                           │
│  ┌─────────────────────┐  ┌─────────────────────┐  ┌─────────────────────┐    │
│  │ settingsService     │  │ securityService     │  │ mediaFileService    │    │
│  │ (1477 lines)        │  │ (317 lines)         │  │ (712 lines)         │    │
│  └─────────────────────┘  └─────────────────────┘  └─────────────────────┘    │
│  ┌─────────────────────┐  ┌─────────────────────┐  ┌─────────────────────┐    │
│  │ playerService       │  │ playlistService     │  │ podcastService      │    │
│  │ (346 lines)         │  │ (513 lines)         │  │ (765 lines)         │    │
│  └─────────────────────┘  └─────────────────────┘  └─────────────────────┘    │
│  ┌─────────────────────┐  ┌─────────────────────┐  ┌─────────────────────┐    │
│  │ searchService       │  │ transcodingService  │  │ shareService        │    │
│  │ (615 lines)         │  │ (545 lines)         │  │ (383 lines)         │    │
│  └─────────────────────┘  └─────────────────────┘  └─────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────────┐
│  DAO LAYER (applicationContext-service.xml:7-69)                                │
│                                                                                  │
│  ┌─────────────────────┐  ┌─────────────────────┐  ┌─────────────────────┐    │
│  │ mediaFileDao        │  │ userDao             │  │ playlistDao         │    │
│  │ (621 lines)         │  │ (360 lines)         │  │ (257 lines)         │    │
│  └─────────────────────┘  └─────────────────────┘  └─────────────────────┘    │
│  ┌─────────────────────┐  ┌─────────────────────┐  ┌─────────────────────┐    │
│  │ artistDao           │  │ albumDao            │  │ podcastDao          │    │
│  └─────────────────────┘  └─────────────────────┘  └─────────────────────┘    │
│                                                                                  │
│  Base: AbstractDao → HsqlDaoHelper → DaoHelperFactory                           │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## 3. Service Layer Dependency Graph

```
                    ┌─────────────────────┐
                    │  settingsService    │ ◄─── CENTRAL (66 XML refs, 605 code refs)
                    │  1477 lines         │
                    └─────────┬───────────┘
                              │
          ┌───────────────────┼───────────────────┐
          │                   │                   │
          ▼                   ▼                   ▼
┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐
│ securityService │ │ transcodingSvc  │ │ playerService   │
│ (depends on     │ │ (depends on     │ │ (depends on     │
│  settingsService│ │  settingsService│ │  settingsService│
│  userDao)       │ │  playerService) │ │  transcodingSvc)│
└────────┬────────┘ └────────┬────────┘ └────────┬────────┘
         │                   │                   │
         │    ┌──────────────┼───────────────┐   │
         │    │              │               │   │
         ▼    ▼              ▼               ▼   ▼
┌─────────────────────────────────────────────────────┐
│              mediaFileService                        │
│              (712 lines)                             │
│              Dependencies:                           │
│                - securityService                     │
│                - settingsService                     │
│                - mediaFileDao                        │
│                - albumDao                            │
│                - metaDataParserFactory               │
└─────────────────────────────────────────────────────┘
```

**Key Finding:** `settingsService` is the most central service with 66 references in Spring XML configuration and 605 references across 69 Java files. It acts as a global configuration registry accessed by virtually all other services and controllers.

---

## 4. DAO Layer

### DAO Hierarchy

```
AbstractDao (base class)
    ├── PlayerDao
    ├── MediaFileDao (621 lines - LARGEST)
    ├── ArtistDao
    ├── AlbumDao (369 lines)
    ├── PlaylistDao
    ├── PlayQueueDao
    ├── InternetRadioDao
    ├── RatingDao (aliased as musicFileInfoDao)
    ├── MusicFolderDao
    ├── UserDao (360 lines)
    ├── TranscodingDao
    ├── PodcastDao
    ├── AvatarDao
    ├── ShareDao
    └── BookmarkDao
```

### Database Schema Migration

Located in: `dao/schema/hsql/`  
Schema versions: 25-53 (20 migration classes)

---

## 5. Hotspots by Complexity/Centrality

### 5.1 Controller Hotspots (by line count)

| File | Lines | Evidence | Why Hot |
|------|-------|----------|---------|
| `RESTController.java` | 2520 | Line count | Multi-action REST API controller, 30+ service dependencies |
| `CoverArtController.java` | 731 | Line count | Cover art serving for albums/artists/playlists |
| `StreamController.java` | 447 | Line count | Media streaming with transcoding |
| `DownloadController.java` | 414 | Line count | File download handling |
| `HomeController.java` | 372 | Line count | Main page aggregation |

### 5.2 Service Hotspots

| File | Lines | Centrality | Evidence |
|------|-------|------------|----------|
| `SettingsService.java` | 1477 | **HIGHEST** | 605 code refs, 66 XML refs |
| `PodcastService.java` | 765 | Medium | Podcast feed management |
| `MediaFileService.java` | 712 | High | Core media file operations |
| `SonosService.java` | 686 | Low (external) | Sonos SOAP integration |
| `SearchService.java` | 615 | Medium | Lucene-based search |
| `PlaylistService.java` | 513 | Medium | Playlist CRUD |
| `TranscodingService.java` | 545 | High | On-the-fly transcoding |

### 5.3 DAO Hotspots

| File | Lines | Evidence |
|------|-------|----------|
| `MediaFileDao.java` | 621 | Most complex queries |
| `AlbumDao.java` | 369 | Album metadata |
| `UserDao.java` | 360 | User management |

### 5.4 AJAX Hotspots

| File | Lines | Evidence |
|------|-------|----------|
| `PlayQueueService.java` (ajax) | 736 | Real-time play queue management |

### 5.5 RESTController Dependency Analysis

**Evidence:** `subsonic-servlet.xml:370-401`

RESTController is injected with **30+ dependencies**:
- 6 Controllers: `downloadController`, `streamController`, `hlsController`, `coverArtController`, `avatarController`, `userSettingsController`, `leftController`
- 13 Services: `settingsService`, `securityService`, `playerService`, `mediaFileService`, `lastFmService`, `musicIndexService`, `transcodingService`, `statusService`, `searchService`, `jukeboxService`, `audioScrobblerService`, `playlistService`, `podcastService`, `shareService`, `ratingService`
- 3 AJAX Services: `playQueueService`, `chatService`, `lyricsService`
- 6 DAOs: `mediaFileDao`, `artistDao`, `albumDao`, `bookmarkDao`, `playQueueDao`

---

## 6. External Interface Surfaces

| Endpoint Pattern | Servlet | Controller | Purpose |
|------------------|---------|------------|---------|
| `/rest/*` | subsonic | RESTController | REST API (Subsonic API compatible) |
| `/ws/*` | cxfservlet | SonosService | Sonos SOAP API |
| `/wap/*` | subsonic | WapController | WAP mobile interface |
| `/dwr/*` | dwr-invoker | AJAX services | Direct Web Remoting |
| `*.view` | subsonic | Various | JSP web UI |
| `/stream/*` | subsonic | StreamController | Media streaming |
| `/hls/*` | subsonic | HLSController | HLS video streaming |
| `/share/*` | subsonic | ExternalPlayerController | Shared media links |
| `/podcast` | subsonic | PodcastController | Podcast RSS |

---

## 7. Technology Stack Evidence

| Layer | Technology | Evidence |
|-------|------------|----------|
| Web Framework | Spring MVC 2.5.6 | `subsonic-servlet.xml:5` |
| IOC Container | Spring 2.5.6 | XML bean definitions |
| Security | Acegi Security 1.0.5 | `web.xml:211`, `applicationContext-security.xml` |
| Database | HSQLDB | `HsqlDaoHelper.java`, schema/hsql/ |
| ORM | Spring JdbcTemplate | `AbstractDao.java`, `DaoHelper.java` |
| REST Output | JAXB | `JAXBWriter.java` in controller/ |
| AJAX | DWR (Direct Web Remoting) | `web.xml:39-47` |
| SOAP | Apache CXF | `web.xml:32-37` |
| Template Engine | JSP | `viewResolver` prefix `/WEB-INF/jsp/` |
| Caching | Ehcache | `applicationContext-cache.xml`, `ShutdownListener` in web.xml |

---

## 8. Architectural Patterns Observed

1. **Layered Architecture:** Clear separation of Controller → Service → DAO
2. **Service Locator:** `ServiceLocator.java` provides non-Spring access to services
3. **Template Method:** `AbstractDao` with common CRUD patterns
4. **Multi-Action Controller:** `RESTController` extends `MultiActionController`
5. **Front Controller:** Spring `DispatcherServlet` as single entry point
6. **View Resolver:** `InternalResourceViewResolver` for JSP rendering

---

## 9. Key Files for Future Reference

| Purpose | File Path |
|---------|-----------|
| Servlet mappings | `subsonic-main/src/main/webapp/WEB-INF/web.xml` |
| URL → Controller mapping | `subsonic-main/src/main/webapp/WEB-INF/subsonic-servlet.xml:415-490` |
| Service wiring | `subsonic-main/src/main/webapp/WEB-INF/applicationContext-service.xml` |
| REST API entry point | `controller/RESTController.java` |
| Global configuration | `service/SettingsService.java` |
| Database access | `dao/AbstractDao.java`, `dao/HsqlDaoHelper.java` |
