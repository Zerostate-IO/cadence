/*
 * This file is part of Subsonic.
 *
 * Subsonic is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * Subsonic is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with Subsonic.  If not, see <http://www.gnu.org/licenses/>.
 *
 * Copyright 2009 (C) Sindre Mehus
 */
package net.sourceforge.subsonic.compat;

import java.util.Collections;
import java.util.Date;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

import javax.servlet.http.HttpServletRequest;
import javax.servlet.http.HttpServletResponse;

import org.springframework.web.bind.ServletRequestUtils;
import org.subsonic.restapi.Child;
import org.subsonic.restapi.Index;
import org.subsonic.restapi.Indexes;
import org.subsonic.restapi.MediaType;
import org.subsonic.restapi.Response;

import net.sourceforge.subsonic.controller.JAXBWriter;
import net.sourceforge.subsonic.controller.LeftController;
import net.sourceforge.subsonic.dao.AlbumDao;
import net.sourceforge.subsonic.dao.ArtistDao;
import net.sourceforge.subsonic.dao.BookmarkDao;
import net.sourceforge.subsonic.dao.MediaFileDao;
import net.sourceforge.subsonic.domain.Album;
import net.sourceforge.subsonic.domain.Artist;
import net.sourceforge.subsonic.domain.Bookmark;
import net.sourceforge.subsonic.domain.MediaFile;
import net.sourceforge.subsonic.domain.MusicFolder;
import net.sourceforge.subsonic.domain.MusicFolderContent;
import net.sourceforge.subsonic.domain.MusicIndex;
import net.sourceforge.subsonic.domain.Player;
import net.sourceforge.subsonic.service.MediaFileService;
import net.sourceforge.subsonic.service.MusicIndexService;
import net.sourceforge.subsonic.service.PlayerService;
import net.sourceforge.subsonic.service.RatingService;
import net.sourceforge.subsonic.service.SecurityService;
import net.sourceforge.subsonic.service.SettingsService;
import net.sourceforge.subsonic.service.TranscodingService;
import net.sourceforge.subsonic.util.Pair;
import net.sourceforge.subsonic.util.StringUtil;

/**
 * Extracted service for handling the getIndexes REST API endpoint.
 *
 * <p>This service implements the strangler fig pattern, providing a focused
 * handler for the getIndexes endpoint that was extracted from the
 * monolithic RESTController.</p>
 *
 * <h3>Strangler Fig Pattern</h3>
 * <p>This class is part of the incremental modernization of the REST API.
 * It provides the same functionality as RESTController.getIndexes() but
 * in a focused, testable service class. The CompatibilityEdge layer routes
 * requests here when configured with:</p>
 * <pre>
 *   compat.route.getIndexes=EXTRACTED
 * </pre>
 *
 * <h3>Contract Preservation</h3>
 * <p>This service preserves the exact same response shape as the legacy
 * implementation to ensure compatibility with all Subsonic clients.</p>
 *
 * @author Subsonic Team
 * @since 5.3
 * @see CompatibilityEdge
 * @see RouteTarget
 */
public class IndexesService {

    // ============================================================
    // Core dependencies (used directly in getIndexes)
    // ============================================================
    private SecurityService securityService;
    private LeftController leftController;
    private SettingsService settingsService;
    private MusicIndexService musicIndexService;
    private MediaFileDao mediaFileDao;
    private PlayerService playerService;
    private RatingService ratingService;

    // ============================================================
    // Additional dependencies (used by createJaxbChild helper)
    // ============================================================
    private MediaFileService mediaFileService;
    private TranscodingService transcodingService;
    private BookmarkDao bookmarkDao;
    private AlbumDao albumDao;
    private ArtistDao artistDao;

    /** JAXB writer for response serialization (same pattern as RESTController) */
    private final JAXBWriter jaxbWriter = new JAXBWriter();

    /** Bookmark cache keyed by (username, mediaFileId) for efficient lookup */
    private final Map<BookmarkKey, Bookmark> bookmarkCache = new ConcurrentHashMap<BookmarkKey, Bookmark>();

