/**
 * Subsonic API type definitions.
 * Based on the Subsonic API specification.
 */

// ==================== Base Types ====================

export interface SubsonicResponse<T> {
  'subsonic-response': {
    status: 'ok' | 'failed'
    version: string
    type: string
    serverVersion: string
    openSubsonic?: boolean
    error?: SubsonicError
  } & T
}

export interface SubsonicError {
  code: number
  message: string
}

// ==================== Entity Types ====================

export interface Artist {
  id: string
  name: string
  coverArt?: string
  albumCount?: number
  starred?: string
  userRating?: number
  averageRating?: number
}

export interface Album {
  id: string
  name: string
  artist?: string
  artistId?: string
  coverArt?: string
  songCount?: number
  duration?: number
  playCount?: number
  created?: string
  starred?: string
  year?: number
  genre?: string
  userRating?: number
  averageRating?: number
}

export interface Song {
  id: string
  parent?: string
  title: string
  album?: string
  albumId?: string
  artist?: string
  artistId?: string
  coverArt?: string
  duration?: number
  bitRate?: number
  track?: number
  year?: number
  genre?: string
  size?: number
  suffix?: string
  contentType?: string
  path?: string
  playCount?: number
  discNumber?: number
  created?: string
  starred?: string
  userRating?: number
  averageRating?: number
  type?: 'music' | 'podcast' | 'audiobook' | 'video'
  isVideo?: boolean
  transcodedContentType?: string
  transcodedSuffix?: string
}

export interface Playlist {
  id: string
  name: string
  comment?: string
  owner?: string
  public?: boolean
  songCount?: number
  duration?: number
  created?: string
  changed?: string
  coverArt?: string
}

export interface Share {
  id: string
  url: string
  description?: string
  username: string
  created: string
  expires?: string
  lastVisited?: string
  visitCount: number
}

export interface Bookmark {
  position: number
  username: string
  comment?: string
  created: string
  changed: string
  entry: Song
}

export interface PodcastChannel {
  id: string
  url: string
  title?: string
  description?: string
  coverArt?: string
  originalImageUrl?: string
  status: 'new' | 'downloading' | 'completed' | 'error' | 'deleted'
  errorMessage?: string
  episodeCount?: number
}

export interface PodcastEpisode {
  id: string
  channel_id: string
  title?: string
  description?: string
  coverArt?: string
  publishDate?: string
  status: 'new' | 'downloading' | 'completed' | 'error' | 'deleted' | 'skipped'
  parent?: string
  isDir?: boolean
  year?: number
  genre?: string
  size?: number
  contentType?: string
  suffix?: string
  duration?: number
  bitRate?: number
  path?: string
}

export interface InternetRadioStation {
  id: string
  name: string
  streamUrl: string
  homepageUrl?: string
}

export interface User {
  username: string
  email?: string
  scrobblingEnabled?: boolean
  adminRole?: boolean
  settingsRole?: boolean
  downloadRole?: boolean
  uploadRole?: boolean
  playlistRole?: boolean
  coverArtRole?: boolean
  commentRole?: boolean
  podcastRole?: boolean
  streamRole?: boolean
  jukeboxRole?: boolean
  shareRole?: boolean
  videoConversionRole?: boolean
  folder?: number[]
}

export interface Lyrics {
  artist?: string
  title?: string
  value?: string
  displayLyrics?: boolean
  structuredLyrics?: StructuredLyrics[]
}

export interface StructuredLyrics {
  displayArtist?: string
  displayTitle?: string
  lang?: string
  synced?: boolean
  line?: LyricsLine[]
}

export interface LyricsLine {
  start?: number
  value: string
}

// ==================== Collection Types ====================

export interface ArtistsResponse {
  artists: {
    ignoredArticles?: string
    index: ArtistIndex[]
  }
}

export interface ArtistIndex {
  name: string
  artist: Artist[]
}

export interface AlbumsResponse {
  album: Album[]
}

export interface SongsResponse {
  song: Song[]
}

export interface PlaylistsResponse {
  playlist: Playlist[]
}

export interface PlaylistWithSongs extends Playlist {
  entry: Song[]
}

export interface StarredResponse {
  starred: {
    song?: Song[]
    album?: Album[]
    artist?: Artist[]
  }
}

export interface SharesResponse {
  shares: {
    share: Share[]
  }
}

export interface BookmarksResponse {
  bookmarks: {
    bookmark: Bookmark[]
  }
}

export interface PodcastsResponse {
  podcasts: {
    channel: PodcastChannel[]
  }
}

export interface InternetRadioStationsResponse {
  internetRadioStations: {
    internetRadioStation: InternetRadioStation[]
  }
}

export interface UsersResponse {
  users: {
    user: User[]
  }
}

export interface SearchResponse {
  searchResult2?: {
    song?: Song[]
    album?: Album[]
    artist?: Artist[]
  }
  searchResult3?: {
    song?: Song[]
    album?: Album[]
    artist?: Artist[]
  }
}

export interface SearchResult {
  songs: Song[]
  albums: Album[]
  artists: Artist[]
}

// ==================== Settings Types ====================

export interface ServerInfo {
  type: string
  serverVersion: string
  subsonicVersion: string
  openSubsonic: boolean
}

export interface MusicFolder {
  id: number
  name: string
}

export interface MusicFoldersResponse {
  musicFolders: {
    musicFolder: MusicFolder[]
  }
}
