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

import java.util.List;

import javax.servlet.http.HttpServletRequest;
import javax.servlet.http.HttpServletResponse;

import org.subsonic.restapi.Child;
import org.subsonic.restapi.Directory;
import org.subsonic.restapi.MediaType;
import org.subsonic.restapi.Response;

import net.sourceforge.subsonic.controller.JAXBWriter;
import net.sourceforge.subsonic.controller.RESTController;
import net.sourceforge.subsonic.dao.AlbumDao;
import net.sourceforge.subsonic.dao.ArtistDao;
import net.sourceforge.subsonic.dao.MediaFileDao;
import net.sourceforge.subsonic.domain.Album;
import net.sourceforge.subsonic.domain.Artist;
import net.sourceforge.subsonic.domain.Bookmark;
import net.sourceforge.subsonic.domain.MediaFile;
import net.sourceforge.subsonic.domain.MusicFolder;
import net.sourceforge.subsonic.domain.Player;
import net.sourceforge.subsonic.service.MediaFileService;
import net.sourceforge.subsonic.service.PlayerService;
import net.sourceforge.subsonic.service.RatingService;
import net.sourceforge.subsonic.service.SecurityService;
import net.sourceforge.subsonic.service.SettingsService;
import net.sourceforge.subsonic.service.TranscodingService;
import net.sourceforge.subsonic.util.StringUtil;

import static org.springframework.web.bind.ServletRequestUtils.getRequiredIntParameter;