    /**
     * Default constructor.
     */
    public IndexesService() {
    }

    /**
     * Initializes the bookmark cache. Should be called after all dependencies
     * are injected (e.g., via Spring init-method).
     */
    public void init() {
        refreshBookmarkCache();
    }

    private void refreshBookmarkCache() {
        bookmarkCache.clear();
        for (Bookmark bookmark : bookmarkDao.getBookmarks()) {
            bookmarkCache.put(BookmarkKey.forBookmark(bookmark), bookmark);
        }
    }

    /**
     * Handles the getIndexes REST API endpoint.
     *
     * <p>Returns an indexed structure of all artists in the music library, along with
     * shortcuts and single songs. Supports conditional requests via ifModifiedSince
     * and optional filtering by music folder.</p>
     *
     * <h3>Response Format</h3>
     * <pre>
     * &lt;subsonic-response status="ok" version="1.13.0"&gt;
     *   &lt;indexes lastModified="237462836472" ignoredArticles="The El La Los Las Le Les"&gt;
     *     &lt;shortcut id="11" name="Audio books"/&gt;
     *     &lt;index name="A"&gt;
     *       &lt;artist id="1" name="ABBA"/&gt;
     *       &lt;artist id="2" name="Alanis Morisette"/&gt;
     *     &lt;/index&gt;
     *     &lt;child id="111" parent="11" title="Dancing Queen" .../&gt;
     *   &lt;/indexes&gt;
     * &lt;/subsonic-response&gt;
     * </pre>
     *
     * @param request the HTTP request (used for user authentication context and parameters)
     * @param response the HTTP response
     * @throws Exception if response writing fails
     */
    public void getIndexes(HttpServletRequest request, HttpServletResponse response) throws Exception {
        Response res = jaxbWriter.createResponse(true);
        String username = securityService.getCurrentUsername(request);

        long ifModifiedSince = ServletRequestUtils.getLongParameter(request, "ifModifiedSince", 0L);
        long lastModified = leftController.getLastModified(request);

        if (lastModified <= ifModifiedSince) {
            jaxbWriter.writeResponse(request, response, res);
            return;
        }

        Indexes indexes = new Indexes();
        indexes.setLastModified(lastModified);
        indexes.setIgnoredArticles(settingsService.getIgnoredArticles());

        List<MusicFolder> musicFolders = settingsService.getMusicFoldersForUser(username);
        Integer musicFolderId = ServletRequestUtils.getIntParameter(request, "musicFolderId");
        if (musicFolderId != null) {
            for (MusicFolder musicFolder : musicFolders) {
                if (musicFolderId.equals(musicFolder.getId())) {
                    musicFolders = Collections.singletonList(musicFolder);
                    break;
                }
            }
        }

        // Add shortcuts
        for (MediaFile shortcut : musicIndexService.getShortcuts(musicFolders)) {
            indexes.getShortcut().add(createJaxbArtist(shortcut, username));
        }

        // Add indexed artists
        MusicFolderContent musicFolderContent = musicIndexService.getMusicFolderContent(musicFolders, false);

        for (Map.Entry<MusicIndex, List<MusicIndex.SortableArtistWithMediaFiles>> entry : musicFolderContent.getIndexedArtists().entrySet()) {
            Index index = new Index();
            indexes.getIndex().add(index);
            index.setName(entry.getKey().getIndex());

            for (MusicIndex.SortableArtistWithMediaFiles artist : entry.getValue()) {
                for (MediaFile mediaFile : artist.getMediaFiles()) {
                    if (mediaFile.isDirectory()) {
                        Date starredDate = mediaFileDao.getMediaFileStarredDate(mediaFile.getId(), username);
                        org.subsonic.restapi.Artist a = new org.subsonic.restapi.Artist();
                        index.getArtist().add(a);
                        a.setId(String.valueOf(mediaFile.getId()));
                        a.setName(artist.getName());
                        a.setStarred(jaxbWriter.convertDate(starredDate));

                        if (mediaFile.isAlbum()) {
                            a.setAverageRating(ratingService.getAverageRating(mediaFile));
                            a.setUserRating(ratingService.getRatingForUser(username, mediaFile));
                        }
                    }
                }
            }
        }

        // Add children (single songs not in artist directories)
        Player player = playerService.getPlayer(request, response);

        for (MediaFile singleSong : musicFolderContent.getSingleSongs()) {
            indexes.getChild().add(createJaxbChild(player, singleSong, username));
        }

        res.setIndexes(indexes);
        jaxbWriter.writeResponse(request, response, res);
    }

