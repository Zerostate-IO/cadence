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

import org.subsonic.restapi.License;
import org.subsonic.restapi.Response;

import net.sourceforge.subsonic.controller.JAXBWriter;
import net.sourceforge.subsonic.domain.LicenseInfo;
import net.sourceforge.subsonic.service.SettingsService;

/**
 * Extracted service for handling the getLicense REST API endpoint.
 * 
 * <p>This service implements the strangler fig pattern, providing a focused
 * handler for the getLicense endpoint that was extracted from the
 * monolithic RESTController.</p>
 * 
 * <h3>Strangler Fig Pattern</h3>
 * <p>This class is part of the incremental modernization of the REST API.
 * It provides the same functionality as RESTController.getLicense() but
 * in a focused, testable service class. The CompatibilityEdge layer routes
 * requests here when configured with:</p>
 * <pre>
 *   compat.route.getLicense=EXTRACTED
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
public class LicenseService {
    
    private SettingsService settingsService;
    
    /** JAXB writer for response serialization (same pattern as RESTController) */
    private final JAXBWriter jaxbWriter = new JAXBWriter();
    
    /**
     * Default constructor.
     */
    public LicenseService() {
    }
    
    /**
     * Creates a service with the specified dependencies.
     * 
     * @param settingsService the settings service for license data
     */
    public LicenseService(SettingsService settingsService) {
        this.settingsService = settingsService;
    }
    
    /**
     * Handles the getLicense REST API endpoint.
     * 
     * <p>This method retrieves license information for the Subsonic server
     * and returns it in the Subsonic REST API format.</p>
     * 
     * <h3>Response Format</h3>
     * <pre>
     * &lt;subsonic-response status="ok" version="1.13.0"&gt;
     *   &lt;license email="user@example.com" valid="true"
     *            licenseExpires="2025-12-31T23:59:59"
     *            trialExpires="2025-01-31T23:59:59"/&gt;
     * &lt;/subsonic-response&gt;
     * </pre>
     * 
     * @param request the HTTP request
     * @param response the HTTP response
     * @throws Exception if response writing fails
     */
    public void getLicense(HttpServletRequest request, HttpServletResponse response) throws Exception {
        License license = new License();
        
        LicenseInfo licenseInfo = settingsService.getLicenseInfo();
        
        license.setEmail(licenseInfo.getLicenseEmail());
        license.setValid(licenseInfo.isLicenseValid());
        license.setLicenseExpires(jaxbWriter.convertDate(licenseInfo.getLicenseExpires()));
        license.setTrialExpires(jaxbWriter.convertDate(licenseInfo.getTrialExpires()));
        
        Response res = jaxbWriter.createResponse(true);
        res.setLicense(license);
        jaxbWriter.writeResponse(request, response, res);
    }
    
    // ============================================================
    // Spring Property Setters (for dependency injection)
    // ============================================================
    
    /**
     * Sets the settings service.
     * 
     * @param settingsService the settings service
     */
    public void setSettingsService(SettingsService settingsService) {
        this.settingsService = settingsService;
    }
    
    // ============================================================
    // Getters for testing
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
     * Gets the settings service.
     * 
     * @return the settings service
     */
    public SettingsService getSettingsService() {
        return settingsService;
    }
    
}
