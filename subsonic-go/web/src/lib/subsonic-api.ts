import { api, ApiError } from './api'
import type {
  Artist,
  Album,
  Song,
  Playlist,
  PlaylistWithSongs,
  Share,
  Bookmark,
  PodcastChannel,
  InternetRadioStation,
  User,
  SearchResult,
  MusicFolder,
} from './subsonic-types'

function formatDuration(seconds: number): string {
  const mins = Math.floor(seconds / 60)
  const secs = seconds % 60
  return `${mins}:${secs.toString().padStart(2, '0')}`
}

function getCoverArtUrl(coverArt: string | undefined, size = 300): string | undefined {
  if (!coverArt) return undefined
  return `/api/rest/getCoverArt?id=${coverArt}&size=${size}`
}

function getStreamUrl(id: string): string {
  return `/api/rest/stream?id=${id}`
}

async function getArtists(): Promise<Artist[]> {
  const response = await api.get<{ artists: { index: Array<{ artist: Artist[] }> } }>('/api/rest/getArtists')
  return response.artists?.index?.flatMap(idx => idx.artist) ?? []
}

async function getAlbums(type = 'alphabeticalByName', size = 500, offset = 0): Promise<Album[]> {
  const response = await api.get<{ albumList: { album: Album[] } }>(
    `/api/rest/getAlbumList2?type=${type}&size=${size}&offset=${offset}`
  )
  return response.albumList?.album ?? []
}

async function getArtist(id: string): Promise<{ artist: Artist; albums: Album[] }> {
  const response = await api.get<{ 
    artist: Artist
    albums: { album: Album[] } 
  }>(`/api/rest/getArtist?id=${id}`)
  return {
    artist: response.artist,
    albums: response.albums?.album ?? [],
  }
}

async function getAlbum(id: string): Promise<{ album: Album; songs: Song[] }> {
  const response = await api.get<{ 
    album: Album
    songs: { song: Song[] } 
  }>(`/api/rest/getAlbum?id=${id}`)
  return {
    album: response.album,
    songs: response.songs?.song ?? [],
  }
}

async function getPlaylists(): Promise<Playlist[]> {
  const response = await api.get<{ playlists: { playlist: Playlist[] } }>('/api/rest/getPlaylists')
  return response.playlists?.playlist ?? []
}

async function getPlaylist(id: string): Promise<PlaylistWithSongs> {
  const response = await api.get<PlaylistWithSongs>(`/api/rest/getPlaylist?id=${id}`)
  return response
}

async function createPlaylist(name: string, songIds?: string[]): Promise<Playlist> {
  const body: Record<string, unknown> = { name }
  if (songIds && songIds.length > 0) {
    body.songId = songIds
  }
  const response = await api.post<Playlist>('/api/rest/createPlaylist', body)
  return response
}

async function updatePlaylist(id: string, data: { name?: string; songIdsToAdd?: string[]; songIndexesToRemove?: number[] }): Promise<void> {
  const params = new URLSearchParams({ playlistId: id })
  if (data.name) params.append('name', data.name)
  data.songIdsToAdd?.forEach(sid => { params.append('songIdToAdd', sid) })
  data.songIndexesToRemove?.forEach(idx => { params.append('songIndexToRemove', idx.toString()) })
  await api.get(`/api/rest/updatePlaylist?${params.toString()}`)
}

async function deletePlaylist(id: string): Promise<void> {
  await api.get(`/api/rest/deletePlaylist?id=${id}`)
}

async function getStarred(): Promise<{ songs: Song[]; albums: Album[]; artists: Artist[] }> {
  const response = await api.get<{ 
    starred: { 
      song?: Song[]
      album?: Album[]
      artist?: Artist[]
    } 
  }>('/api/rest/getStarred2')
  return {
    songs: response.starred?.song ?? [],
    albums: response.starred?.album ?? [],
    artists: response.starred?.artist ?? [],
  }
}

async function starItem(type: 'song' | 'album' | 'artist', id: string): Promise<void> {
  const param = type === 'song' ? 'id' : type === 'album' ? 'albumId' : 'artistId'
  await api.get(`/api/rest/star?${param}=${id}`)
}

async function unstarItem(type: 'song' | 'album' | 'artist', id: string): Promise<void> {
  const param = type === 'song' ? 'id' : type === 'album' ? 'albumId' : 'artistId'
  await api.get(`/api/rest/unstar?${param}=${id}`)
}

async function getShares(): Promise<Share[]> {
  const response = await api.get<{ shares: { share: Share[] } }>('/api/rest/getShares')
  return response.shares?.share ?? []
}

async function createShare(ids: string[], description?: string, expires?: number): Promise<Share> {
  const params = new URLSearchParams()
  ids.forEach(id => { params.append('id', id) })
  if (description) params.append('description', description)
  if (expires) params.append('expires', expires.toString())
  const response = await api.get<{ shares: { share: Share[] } }>(`/api/rest/createShare?${params.toString()}`)
  const share = response.shares?.share?.[0]
  if (!share) {
    throw new Error('createShare: no share returned from server')
  }
  return share
}