    // ============================================================
    // Private helper methods (inlined from RESTController)
    // ============================================================

    /**
     * Creates a JAXB Artist element for a shortcut media file.
     * Inlined from RESTController.createJaxbArtist(MediaFile, String).
     */
    private org.subsonic.restapi.Artist createJaxbArtist(MediaFile artist, String username) {
        org.subsonic.restapi.Artist result = new org.subsonic.restapi.Artist();
        result.setId(String.valueOf(artist.getId()));
        result.setName(artist.getArtist());
        Date starred = mediaFileDao.getMediaFileStarredDate(artist.getId(), username);
        result.setStarred(jaxbWriter.convertDate(starred));
        return result;
    }

    /**
     * Creates a JAXB Child element for a media file (single song).
     * Inlined from RESTController.createJaxbChild(Player, MediaFile, String).
     */
    private Child createJaxbChild(Player player, MediaFile mediaFile, String username) {
        Child child = new Child();
        MediaFile parent = mediaFileService.getParentOf(mediaFile);
        child.setId(String.valueOf(mediaFile.getId()));
        try {
            if (!mediaFileService.isRoot(parent)) {
                child.setParent(String.valueOf(parent.getId()));
            }
        } catch (SecurityException x) {
            // Ignored.
        }
        child.setTitle(mediaFile.getName());
        child.setAlbum(mediaFile.getAlbumName());
        child.setArtist(mediaFile.getArtist());
        child.setIsDir(mediaFile.isDirectory());
        child.setCoverArt(findCoverArt(mediaFile, parent));
        child.setYear(mediaFile.getYear());
        child.setGenre(mediaFile.getGenre());
        child.setCreated(jaxbWriter.convertDate(mediaFile.getCreated()));
        child.setStarred(jaxbWriter.convertDate(mediaFileDao.getMediaFileStarredDate(mediaFile.getId(), username)));
        child.setUserRating(ratingService.getRatingForUser(username, mediaFile));
        child.setAverageRating(ratingService.getAverageRating(mediaFile));

        if (mediaFile.isFile()) {
            child.setDuration(mediaFile.getDurationSeconds());
            child.setBitRate(mediaFile.getBitRate());
            child.setTrack(mediaFile.getTrackNumber());
            child.setDiscNumber(mediaFile.getDiscNumber());
            child.setSize(mediaFile.getFileSize());
            String suffix = mediaFile.getFormat();
            child.setSuffix(suffix);
            child.setContentType(StringUtil.getMimeType(suffix));
            child.setIsVideo(mediaFile.isVideo());
            child.setPath(getRelativePath(mediaFile));

            Bookmark bookmark = bookmarkCache.get(new BookmarkKey(username, mediaFile.getId()));
            if (bookmark != null) {
                child.setBookmarkPosition(bookmark.getPositionMillis());
            }

            if (mediaFile.getAlbumArtist() != null && mediaFile.getAlbumName() != null) {
                Album album = albumDao.getAlbum(mediaFile.getAlbumArtist(), mediaFile.getAlbumName());
                if (album != null) {
                    child.setAlbumId(String.valueOf(album.getId()));
                }
            }
            if (mediaFile.getArtist() != null) {
                Artist artist = artistDao.getArtist(mediaFile.getArtist());
                if (artist != null) {
                    child.setArtistId(String.valueOf(artist.getId()));
                }
            }
            switch (mediaFile.getMediaType()) {
                case MUSIC:
                    child.setType(MediaType.MUSIC);
                    break;
                case PODCAST:
                    child.setType(MediaType.PODCAST);
                    break;
                case AUDIOBOOK:
                    child.setType(MediaType.AUDIOBOOK);
                    break;
                case VIDEO:
                    child.setType(MediaType.VIDEO);
                    child.setOriginalWidth(mediaFile.getWidth());
                    child.setOriginalHeight(mediaFile.getHeight());
                    break;
                default:
                    break;
            }

            if (transcodingService.isTranscodingRequired(mediaFile, player)) {
                String transcodedSuffix = transcodingService.getSuffix(player, mediaFile, null);
                child.setTranscodedSuffix(transcodedSuffix);
                child.setTranscodedContentType(StringUtil.getMimeType(transcodedSuffix));
            }
        }
        return child;
    }