/**
 * Extracted service for handling the getMusicDirectory REST API endpoint.
 * 
 * <p>This service implements the strangler fig pattern, providing a focused
 * handler for the getMusicDirectory endpoint that was extracted from the
 * monolithic RESTController.</p>
 * 
 * <h3>Strangler Fig Pattern</h3>
 * <p>This class is part of the incremental modernization of the REST API.
 * It provides the same functionality as RESTController.getMusicDirectory() but
 * in a focused, testable service class. The CompatibilityEdge layer routes
 * requests here when configured with:</p>
 * <pre>
 *   compat.route.getMusicDirectory=EXTRACTED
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
public class MusicDirectoryService {
    
    private PlayerService playerService;
    private SecurityService securityService;
    private MediaFileService mediaFileService;
    private MediaFileDao mediaFileDao;
    private RatingService ratingService;
    private SettingsService settingsService;
    private TranscodingService transcodingService;
    private AlbumDao albumDao;
    private ArtistDao artistDao;
    
    /** JAXB writer for response serialization (same pattern as RESTController) */
    private final JAXBWriter jaxbWriter = new JAXBWriter();
    
    /**
     * Default constructor.
     */
    public MusicDirectoryService() {
    }
    
    /**
     * Creates a service with the specified dependencies.
     * 
     * @param playerService the player service for player resolution
     * @param securityService the security service for user resolution and access control
     * @param mediaFileService the media file service for directory operations
     * @param mediaFileDao the media file DAO for starred date lookups
     * @param ratingService the rating service for album ratings
     * @param settingsService the settings service for music folder configuration
     * @param transcodingService the transcoding service for format conversion info
     * @param albumDao the album DAO for album ID lookups
     * @param artistDao the artist DAO for artist ID lookups
     */
    public MusicDirectoryService(PlayerService playerService,
                                  SecurityService securityService,
                                  MediaFileService mediaFileService,
                                  MediaFileDao mediaFileDao,
                                  RatingService ratingService,
                                  SettingsService settingsService,
                                  TranscodingService transcodingService,
                                  AlbumDao albumDao,
                                  ArtistDao artistDao) {
        this.playerService = playerService;
        this.securityService = securityService;
        this.mediaFileService = mediaFileService;
        this.mediaFileDao = mediaFileDao;
        this.ratingService = ratingService;
        this.settingsService = settingsService;
        this.transcodingService = transcodingService;
        this.albumDao = albumDao;
        this.artistDao = artistDao;
    }
    
    /**
     * Handles the getMusicDirectory REST API endpoint.
     * 
     * <p>This method retrieves the contents of a music directory and returns
     * them in the Subsonic REST API format.</p>
     * 
     * <h3>Response Format</h3>
     * <pre>
     * &lt;subsonic-response status="ok" version="1.13.0"&gt;
     *   &lt;directory id="1" name="Album Name"&gt;
     *     &lt;child id="2" title="Track 1" isDir="false"/&gt;
     *     &lt;child id="3" title="Track 2" isDir="false"/&gt;
     *   &lt;/directory&gt;
     * &lt;/subsonic-response&gt;
     * </pre>
     * 
     * @param request the HTTP request (used for user authentication context and parameters)
     * @param response the HTTP response
     * @throws Exception if response writing fails
     */
    public void getMusicDirectory(HttpServletRequest request, HttpServletResponse response) throws Exception {
        Player player = playerService.getPlayer(request, response);
        String username = securityService.getCurrentUsername(request);

        int id = getRequiredIntParameter(request, "id");
        MediaFile dir = mediaFileService.getMediaFile(id);
        if (dir == null) {
            error(request, response, RESTController.ErrorCode.NOT_FOUND, "Directory not found");
            return;
        }
        if (!securityService.isFolderAccessAllowed(dir, username)) {
            error(request, response, RESTController.ErrorCode.NOT_AUTHORIZED, "Access denied");
            return;
        }

        MediaFile parent = mediaFileService.getParentOf(dir);
        Directory directory = new Directory();
        directory.setId(String.valueOf(id));
        try {
            if (!mediaFileService.isRoot(parent)) {
                directory.setParent(String.valueOf(parent.getId()));
            }
        } catch (SecurityException x) {
            // Ignored.
        }
        directory.setName(dir.getName());
        directory.setStarred(jaxbWriter.convertDate(mediaFileDao.getMediaFileStarredDate(id, username)));

        if (dir.isAlbum()) {
            directory.setAverageRating(ratingService.getAverageRating(dir));
            directory.setUserRating(ratingService.getRatingForUser(username, dir));
        }

        for (MediaFile child : mediaFileService.getChildrenOf(dir, true, true, true)) {
            directory.getChild().add(createJaxbChild(player, child, username));
        }

        Response res = jaxbWriter.createResponse(true);
        res.setDirectory(directory);
        jaxbWriter.writeResponse(request, response, res);
    }
    
    // ============================================================
    // Private Helper Methods (inlined from RESTController)
    // ============================================================
    
    /**
     * Creates a JAXB Child element from a MediaFile.
     * 
     * @param player the player for transcoding info
     * @param mediaFile the media file to convert
     * @param username the current username for starred/rating lookups
     * @return the JAXB Child element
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
     * Finds the cover art ID for a media file.
     * 
     * @param mediaFile the media file
     * @param parent the parent media file
     * @return the cover art ID, or null if not found
     */
    private String findCoverArt(MediaFile mediaFile, MediaFile parent) {
        MediaFile dir = mediaFile.isDirectory() ? mediaFile : parent;
        if (dir != null && dir.getCoverArtPath() != null) {
            return String.valueOf(dir.getId());
        }
        return null;
    }
    
    /**
     * Gets the relative path of a media file within the music folders.
     * 
     * @param musicFile the media file
     * @return the relative path, or null if not within a music folder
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
    
    /**
     * Writes an error response.
     * 
     * @param request the HTTP request
     * @param response the HTTP response
     * @param code the error code
     * @param message the error message
     * @throws Exception if response writing fails
     */
    private void error(HttpServletRequest request, HttpServletResponse response, 
                       RESTController.ErrorCode code, String message) throws Exception {
        jaxbWriter.writeErrorResponse(request, response, code, message);
    }
    
    // ============================================================
    // Spring Property Setters (for dependency injection)
    // ============================================================
    
    /**
     * Sets the player service.
     * 
     * @param playerService the player service
     */
    public void setPlayerService(PlayerService playerService) {
        this.playerService = playerService;
    }
    
    /**
     * Sets the security service.
     * 
     * @param securityService the security service
     */
    public void setSecurityService(SecurityService securityService) {
        this.securityService = securityService;
    }
    
    /**
     * Sets the media file service.
     * 
     * @param mediaFileService the media file service
     */
    public void setMediaFileService(MediaFileService mediaFileService) {
        this.mediaFileService = mediaFileService;
    }
    
    /**
     * Sets the media file DAO.
     * 
     * @param mediaFileDao the media file DAO
     */
    public void setMediaFileDao(MediaFileDao mediaFileDao) {
        this.mediaFileDao = mediaFileDao;
    }
    
    /**
     * Sets the rating service.
     * 
     * @param ratingService the rating service
     */
    public void setRatingService(RatingService ratingService) {
        this.ratingService = ratingService;
    }
    
    /**
     * Sets the settings service.
     * 
     * @param settingsService the settings service
     */
    public void setSettingsService(SettingsService settingsService) {
        this.settingsService = settingsService;
    }
    
    /**
     * Sets the transcoding service.
     * 
     * @param transcodingService the transcoding service
     */
    public void setTranscodingService(TranscodingService transcodingService) {
        this.transcodingService = transcodingService;
    }
    
    /**
     * Sets the album DAO.
     * 
     * @param albumDao the album DAO
     */
    public void setAlbumDao(AlbumDao albumDao) {
        this.albumDao = albumDao;
    }
    
    /**
     * Sets the artist DAO.
     * 
     * @param artistDao the artist DAO
     */
    public void setArtistDao(ArtistDao artistDao) {
        this.artistDao = artistDao;
    }
    
    // ============================================================
    // Getters (for testing and verification)
    // ============================================================
    
    /**
     * Gets the JAXB writer.
     * 
     * @return the JAXB writer
     */
    public JAXBWriter getJaxbWriter() {
        return jaxbWriter;
    }
    
    /**
     * Gets the player service.
     * 
     * @return the player service
     */
    public PlayerService getPlayerService() {
        return playerService;
    }
    
    /**
     * Gets the security service.
     * 
     * @return the security service
     */
    public SecurityService getSecurityService() {
        return securityService;
    }
    
    /**
     * Gets the media file service.
     * 
     * @return the media file service
     */
    public MediaFileService getMediaFileService() {
        return mediaFileService;
    }
    
    /**
     * Gets the media file DAO.
     * 
     * @return the media file DAO
     */
    public MediaFileDao getMediaFileDao() {
        return mediaFileDao;
    }
    
    /**
     * Gets the rating service.
     * 
     * @return the rating service
     */
    public RatingService getRatingService() {
        return ratingService;
    }
    
    /**
     * Gets the settings service.
     * 
     * @return the settings service
     */
    public SettingsService getSettingsService() {
        return settingsService;
    }
    
    /**
     * Gets the transcoding service.
     * 
     * @return the transcoding service
     */
    public TranscodingService getTranscodingService() {
        return transcodingService;
    }
    
    /**
     * Gets the album DAO.
     * 
     * @return the album DAO
     */
    public AlbumDao getAlbumDao() {
        return albumDao;
    }
    
    /**
     * Gets the artist DAO.
     * 
     * @return the artist DAO
     */
    public ArtistDao getArtistDao() {
        return artistDao;
    }
}