async function deleteShare(id: string): Promise<void> {
  await api.get(`/api/rest/deleteShare?id=${id}`)
}

async function getBookmarks(): Promise<Bookmark[]> {
  const response = await api.get<{ bookmarks: { bookmark: Bookmark[] } }>('/api/rest/getBookmarks')
  return response.bookmarks?.bookmark ?? []
}

async function createBookmark(id: string, position: number, comment?: string): Promise<void> {
  const params = new URLSearchParams({ id, position: position.toString() })
  if (comment) params.append('comment', comment)
  await api.get(`/api/rest/createBookmark?${params.toString()}`)
}

async function deleteBookmark(id: string): Promise<void> {
  await api.get(`/api/rest/deleteBookmark?id=${id}`)
}

async function getPodcasts(): Promise<PodcastChannel[]> {
  const response = await api.get<{ podcasts: { channel: PodcastChannel[] } }>('/api/rest/getPodcasts')
  return response.podcasts?.channel ?? []
}

async function getInternetRadioStations(): Promise<InternetRadioStation[]> {
  const response = await api.get<{ internetRadioStations: { internetRadioStation: InternetRadioStation[] } }>(
    '/api/rest/getInternetRadioStations'
  )
  return response.internetRadioStations?.internetRadioStation ?? []
}

async function createInternetRadioStation(name: string, streamUrl: string, homepageUrl?: string): Promise<void> {
  const params = new URLSearchParams({ name, streamUrl })
  if (homepageUrl) params.append('homepageUrl', homepageUrl)
  await api.get(`/api/rest/createInternetRadioStation?${params.toString()}`)
}

async function deleteInternetRadioStation(id: string): Promise<void> {
  await api.get(`/api/rest/deleteInternetRadioStation?id=${id}`)
}

async function getUsers(): Promise<User[]> {
  const response = await api.get<{ users: { user: User[] } }>('/api/rest/getUsers')
  return response.users?.user ?? []
}

async function createUser(user: {
  username: string
  password: string
  email?: string
  adminRole?: boolean
}): Promise<void> {
  const params = new URLSearchParams({ 
    username: user.username, 
    password: user.password,
  })
  if (user.email) params.append('email', user.email)
  if (user.adminRole) params.append('adminRole', 'true')
  await api.get(`/api/rest/createUser?${params.toString()}`)
}

async function updateUser(user: Partial<User> & { username: string }): Promise<void> {
  const params = new URLSearchParams({ username: user.username })
  if (user.email) params.append('email', user.email)
  if (user.adminRole !== undefined) params.append('adminRole', user.adminRole.toString())
  await api.get(`/api/rest/updateUser?${params.toString()}`)
}

async function deleteUser(username: string): Promise<void> {
  await api.get(`/api/rest/deleteUser?username=${username}`)
}

async function search(query: string): Promise<SearchResult> {
  const response = await api.get<{ 
    searchResult3: { 
      song?: Song[]
      album?: Album[]
      artist?: Artist[]
    } 
  }>(`/api/rest/search3?query=${encodeURIComponent(query)}`)
  return {
    songs: response.searchResult3?.song ?? [],
    albums: response.searchResult3?.album ?? [],
    artists: response.searchResult3?.artist ?? [],
  }
}

async function getMusicFolders(): Promise<MusicFolder[]> {
  const response = await api.get<{ musicFolders: { musicFolder: MusicFolder[] } }>('/api/rest/getMusicFolders')
  return response.musicFolders?.musicFolder ?? []
}

async function scrobble(id: string, submission = true): Promise<void> {
  await api.get(`/api/rest/scrobble?id=${id}&submission=${submission.toString()}`)
}

async function getLyrics(artist: string, title: string): Promise<{ artist: string; title: string; lyrics: string }> {
  const response = await api.get<{ lyrics: { artist: string; title: string; value?: string } }>(
    `/api/rest/getLyrics?artist=${encodeURIComponent(artist)}&title=${encodeURIComponent(title)}`
  )
  return {
    artist: response.lyrics?.artist ?? artist,
    title: response.lyrics?.title ?? title,
    lyrics: response.lyrics?.value ?? '',
  }
}

export const subsonicApi = {
  formatDuration,
  getCoverArtUrl,
  getStreamUrl,
  
  getArtists,
  getAlbums,
  getArtist,
  getAlbum,
  getMusicFolders,
  
  getPlaylists,
  getPlaylist,
  createPlaylist,
  updatePlaylist,
  deletePlaylist,
  
  getStarred,
  starItem,
  unstarItem,
  
  getShares,
  createShare,
  deleteShare,
  
  getBookmarks,
  createBookmark,
  deleteBookmark,
  
  getPodcasts,
  
  getInternetRadioStations,
  createInternetRadioStation,
  deleteInternetRadioStation,
  
  getUsers,
  createUser,
  updateUser,
  deleteUser,
  
  search,
  
  scrobble,
  
  getLyrics,
}

export { ApiError }