    /**
     * Finds the cover art ID for the given media file.
     * Inlined from RESTController.findCoverArt(MediaFile, MediaFile).
     */
    private String findCoverArt(MediaFile mediaFile, MediaFile parent) {
        MediaFile dir = mediaFile.isDirectory() ? mediaFile : parent;
        if (dir != null && dir.getCoverArtPath() != null) {
            return String.valueOf(dir.getId());
        }
        return null;
    }

    /**
     * Returns the path of the given media file relative to its music folder.
     * Inlined from RESTController.getRelativePath(MediaFile).
     */
    private String getRelativePath(MediaFile musicFile) {
        String filePath = musicFile.getPath();

        // Convert slashes.
        filePath = filePath.replace('\\', '/');

        String filePathLower = filePath.toLowerCase();

        List<MusicFolder> musicFolders = settingsService.getAllMusicFolders(false, true);
        for (MusicFolder musicFolder : musicFolders) {
            String folderPath = musicFolder.getPath().getPath();
            folderPath = folderPath.replace('\\', '/');
            String folderPathLower = folderPath.toLowerCase();
            if (!folderPathLower.endsWith("/")) {
                folderPathLower += "/";
            }

            if (filePathLower.startsWith(folderPathLower)) {
                String relativePath = filePath.substring(folderPath.length());
                return relativePath.startsWith("/") ? relativePath.substring(1) : relativePath;
            }
        }

        return null;
    }

    // ============================================================
    // Spring Property Setters (for dependency injection)
    // ============================================================

    public void setSecurityService(SecurityService securityService) {
        this.securityService = securityService;
    }

    public void setLeftController(LeftController leftController) {
        this.leftController = leftController;
    }

    public void setSettingsService(SettingsService settingsService) {
        this.settingsService = settingsService;
    }

    public void setMusicIndexService(MusicIndexService musicIndexService) {
        this.musicIndexService = musicIndexService;
    }

    public void setMediaFileDao(MediaFileDao mediaFileDao) {
        this.mediaFileDao = mediaFileDao;
    }

    public void setPlayerService(PlayerService playerService) {
        this.playerService = playerService;
    }

    public void setRatingService(RatingService ratingService) {
        this.ratingService = ratingService;
    }

    public void setMediaFileService(MediaFileService mediaFileService) {
        this.mediaFileService = mediaFileService;
    }

    public void setTranscodingService(TranscodingService transcodingService) {
        this.transcodingService = transcodingService;
    }

    public void setBookmarkDao(BookmarkDao bookmarkDao) {
        this.bookmarkDao = bookmarkDao;
    }

    public void setAlbumDao(AlbumDao albumDao) {
        this.albumDao = albumDao;
    }

    public void setArtistDao(ArtistDao artistDao) {
        this.artistDao = artistDao;
    }

    /**
     * Gets the JAXB writer.
     *
     * @return the JAXB writer
     */
    public JAXBWriter getJaxbWriter() {
        return jaxbWriter;
    }

    // ============================================================
    // Inner classes
    // ============================================================

    /**
     * Cache key for bookmarks, keyed by (username, mediaFileId).
     * Duplicated from RESTController.BookmarkKey since the original is private.
     */
    private static class BookmarkKey extends Pair<String, Integer> {
        private BookmarkKey(String username, int mediaFileId) {
            super(username, mediaFileId);
        }

        static BookmarkKey forBookmark(Bookmark b) {
            return new BookmarkKey(b.getUsername(), b.getMediaFileId());
        }
    }
}
