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

import org.subsonic.restapi.Response;

import net.sourceforge.subsonic.controller.JAXBWriter;

/**
 * Extracted service for handling the ping REST API endpoint.
 * 
 * <p>This service implements the strangler fig pattern, providing a focused
 * handler for the ping endpoint that was extracted from the monolithic
 * RESTController.</p>
 * 
 * <h3>Strangler Fig Pattern</h3>
 * <p>This class is part of the incremental modernization of the REST API.
 * It provides the same functionality as RESTController.ping() but in a
 * focused, testable service class. The CompatibilityEdge layer routes
 * requests here when configured with:</p>
 * <pre>
 *   compat.route.ping=EXTRACTED
 * </pre>
 * 
 * <h3>Contract Preservation</h3>
 * <p>This service preserves the exact same response shape as the legacy
 * implementation to ensure compatibility with all Subsonic clients.</p>
 * 
 * <h3>No Dependencies</h3>
 * <p>The ping endpoint is the simplest Subsonic API endpoint - it requires
 * no service dependencies and simply returns an empty success response.</p>
 * 
 * @author Subsonic Team
 * @since 5.3
 * @see CompatibilityEdge
 * @see RouteTarget
 */
public class PingService {
    
    /** JAXB writer for response serialization (same pattern as RESTController) */
    private final JAXBWriter jaxbWriter = new JAXBWriter();
    
    /**
     * Default constructor.
     */
    public PingService() {
    }
    
    /**
     * Handles the ping REST API endpoint.
     * 
     * <p>This method returns an empty success response, used by clients
     * to test connectivity and keep sessions alive.</p>
     * 
     * <h3>Response Format</h3>
     * <pre>
     * &lt;subsonic-response status="ok" version="1.13.0"/&gt;
     * </pre>
     * 
     * @param request the HTTP request
     * @param response the HTTP response
     * @throws Exception if response writing fails
     */
    public void ping(HttpServletRequest request, HttpServletResponse response) throws Exception {
        // Build and write the empty success response
        Response res = jaxbWriter.createResponse(true);
        jaxbWriter.writeResponse(request, response, res);
    }
    
    // ============================================================
    // Accessors (for testing)
    // ============================================================
    
    /**
     * Gets the JAXB writer.
     * 
     * @return the JAXB writer
     */
    public JAXBWriter getJaxbWriter() {
        return jaxbWriter;
    }
    
}
