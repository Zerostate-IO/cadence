# Authentication & Session Invariants

**Source Analysis Date**: 2026-02-28
**Subsonic Version**: 5.3 (last open-source release)
**Security Framework**: Acegi Security 1.0.5 (pre-Spring Security)

---

## 1. Filter Chain Per Path Type

**File**: `applicationContext-security.xml:13-24`

| Path Pattern | Filter Chain |
|--------------|--------------|
| `/wap**` | httpSessionContextIntegrationFilter, logoutFilter, basicProcessingFilter, securityContextHolderAwareRequestFilter, rememberMeProcessingFilter, anonymousProcessingFilter, basicExceptionTranslationFilter, filterInvocationInterceptor |
| `/podcastChannel**` | httpSessionContextIntegrationFilter, logoutFilter, **authenticationProcessingFilter**, basicProcessingFilter, securityContextHolderAwareRequestFilter, rememberMeProcessingFilter, anonymousProcessingFilter, exceptionTranslationFilter, filterInvocationInterceptor |
| `/podcast**` | httpSessionContextIntegrationFilter, logoutFilter, basicProcessingFilter, securityContextHolderAwareRequestFilter, rememberMeProcessingFilter, anonymousProcessingFilter, basicExceptionTranslationFilter, filterInvocationInterceptor |
| `/rest/**` | httpSessionContextIntegrationFilter, logoutFilter, basicProcessingFilter, **restRequestParameterProcessingFilter**, securityContextHolderAwareRequestFilter, rememberMeProcessingFilter, anonymousProcessingFilter, basicExceptionTranslationFilter, filterInvocationInterceptor |
| `/**` (default) | httpSessionContextIntegrationFilter, logoutFilter, **authenticationProcessingFilter**, basicProcessingFilter, securityContextHolderAwareRequestFilter, rememberMeProcessingFilter, anonymousProcessingFilter, exceptionTranslationFilter, filterInvocationInterceptor |

**Key Observations**:
- REST path (`/rest/**`) uses `restRequestParameterProcessingFilter` instead of `authenticationProcessingFilter`
- REST path uses `basicExceptionTranslationFilter` (401 response) vs `exceptionTranslationFilter` (redirect to login)
- WAP and podcast paths skip form-based auth, relying on basic auth or session

---

## 2. REST Parameter Authentication (`u/p` and `s/t`)

**File**: `RESTRequestParameterProcessingFilter.java:82-98`

### Required Parameters for REST

| Parameter | Name | Required | Notes |
|-----------|------|----------|-------|
| `u` | username | Yes* | Trimmed, null if empty |
| `p` | password | Yes* | Can be plain text or `enc:` + hex-encoded |
| `s` | salt | Yes** | Used with `t` for token auth |
| `t` | token | Yes** | MD5 hash of password + salt |
| `v` | version | Yes | API version string |
| `c` | client | Yes | Client identifier string |

*Username and credentials not required if previously authenticated (e.g., via Basic Auth)
**Either `p` OR both `s` and `t` must be present

### u/p (Password) Auth Flow

**File**: `RESTRequestParameterProcessingFilter.java:82-84, 157-166`

1. Extract `u` (username) from request parameter
2. Extract `p` (password) from request parameter
3. If password starts with `enc:`, decode UTF-8 hex (lines 180-192)
4. Create `UsernamePasswordAuthenticationToken`
5. Authenticate via `authenticationManager`
6. On success: set authentication in `SecurityContextHolder`
7. On failure: return `NOT_AUTHENTICATED` error

### s/t (Token) Auth Flow

**File**: `RESTRequestParameterProcessingFilter.java:84-85, 144-155`

1. Extract `s` (salt) from request parameter
2. Extract `t` (token) from request parameter
3. Look up user by username via `securityService.getUserByName()`
4. Calculate expected token: `md5(user.password + salt)`
5. Compare expected token with provided token
6. If match: set password to user's stored password and proceed with standard auth
7. If no match: return `NOT_AUTHENTICATED` error

**Security Note**: Token auth reveals that stored passwords are MD5-hashed. The token calculation `md5(storedPassword + salt)` effectively creates a double-MD5 hash when original password was hashed on storage.

---

## 3. API Version Validation (`v`)

**File**: `RESTRequestParameterProcessingFilter.java:123-135`

```
Version format: major.minor (e.g., "1.12")
```

| Condition | Error Code |
|-----------|------------|
| server.major > client.major | `PROTOCOL_MISMATCH_CLIENT_TOO_OLD` |
| server.major < client.major | `PROTOCOL_MISMATCH_SERVER_TOO_OLD` |
| server.major == client.major AND server.minor < client.minor | `PROTOCOL_MISMATCH_SERVER_TOO_OLD` |
| server.major == client.major AND server.minor >= client.minor | OK (no error) |

**Implementation**:
```java
// Line 124-125
Version serverVersion = new Version(jaxbWriter.getRestProtocolVersion());
Version clientVersion = new Version(version);
```

---

## 4. Client Requirement (`c`)

**File**: `RESTRequestParameterProcessingFilter.java:87, 96-98`

- Client parameter is mandatory for all REST requests
- If missing: returns `MISSING_PARAMETER` error
- Used in license check logging (line 176)

---

## 5. License Check

**File**: `RESTRequestParameterProcessingFilter.java:108-110, 171-178`

After successful authentication, the filter checks license validity:

1. Retrieve `LicenseInfo` from `settingsService.getLicenseInfo()`
2. If `licenseInfo.isLicenseOrTrialValid()` returns false:
   - Log: "REST access for client '[client]' has expired."
   - Return `NOT_LICENSED` error

---

## 6. Role Constraints

