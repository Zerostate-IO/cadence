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

import org.subsonic.restapi.MusicFolders;
import org.subsonic.restapi.Response;

import net.sourceforge.subsonic.controller.JAXBWriter;
import net.sourceforge.subsonic.domain.MusicFolder;
import net.sourceforge.subsonic.service.SecurityService;
import net.sourceforge.subsonic.service.SettingsService;

/**
 * Extracted service for handling the getMusicFolders REST API endpoint.
 * 
 * <p>This service implements the strangler fig pattern, providing a focused
 * handler for the getMusicFolders endpoint that was extracted from the
 * monolithic RESTController.</p>
 * 
 * <h3>Strangler Fig Pattern</h3>
 * <p>This class is part of the incremental modernization of the REST API.
 * It provides the same functionality as RESTController.getMusicFolders() but
 * in a focused, testable service class. The CompatibilityEdge layer routes
 * requests here when configured with:</p>
 * <pre>
 *   compat.route.getMusicFolders=EXTRACTED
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
public class MusicFoldersService {
    
    private SecurityService securityService;
    private SettingsService settingsService;
    
    /** JAXB writer for response serialization (same pattern as RESTController) */
    private final JAXBWriter jaxbWriter = new JAXBWriter();
    
    /**
     * Default constructor.
     */
    public MusicFoldersService() {
    }
    /**
     * Creates a service with the specified dependencies.
     * 
     * @param securityService the security service for user resolution
     * @param settingsService the settings service for music folder data
     */
    public MusicFoldersService(SecurityService securityService, 
                               SettingsService settingsService) {
        this.securityService = securityService;
        this.settingsService = settingsService;
    }
    
    /**
     * Handles the getMusicFolders REST API endpoint.
     * 
     * <p>This method retrieves all music folders accessible to the currently
     * authenticated user and returns them in the Subsonic REST API format.</p>
     * 
     * <h3>Response Format</h3>
     * <pre>
     * &lt;subsonic-response status="ok" version="1.13.0"&gt;
     *   &lt;musicFolders&gt;
     *     &lt;musicFolder id="0" name="Music"/&gt;
     *     &lt;musicFolder id="1" name="Podcasts"/&gt;
     *   &lt;/musicFolders&gt;
     * &lt;/subsonic-response&gt;
     * </pre>
     * 
     * @param request the HTTP request (used for user authentication context)
     * @param response the HTTP response
     * @throws Exception if response writing fails
     */
    public void getMusicFolders(HttpServletRequest request, HttpServletResponse response) throws Exception {
        // Build the music folders response
        MusicFolders musicFolders = new MusicFolders();
        
        // Get the current username from the security context
        String username = securityService.getCurrentUsername(request);
        
        // Get music folders for the user and convert to JAXB format
        List<MusicFolder> folders = settingsService.getMusicFoldersForUser(username);
        for (MusicFolder musicFolder : folders) {
            org.subsonic.restapi.MusicFolder mf = new org.subsonic.restapi.MusicFolder();
            mf.setId(musicFolder.getId());
            mf.setName(musicFolder.getName());
            musicFolders.getMusicFolder().add(mf);
        }
        
        // Build and write the response
        Response res = jaxbWriter.createResponse(true);
        res.setMusicFolders(musicFolders);
        jaxbWriter.writeResponse(request, response, res);
    }
    
    // ============================================================
    // Spring Property Setters (for dependency injection)
    // ============================================================
    
    /**
     * Sets the security service.
     * 
     * @param securityService the security service
     */
    public void setSecurityService(SecurityService securityService) {
        this.securityService = securityService;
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
     * Gets the JAXB writer.
     * 
     * @return the JAXB writer
     */
    public JAXBWriter getJaxbWriter() {
        return jaxbWriter;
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
     * Gets the settings service.
     * 
     * @return the settings service
     */
    public SettingsService getSettingsService() {
        return settingsService;
    }
    

}
