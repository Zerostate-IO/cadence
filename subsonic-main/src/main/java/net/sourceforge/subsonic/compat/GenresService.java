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

import javax.servlet.http.HttpServletRequest;
import javax.servlet.http.HttpServletResponse;

import org.subsonic.restapi.Genres;
import org.subsonic.restapi.Response;

import net.sourceforge.subsonic.controller.JAXBWriter;
import net.sourceforge.subsonic.dao.MediaFileDao;
import net.sourceforge.subsonic.domain.Genre;

/**
 * Extracted service for handling the getGenres REST API endpoint.
 * 
 * <p>This service implements the strangler fig pattern, providing a focused
 * handler for the getGenres endpoint that was extracted from the
 * monolithic RESTController.</p>
 * 
 * <h3>Strangler Fig Pattern</h3>
 * <p>This class is part of the incremental modernization of the REST API.
 * It provides the same functionality as RESTController.getGenres() but
 * in a focused, testable service class. The CompatibilityEdge layer routes
 * requests here when configured with:</p>
 * <pre>
 *   compat.route.getGenres=EXTRACTED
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
public class GenresService {
    
    private MediaFileDao mediaFileDao;
    
    /** JAXB writer for response serialization (same pattern as RESTController) */
    private final JAXBWriter jaxbWriter = new JAXBWriter();
    
    /**
     * Default constructor.
     */
    public GenresService() {
    }
    
    /**
     * Creates a service with the specified dependencies.
     * 
     * @param mediaFileDao the media file DAO for genre data
     */
    public GenresService(MediaFileDao mediaFileDao) {
        this.mediaFileDao = mediaFileDao;
    }
    
    /**
     * Handles the getGenres REST API endpoint.
     * 
     * <p>This method retrieves all music genres in the library with album
     * and song counts, returning them in the Subsonic REST API format.</p>
     * 
     * <h3>Response Format</h3>
     * <pre>
     * &lt;subsonic-response status="ok" version="1.13.0"&gt;
     *   &lt;genres&gt;
     *     &lt;genre albumCount="5" songCount="42"&gt;Rock&lt;/genre&gt;
     *     &lt;genre albumCount="3" songCount="28"&gt;Jazz&lt;/genre&gt;
     *   &lt;/genres&gt;
     * &lt;/subsonic-response&gt;
     * </pre>
     * 
     * @param request the HTTP request
     * @param response the HTTP response
     * @throws Exception if response writing fails
     */
    public void getGenres(HttpServletRequest request, HttpServletResponse response) throws Exception {
        // Build the genres response
        Genres genres = new Genres();
        
        // Get all genres from the database and convert to JAXB format
        for (Genre genre : mediaFileDao.getGenres(false)) {
            org.subsonic.restapi.Genre g = new org.subsonic.restapi.Genre();
            genres.getGenre().add(g);
            g.setContent(genre.getName());
            g.setAlbumCount(genre.getAlbumCount());
            g.setSongCount(genre.getSongCount());
        }
        
        // Build and write the response
        Response res = jaxbWriter.createResponse(true);
        res.setGenres(genres);
        jaxbWriter.writeResponse(request, response, res);
    }
    
    // ============================================================
    // Spring Property Setters (for dependency injection)
    // ============================================================
    
    /**
     * Sets the media file DAO.
     * 
     * @param mediaFileDao the media file DAO
     */
    public void setMediaFileDao(MediaFileDao mediaFileDao) {
        this.mediaFileDao = mediaFileDao;
    }
    
    /**
     * Gets the JAXB writer.
     * 
     * @return the JAXB writer
     */
    public JAXBWriter getJaxbWriter() {
        return jaxbWriter;
    }
    
    /**
     * Gets the media file DAO.
     * 
     * @return the media file DAO
     */
    public MediaFileDao getMediaFileDao() {
        return mediaFileDao;
    }
    
}