### User Role Model

**File**: `User.java:39-49`

| Role Field | Role Name | Description |
|------------|-----------|-------------|
| `isAdminRole` | `admin` | Full administrative access |
| `isSettingsRole` | `settings` | Personal settings access |
| `isDownloadRole` | `download` | Download files |
| `isUploadRole` | `upload` | Upload files |
| `isPlaylistRole` | `playlist` | Manage playlists |
| `isCoverArtRole` | `coverart` | Edit cover art and tags |
| `isCommentRole` | `comment` | Set music file info |
| `isPodcastRole` | `podcast` | Podcast receiver admin |
| `isStreamRole` | `stream` | Stream media |
| `isJukeboxRole` | `jukebox` | Jukebox control |
| `isShareRole` | `share` | Create shares |

### URL-to-Role Mapping

**File**: `applicationContext-security.xml:106-155`

#### Anonymous Routes (IS_AUTHENTICATED_ANONYMOUSLY)

| Path | Purpose |
|------|---------|
| `/login.view` | Login page |
| `/recover.view` | Password recovery |
| `/accessDenied.view` | Access denied page |
| `/coverArt.view` | Cover art images |
| `/hls/**` | HLS streaming |
| `/stream/**` | Media streaming |
| `/ws/**` | Web services (Sonos SOAP) |
| `/share/**` | Shared media |
| `/style/**` | CSS stylesheets |
| `/icons/**` | Icon assets |
| `/flash/**` | Flash player |
| `/script/**` | JavaScript files |
| `/sonos/**` | Sonos integration |
| `/crossdomain.xml` | Flash cross-domain policy |

#### ROLE_SETTINGS (Personal Settings)

| Path |
|------|
| `/personalSettings.view` |
| `/passwordSettings.view` |
| `/playerSettings.view` |
| `/shareSettings.view` |

#### ROLE_ADMIN (Administrative)

| Path |
|------|
| `/generalSettings.view` |
| `/advancedSettings.view` |
| `/userSettings.view` |
| `/musicFolderSettings.view` |
| `/networkSettings.view` |
| `/dlnaSettings.view` |
| `/sonosSettings.view` |
| `/transcodingSettings.view` |
| `/internetRadioSettings.view` |
| `/podcastSettings.view` |
| `/db.view` |

#### Other Role Constraints

| Path | Required Role |
|------|---------------|
| `/deletePlaylist.view` | ROLE_PLAYLIST |
| `/savePlaylist.view` | ROLE_PLAYLIST |
| `/download.view` | ROLE_DOWNLOAD |
| `/upload.view` | ROLE_UPLOAD |
| `/createShare.view` | ROLE_SHARE |
| `/changeCoverArt.view` | ROLE_COVERART |
| `/editTags.view` | ROLE_COVERART |
| `/setMusicFileInfo.view` | ROLE_COMMENT |
| `/podcastReceiverAdmin.view` | ROLE_PODCAST |

#### Default Authorization

- `/**` = `IS_AUTHENTICATED_REMEMBERED`
- All other routes require authenticated user (via session or remember-me token)

---

## 7. Authentication Providers

**File**: `applicationContext-security.xml:176-189`

| Provider | Purpose |
|----------|---------|
| `daoAuthenticationProvider` | Database-backed authentication via `securityService` |
| `ldapAuthenticationProvider` | LDAP authentication with local authorities |
| `anonymousAuthenticationProvider` | Anonymous users (key: "subsonic") |
| `rememberMeAuthenticationProvider` | Remember-me tokens (key: "subsonic") |

### Remember-Me Configuration

**File**: `applicationContext-security.xml:169-174`

- Token validity: 31536000 seconds (1 year)
- Key: "subsonic"
- User details from `securityService`

---

## 8. AJAX Service Security

**File**: `applicationContext-security.xml:216-244`

| Method | Required Role |
|--------|---------------|
| `TagService.setTags` | ROLE_COVERART |
| `TransferService.getUploadInfo` | ROLE_UPLOAD |

---

## 9. Error Response Behavior

**File**: `RESTRequestParameterProcessingFilter.java:114-120`

When authentication fails:
1. If error is `NOT_AUTHENTICATED`: log failure via `loginFailureLogger`
2. Clear `SecurityContextHolder` authentication
3. Send XML error response via `jaxbWriter.writeErrorResponse()`

### REST Error Codes (from RESTController.ErrorCode)

| Code | Condition |
|------|-----------|
| `MISSING_PARAMETER` | Missing u, p/s+t, v, or c |
| `NOT_AUTHENTICATED` | Invalid credentials or token mismatch |
| `PROTOCOL_MISMATCH_CLIENT_TOO_OLD` | Client version too old |
| `PROTOCOL_MISMATCH_SERVER_TOO_OLD` | Server version too old |
| `NOT_LICENSED` | License or trial expired |

---

## 10. Key Invariants Summary

1. **REST requires `v` and `c` parameters** - always enforced before auth
2. **REST supports both password (`p`) and token (`s`/`t`) auth** - mutually exclusive
3. **Token auth uses MD5(password + salt)** - password is already MD5-hashed in DB
4. **Version check is strict** - major version must match exactly
5. **License check happens after auth** - blocks even valid sessions
6. **Stream/share paths are anonymous** - media accessible without auth
7. **Sonos/WAP paths use basic auth only** - no form login
8. **All non-anonymous routes require at least IS_AUTHENTICATED_REMEMBERED**
9. **Role names are uppercase with ROLE_ prefix** - e.g., ROLE_ADMIN, ROLE_SETTINGS
10. **Remember-me tokens valid for 1 year** - key is hardcoded "subsonic"
